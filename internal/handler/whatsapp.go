package handler

import (
	"charge/internal/model"
	"charge/internal/service"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type WhatsAppHandler struct {
	paymentService  *service.PaymentService
	paystackService *service.PaystackService
	sessionService  *service.SessionService
	userService     *service.UserService
	whatsAppService *service.WhatsAppService
}

func NewWhatsAppHandler(paymentService *service.PaymentService, paystackService *service.PaystackService, sessionService *service.SessionService, userService *service.UserService, whatsAppService *service.WhatsAppService) *WhatsAppHandler {
	return &WhatsAppHandler{
		paymentService:  paymentService,
		paystackService: paystackService,
		sessionService:  sessionService,
		userService:     userService,
		whatsAppService: whatsAppService,
	}
}

func (h *WhatsAppHandler) ProcessWhatsAppWebhook(c *gin.Context) {
	// parse message payload
	if err := c.Request.ParseForm(); err != nil {
		log.Println("Invalid whatsapp webhook request:", err)
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Message: "Invalid request"})
		return
	}

	// Verify request signature
	// signature := c.GetHeader("X-Twilio-Signature")
	// reqURL := fmt.Sprintf("%s://%s%s", c.Request.URL.Scheme, c.Request.Host, c.Request.RequestURI)
	// if !h.whatsAppService.VerifyWebhook(reqURL, c.Request.Form, signature) {
	// 	log.Println("invalid Twilio signature")
	// 	c.JSON(http.StatusUnauthorized, model.ErrorResponse{Message: "Invalid signature"})
	// 	return
	// }

	// retrieve sender and message
	userNumber := c.Request.FormValue("WaId")
	body := strings.TrimSpace(strings.ToUpper(c.Request.FormValue("Body")))
	upperBody := strings.ToUpper(body)

	// verify otp if user has a current active session
	session, err := h.sessionService.GetCurrentSessionByAccountID(userNumber)
	if err == nil {
		h.handleOTPSubmission(userNumber, body, session)
		return
	}

	// handle commands: register, pay

	// register command expected format: REGISTER <FULL NAME> <EMAIL>
	if strings.HasPrefix(upperBody, "REGISTER ") {
		h.handleUserRegistration(userNumber, body)
		return
	}

	// pay command
	if strings.HasPrefix(upperBody, "PAY ") {
		h.handleSendCommand(userNumber, body)
		return
	}

	// fallback help
	h.whatsAppService.SendMessage(userNumber,
		"Hello! 👋\n\n"+
			"Here's what you can do:\n"+
			"- REGISTER <Full Name> <Email> → Register your account\n"+
			"- PAY <Amount> WITH <PhoneNumber> → Request a MoMo payment charge\n\n"+
			"Example:\nPAY 50 WITH 02xxxxxx",
	)
}

func (h *WhatsAppHandler) handleUserRegistration(userNumber, body string) {
	// REGISTER <FULL NAME> <EMAIL>
	parts := strings.Fields(body)
	if len(parts) < 3 {
		h.whatsAppService.SendMessage(userNumber, "❌ Invalid format.\n\nPlease reply with:\nREGISTER <Full Name> <Email>")
		return
	}

	// email extraction first since fullname can have spaces
	email := parts[len(parts)-1]
	fullName := strings.Join(parts[1:len(parts)-1], " ")

	// Validate email format
	if !isValidEmail(email) {
		h.whatsAppService.SendMessage(userNumber, "❌ Invalid email format.")

		return
	}

	user := &model.User{
		AccountID:   userNumber,
		Username:    fullName,
		PhoneNumber: userNumber,
		Email:       email,
	}

	if _, err := h.userService.CreateUser(user); err != nil {
		log.Println("Register error:", err)
		h.whatsAppService.SendMessage(userNumber, "Registration failed. Please try again.")
		return
	}

	h.whatsAppService.SendMessage(userNumber, fmt.Sprintf("🎉 Welcome, %s!\nYou’ve been registered successfully.", fullName))
}

func (h *WhatsAppHandler) handleSendCommand(userNumber, body string) {
	// expected: PAY <amount> WITH <number>

	// split command keywords into a list
	re := regexp.MustCompile(`(?i)^PAY\s+(\d+)\s+WITH\s+(\d{10,12})$`)
	matches := re.FindStringSubmatch(body)
	if len(matches) != 3 {
		h.whatsAppService.SendMessage(userNumber,
			"❌ Invalid format.\nPlease use:\nPAY <Amount> WITH <PhoneNumber>\n\nExample:\nPAY 50 WITH 02xxxxxxxx")
		return
	}

	amountStr, recipientNumber := matches[1], matches[2]
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		h.whatsAppService.SendMessage(userNumber, "Invalid amount specified.")
		return
	}

	// ensure sender exists
	sender, err := h.userService.GetUserByAccountID(userNumber)
	if err != nil {
		h.whatsAppService.SendMessage(userNumber, "You are not registered.\nPlease register first using:\nREGISTER <Full Name> <Email>")
		return
	}

	// detect provider
	provider, err := h.paystackService.GetProvider(recipientNumber)
	if err != nil {
		h.whatsAppService.SendMessage(userNumber, "Unsupported mobile money network.")
		return
	}

	// initiate paystack mobile money charge
	resp, err := h.paystackService.InitiateMobileMoneyCharge(int64(amount), sender.Email, recipientNumber, provider)
	if err != nil {
		log.Println("Failed to initiate charge:", err)
		h.whatsAppService.SendMessage(userNumber, "Payment initiation failed. Please try again later.")
		return
	}

	// store payment
	payment, err := h.paymentService.CreatePayment(&model.Payment{
		UserID:    sender.ID,
		Reference: resp.Data.Reference,
		Recipient: recipientNumber,
		Amount:    amount,
		Status:    model.InitiatedPayment,
	})
	if err != nil {
		log.Println("Failed to create payment record:", err)
		h.whatsAppService.SendMessage(userNumber, "Failed to record payment. Please try again.")
		return
	}

	// session for tracking otp state
	session := &model.Session{
		UserID:    sender.ID,
		AccountID: sender.AccountID,
		PaymentID: payment.ID,
		State:     model.AwaitingConfirmation,
		Recipient: recipientNumber,
		Reference: payment.Reference,
	}

	if _, err := h.sessionService.CreateSession(session); err != nil {
		log.Println("Failed to create session:", err)
	}

	h.whatsAppService.SendMessage(userNumber, fmt.Sprintf("Payment request of GHS %.2f initiated to %s via %s.\n\n%s",
		amount,
		recipientNumber,
		provider,
		resp.Data.DisplayText,
	))
}

func (h *WhatsAppHandler) handleOTPSubmission(userNumber, otp string, session *model.Session) {
	// otp length between 4 and 6 digits
	otp = strings.TrimSpace(otp)
	if !regexp.MustCompile(`^\d{4,6}$`).MatchString(otp) {
		h.whatsAppService.SendMessage(userNumber,
			"Invalid OTP format. Please enter 4-6 digits.")
		return
	}

	// submit OTP to Paystack
	resp, err := h.paystackService.SubmitOTP(session.Reference, otp)
	if err != nil {
		log.Println("OTP submission error:", err)
		h.whatsAppService.SendMessage(userNumber,
			"Failed to submit OTP. Please try again.")
		return
	}

	// update payment status based on otp response
	payment, err := h.paymentService.GetPaymentByID(session.PaymentID)
	if err != nil {
		log.Println("Failed to retrieve payment:", err)
		h.sessionService.DeleteSession(session.ID)
		return
	}

	switch resp.Data.Status {
	case "success":
		// error is ignored as webhook will eventually update status
		h.paymentService.UpdatePaymentStatus(payment.Reference, model.Success)
		if err := h.sessionService.DeleteSession(session.ID); err != nil {
			log.Println("failed to delete session: ", err)
		}

		h.whatsAppService.SendMessage(userNumber,
			fmt.Sprintf("Payment successful!\n\nGHS %.2f has been charged to %s.",
				payment.Amount, payment.Recipient))
	case "failed":
		// error is ignored as webhook will eventually update status
		h.paymentService.UpdatePaymentStatus(payment.Reference, model.Failed)
		if err := h.sessionService.DeleteSession(session.ID); err != nil {
			log.Println("failed to delete session: ", err)
		}

		h.whatsAppService.SendMessage(userNumber,
			"Payment failed. "+resp.Message)
	default:
		h.whatsAppService.SendMessage(userNumber,
			"Payment is being processed. You'll receive a confirmation shortly.")
	}
}

func isValidEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}
