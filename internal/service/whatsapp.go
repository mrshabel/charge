package service

import (
	"charge/internal/config"
	"log"
	"net/url"

	"github.com/twilio/twilio-go"
	"github.com/twilio/twilio-go/client"
	twilioApi "github.com/twilio/twilio-go/rest/api/v2010"
)

type WhatsAppService struct {
	cfg                    *config.Config
	twilioClient           *twilio.RestClient
	twilioRequestValidator client.RequestValidator
}

// NewWhatsAppService creates a new instance of the whatsapp service with twilio as the underlying gateway
func NewWhatsAppService(cfg *config.Config) *WhatsAppService {
	twClient := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: cfg.TwilioAccountSid,
		Password: cfg.TwilioAuthToken,
	})
	twRequestValidator := client.NewRequestValidator(cfg.TwilioAuthToken)

	return &WhatsAppService{
		cfg:                    cfg,
		twilioClient:           twClient,
		twilioRequestValidator: twRequestValidator,
	}
}

func (s *WhatsAppService) SendMessage(to, message string) error {
	log.Printf("sending message from %s to %s\n", s.cfg.TwilioWhatsAppNumber, to)
	params := &twilioApi.CreateMessageParams{}
	params.SetTo("whatsapp:" + to)
	params.SetFrom(s.cfg.TwilioWhatsAppNumber)
	params.SetBody(message)

	if _, err := s.twilioClient.Api.CreateMessage(params); err != nil {
		log.Println("failed to send whatsapp message: ", err)
		return err
	}
	return nil
}

// verify the body of twilio's webhook request. the provided url should contain everything including query params.
// signature should be obtained from 'X-Twilio-Signature' header
func (s *WhatsAppService) VerifyWebhook(url string, form url.Values, signature string) bool {
	params := map[string]string{}
	for k := range form {
		params[k] = form.Get(k)
	}
	return s.twilioRequestValidator.Validate(url, params, signature)
}
