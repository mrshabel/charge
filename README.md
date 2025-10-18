# Charge - WhatsApp Mobile Money Payment System

A WhatsApp-based virtual POS system that enables vendors to collect mobile money payments via simple text commands.

## Features

-   **WhatsApp Integration**: Accept payments through WhatsApp messages
-   **Mobile Money Support**: MTN, Vodafone, and AirtelTigo networks
-   **OTP Handling**: Secure payment verification with time-windowed OTP sessions
-   **Real-time Notifications**: Automatic payment status updates

## Prerequisites

-   Go 1.23 or higher
-   Docker
-   Paystack account (with API keys)
-   Twilio account (for WhatsApp Business API)

## Installation

1. **Clone the repository**

```bash
git clone https://github.com/mrshabel/charge.git
cd charge
```

2. **Install dependencies**

```bash
go mod download
```

3. **Set up environment variables**

```bash
cp .env.example .env
```

Edit `.env` with your credentials:

```env
# database
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=charge

# paystack
PAYSTACK_SECRET_KEY=sk_test_xxxxxxxxxxxxx

# Twilio WhatsApp
TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=your_auth_token
TWILIO_WHATSAPP_NUMBER=whatsapp:+1234567890

# server
PORT=8080
```

4. **Start the application**

```bash
docker compose up --watch
```

## Usage

### Vendor Commands

#### 1. Register

```
REGISTER John Doe john@example.com
```

Register as a vendor to start accepting payments.

#### 2. Request Payment

```
PAY 50 WITH 0241234567
```

Request GHS 50 from customer with phone number 0241234567.

### Payment Flow

1. **Vendor initiates**: Sends `PAY <amount> WITH <customer_number>`
2. **System processes**: Creates payment request via Paystack
3. **Customer receives OTP**: Customer gets SMS with verification code
4. **Customer approves**:
    - If OTP required: Vendor receives OTP from customer and submits it. (this will not be required for subsequent payments)
    - If USSD: Customer approves directly on their phone
5. **Confirmation**: Both vendor and system receive payment confirmation

**Session expires after 3 minutes** - Start a new payment request if needed.

## Directory Structure

```
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── handler/         # HTTP and WhatsApp handlers
│   │   ├── payment.go   # Webhook handler
│   │   └── whatsapp.go  # WhatsApp message handler
│   ├── model/           # Data models
│   │   ├── user.go
│   │   ├── payment.go
│   │   └── session.go
│   ├── service/         # Business logic
│   │   ├── payment.go
│   │   ├── paystack.go
│   │   ├── session.go
│   │   ├── user.go
│   │   └── whatsapp.go
│   └── config/          # Configuration
└── README.md
```

## Webhook Setup

### Paystack Webhook

1. Go to Paystack Dashboard → Settings → Webhooks
2. Add your webhook URL: `https://[domain]/api/webhooks/paystack`
3. Save your webhook secret key

### Twilio WhatsApp Webhook

1. Go to Twilio Console → WhatsApp Senders
2. Configure webhook URL: `https://[domain]/api/webhooks/whatsapp`
3. Set HTTP Method to POST
4. Save configuration

## References

-   [Paystack](https://paystack.com) for payment processing
-   [Twilio](https://twilio.com) for WhatsApp Business API
