package handler

import (
	"charge/internal/model"
	"charge/internal/service"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService  *service.PaymentService
	paystackService *service.PaystackService
	sessionService  *service.SessionService
	userService     *service.UserService
	whatsAppService *service.WhatsAppService
}

func NewPaymentHandler(paymentService *service.PaymentService, paystackService *service.PaystackService, sessionService *service.SessionService, userService *service.UserService, whatsAppService *service.WhatsAppService) *PaymentHandler {
	return &PaymentHandler{
		paymentService:  paymentService,
		paystackService: paystackService,
		sessionService:  sessionService,
		userService:     userService,
		whatsAppService: whatsAppService,
	}
}

func (h *PaymentHandler) ProcessPaystackWebhook(c *gin.Context) {
	// verify request
	signature := c.GetHeader("x-paystack-signature")
	if signature == "" {
		log.Println("paystack webhook signature not provided")
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{
			Message: "No signature provided",
		})
		return
	}
	body, _ := io.ReadAll(c.Request.Body)

	if !h.paystackService.VerifyWebhookSignature(body, signature) {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{
			Message: "Invalid signature",
		})
		return
	}

	var res model.PaystackWebhookResponse
	if err := json.Unmarshal(body, &res); err != nil {
		log.Println("invalid paystack webhook payload: ", err)
		c.JSON(http.StatusUnprocessableEntity, model.ErrorResponse{
			Message: "Invalid payload",
		})
		return
	}

	// retrieve payment
	payment, err := h.paymentService.GetPaymentByReference(res.Data.Reference)
	if err != nil {
		log.Printf("Payment not found for reference %s: %v", res.Data.Reference, err)
		c.Status(http.StatusOK)
		return
	}

	switch res.Event {
	case "charge.success":
		// mark payment as successful and notify user on success
		if _, err := h.paymentService.UpdatePaymentStatus(res.Data.Reference, model.Success); err != nil {
			log.Println("Received success webhook charge but failed to mark payment successful:", err)
			c.JSON(http.StatusInternalServerError, model.ErrorResponse{Message: "Failed to update payment status"})
			return
		}

		h.whatsAppService.SendMessage(payment.User.AccountID,
			fmt.Sprintf("Payment of GHS %.2f to %s was successful! 🎉", payment.Amount, payment.Recipient))
	case "charge.failed":
		// notify user of failure
		if _, err := h.paymentService.UpdatePaymentStatus(res.Data.Reference, model.Failed); err != nil {
			log.Println("Failed to update payment status on failed webhook:", err)
		}

		h.whatsAppService.SendMessage(payment.User.AccountID,
			"Your charge failed. Please try again.")
	}

	// delete session
	session, err := h.sessionService.GetSessionByReference(res.Data.Reference)
	if err == nil && session != nil {
		if err := h.sessionService.DeleteSession(session.ID); err != nil {
			log.Printf("Failed to delete session for reference %s: %v", res.Data.Reference, err)
		}
	}

	c.Status(http.StatusOK)
}
