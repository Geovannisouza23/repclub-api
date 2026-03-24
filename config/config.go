package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv              string
	AppPort             string
	JWTSecret           string
	EnableMockSession   bool
	AWSRegion           string
	DynamoEndpointURL   string
	AWSAccessKeyID      string
	AWSSecretAccessKey  string
	AWSSessionToken     string
	DynamoUsersTable    string
	DynamoPlansTable    string
	DynamoMemberships   string
	DynamoSlotsTable    string
	DynamoBookingsTable string
	DynamoPaymentsTable string
	StripeSecretKey     string
	StripeWebhookSecret string
	StripeCurrency      string
	StripeSuccessURL    string
	StripeCancelURL     string
	EmailFrom           string
	ContactEmailTo      string
	FrontendURL         string
	AdminEmail          string
	AdminPassword       string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
	}

	return &Config{
		AppEnv:              getEnv("APP_ENV", "development"),
		AppPort:             getEnv("APP_PORT", "8080"),
		JWTSecret:           getEnv("JWT_SECRET", "change-me"),
		EnableMockSession:   getEnvAsBool("ENABLE_MOCK_SESSION", false),
		AWSRegion:           getEnv("AWS_REGION", "us-east-1"),
		DynamoEndpointURL:   getEnv("DYNAMO_ENDPOINT_URL", ""),
		AWSAccessKeyID:      getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretAccessKey:  getEnv("AWS_SECRET_ACCESS_KEY", ""),
		AWSSessionToken:     getEnv("AWS_SESSION_TOKEN", ""),
		DynamoUsersTable:    getEnv("DYNAMO_USERS_TABLE", "Users"),
		DynamoPlansTable:    getEnv("DYNAMO_PLANS_TABLE", "MembershipPlans"),
		DynamoMemberships:   getEnv("DYNAMO_MEMBERSHIPS_TABLE", "Memberships"),
		DynamoSlotsTable:    getEnv("DYNAMO_SLOTS_TABLE", "Slots"),
		DynamoBookingsTable: getEnv("DYNAMO_BOOKINGS_TABLE", "Bookings"),
		DynamoPaymentsTable: getEnv("DYNAMO_PAYMENTS_TABLE", "Payments"),
		StripeSecretKey:     getEnv("STRIPE_SECRET_KEY", ""),
		StripeWebhookSecret: getEnv("STRIPE_WEBHOOK_SECRET", ""),
		StripeCurrency:      getEnv("STRIPE_CURRENCY", "eur"),
		StripeSuccessURL:    getEnv("STRIPE_SUCCESS_URL", "http://localhost:3000/checkout/success"),
		StripeCancelURL:     getEnv("STRIPE_CANCEL_URL", "http://localhost:3000/checkout/cancel"),
		EmailFrom:           getEnv("EMAIL_FROM", ""),
		ContactEmailTo:      getEnv("CONTACT_EMAIL_TO", ""),
		FrontendURL:         getEnv("FRONTEND_URL", "http://localhost:3000"),
		AdminEmail:          getEnv("ADMIN_EMAIL", "admin@repclub.local"),
		AdminPassword:       getEnv("ADMIN_PASSWORD", "admin12345"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}

	switch value {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
}
