package model

type PaystackProviderCode string

const (
	MTN        PaystackProviderCode = "mtn"
	Vodafone   PaystackProviderCode = "vod"
	AirtelTigo PaystackProviderCode = "atl"
)

type PaystackCreateCharge struct {
	Amount      int    `json:"amount"`
	Email       string `json:"email"`
	MobileMoney struct {
		Phone    string               `json:"phone"`
		Provider PaystackProviderCode `json:"provider"`
	} `json:"mobile_money"`
	Currency  string  `json:"currency"`
	Reference *string `json:"reference,omitempty"`
	Metadata  *any    `json:"metadata,omitempty"`
}

type PaystackSubmitOtpResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Status          string `json:"status"`
		Reference       string `json:"reference"`
		Amount          int64  `json:"amount"`
		GatewayResponse string `json:"gateway_response"`
		PaidAt          string `json:"paid_at"`
		Channel         string `json:"channel"`
		Currency        string `json:"currency"`
		TransactionDate string `json:"transaction_date"`
	} `json:"data"`
}

// PaystackCreateChargeResponse represents the response from creating a charge
type PaystackCreateChargeResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Reference   string `json:"reference"`
		Status      string `json:"status"`
		DisplayText string `json:"display_text"`
	} `json:"data"`
}

// PaystackInitTransfer represents the request for initializing a transaction
type PaystackInitTransfer struct {
	Amount      string   `json:"amount"`
	Email       string   `json:"email"`
	Channels    []string `json:"channels,omitempty"`
	Currency    *string  `json:"currency,omitempty"`
	Reference   *string  `json:"reference,omitempty"`
	CallbackURL *string  `json:"callback_url,omitempty"`
	Metadata    *any     `json:"metadata,omitempty"`
}

// PaystackInitTransferResponse represents the response from initializing a transaction
type PaystackInitTransferResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
	} `json:"data"`
}

// PaystackVerifyResponse represents the verification response
type PaystackVerifyResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		ID              int64  `json:"id"`
		Domain          string `json:"domain"`
		Status          string `json:"status"`
		Reference       string `json:"reference"`
		Amount          int    `json:"amount"`
		GatewayResponse string `json:"gateway_response"`
		PaidAt          string `json:"paid_at"`
		CreatedAt       string `json:"created_at"`
		Channel         string `json:"channel"`
		Currency        string `json:"currency"`
		IPAddress       string `json:"ip_address"`
		Metadata        string `json:"metadata"`
		Log             struct {
			StartTime int   `json:"start_time"`
			TimeSpent int   `json:"time_spent"`
			Attempts  int   `json:"attempts"`
			Errors    int   `json:"errors"`
			Success   bool  `json:"success"`
			Mobile    bool  `json:"mobile"`
			Input     []any `json:"input"`
			History   []struct {
				Type    string `json:"type"`
				Message string `json:"message"`
				Time    int    `json:"time"`
			} `json:"history"`
		} `json:"log"`
		Fees          int `json:"fees"`
		Authorization struct {
			AuthorizationCode string `json:"authorization_code"`
			Bin               string `json:"bin"`
			Last4             string `json:"last4"`
			ExpMonth          string `json:"exp_month"`
			ExpYear           string `json:"exp_year"`
			Channel           string `json:"channel"`
			CardType          string `json:"card_type"`
			Bank              string `json:"bank"`
			CountryCode       string `json:"country_code"`
			Brand             string `json:"brand"`
			Reusable          bool   `json:"reusable"`
			Signature         string `json:"signature"`
		} `json:"authorization"`
		Customer struct {
			ID           int64  `json:"id"`
			Email        string `json:"email"`
			CustomerCode string `json:"customer_code"`
			RiskAction   string `json:"risk_action"`
		} `json:"customer"`
		RequestedAmount int    `json:"requested_amount"`
		TransactionDate string `json:"transaction_date"`
	} `json:"data"`
}

// paystack webhook events
type PaystackWebhookEvent string

const (
	ChargeSuccess PaystackWebhookEvent = "charge.success"
)

type PaystackWebhookResponse struct {
	Event string `json:"event"`
	Data  struct {
		Amount    int    `json:"amount"`
		Reference string `json:"reference"`
	} `json:"data"`
}

type PaystackErrorResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
