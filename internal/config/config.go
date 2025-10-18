package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DbName               string
	DbPassword           string
	DbUsername           string
	DbPort               string
	DbHost               string
	Port                 int
	PaystackSecret       string
	PaystackOrigins      []string
	TwilioAccountSid     string
	TwilioAuthToken      string
	TwilioWhatsAppNumber string
}

// New returns a config object from the env and a non-nil error if the env value is not present
func New() (*Config, error) {
	// database configs
	dbName := getEnv("DB_NAME", "charge")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbUsername := getEnv("DB_USERNAME", "postgres")
	dbPort := getEnv("DB_PORT", "5432")
	dbHost := getEnv("DB_HOST", "localhost")

	// server configs
	port := getEnvInt("PORT", 8000)

	// paystack configs
	paystackSecret := getEnv("PAYSTACK_SECRET", "random secret")
	paystackOrigins := getEnvArr("PAYSTACK_ORIGINS", []string{})

	// twilio configs
	twSid := getEnv("TWILIO_ACCOUNT_SID", "twilio")
	twToken := getEnv("TWILIO_AUTH_TOKEN", "twilio")
	twNumber := getEnv("TWILIO_WHATSAPP_NUMBER", "twilio")

	return &Config{
		DbName:               dbName,
		DbPassword:           dbPassword,
		DbUsername:           dbUsername,
		DbPort:               dbPort,
		DbHost:               dbHost,
		Port:                 port,
		PaystackSecret:       paystackSecret,
		PaystackOrigins:      paystackOrigins,
		TwilioAccountSid:     twSid,
		TwilioAuthToken:      twToken,
		TwilioWhatsAppNumber: twNumber,
	}, nil
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	intVal, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return fallback
	}
	return int(intVal)
}

func getEnvArr(key string, fallback []string) []string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return strings.Split(val, ",")
}
