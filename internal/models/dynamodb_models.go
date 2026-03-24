package models

type UserItem struct {
	UserID       string `json:"user_id" dynamodbav:"user_id"`
	Name         string `json:"name" dynamodbav:"name"`
	Email        string `json:"email" dynamodbav:"email"`
	Phone        string `json:"phone" dynamodbav:"phone"`
	Disabled     bool   `json:"disabled" dynamodbav:"disabled"`
	PasswordHash string `json:"-" dynamodbav:"password_hash"`
	CreatedAt    string `json:"created_at" dynamodbav:"created_at"`
}

type MembershipPlanItem struct {
	PlanID       string `json:"plan_id" dynamodbav:"plan_id"`
	Name         string `json:"name" dynamodbav:"name"`
	Price        int64  `json:"price" dynamodbav:"price"`
	DurationDays int    `json:"duration_days" dynamodbav:"duration_days"`
	Description  string `json:"description" dynamodbav:"description"`
}

type MembershipItem struct {
	MembershipID string `json:"membership_id" dynamodbav:"membership_id"`
	UserID       string `json:"user_id" dynamodbav:"user_id"`
	PlanID       string `json:"plan_id" dynamodbav:"plan_id"`
	StartDate    string `json:"start_date" dynamodbav:"start_date"`
	EndDate      string `json:"end_date" dynamodbav:"end_date"`
	Status       string `json:"status" dynamodbav:"status"`
}

type SlotItem struct {
	SlotID   string `json:"slot_id" dynamodbav:"slot_id"`
	Date     string `json:"date" dynamodbav:"date"`
	Time     string `json:"time" dynamodbav:"time"`
	DateTime string `json:"date_time" dynamodbav:"date_time"`
	Trainer  string `json:"trainer" dynamodbav:"trainer"`
	Status   string `json:"status" dynamodbav:"status"`
}

type BookingItem struct {
	BookingID string `json:"booking_id" dynamodbav:"booking_id"`
	UserID    string `json:"user_id" dynamodbav:"user_id"`
	SlotID    string `json:"slot_id" dynamodbav:"slot_id"`
	Status    string `json:"status" dynamodbav:"status"`
	CreatedAt string `json:"created_at" dynamodbav:"created_at"`
}

type PaymentItem struct {
	PaymentID       string `json:"payment_id" dynamodbav:"payment_id"`
	UserID          string `json:"user_id" dynamodbav:"user_id"`
	PlanID          string `json:"plan_id" dynamodbav:"plan_id"`
	CheckoutSession string `json:"checkout_session_id" dynamodbav:"checkout_session_id"`
	StripePaymentID string `json:"stripe_payment_id" dynamodbav:"stripe_payment_id"`
	Currency        string `json:"currency" dynamodbav:"currency"`
	Amount          int64  `json:"amount" dynamodbav:"amount"`
	Status          string `json:"status" dynamodbav:"status"`
	CreatedAt       string `json:"created_at" dynamodbav:"created_at"`
}

type DashboardAnalytics struct {
	UsersCount    int64 `json:"users_count"`
	BookingsCount int64 `json:"bookings_count"`
	Revenue       int64 `json:"revenue"`
}

const (
	MembershipStatusActive    = "active"
	MembershipStatusCancelled = "cancelled"

	SlotStatusAvailable = "available"
	SlotStatusBooked    = "booked"

	BookingStatusBooked    = "booked"
	BookingStatusCancelled = "cancelled"

	PaymentStatusPending   = "pending"
	PaymentStatusSucceeded = "succeeded"
	PaymentStatusFailed    = "failed"
)
