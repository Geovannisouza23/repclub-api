package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"

	"repclub-api/internal/models"
	"repclub-api/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

var ErrActiveMembershipRequired = errors.New("active membership required")
var ErrDuplicateBooking = errors.New("duplicate booking for same slot")
var ErrUserDisabled = errors.New("user is disabled")

type DynamoService interface {
	CreateUser(ctx context.Context, user models.UserItem) error
	DeleteUser(ctx context.Context, userID string) error
	GetUserByID(ctx context.Context, userID string) (*models.UserItem, error)
	ListUsers(ctx context.Context, limit int32) ([]models.UserItem, error)
	UpdateUserProfile(ctx context.Context, userID, name, email, phone string) (*models.UserItem, error)
	DisableUser(ctx context.Context, userID string) (*models.UserItem, error)
	ResetUserPassword(ctx context.Context, userID string) (*models.UserItem, string, error)

	CreateMembership(ctx context.Context, membership models.MembershipItem) error
	GetMembershipByID(ctx context.Context, membershipID string) (*models.MembershipItem, error)
	GetUserMembership(ctx context.Context, userID string) (*models.MembershipItem, error)
	ListMemberships(ctx context.Context, limit int32) ([]models.MembershipItem, error)
	CancelMembership(ctx context.Context, membershipID string) error

	ListAvailableSlots(ctx context.Context, datePrefix string, limit int32) ([]models.SlotItem, error)
	CreateSlot(ctx context.Context, slot models.SlotItem) error
	DeleteSlot(ctx context.Context, slotID string) error
	GetSlotByID(ctx context.Context, slotID string) (*models.SlotItem, error)
	CreateBooking(ctx context.Context, booking models.BookingItem) error
	ListBookings(ctx context.Context, limit int32) ([]models.BookingItem, error)
	GetUserBookings(ctx context.Context, userID string, limit int32) ([]models.BookingItem, error)
	CancelBooking(ctx context.Context, bookingID string) error

	CreatePayment(ctx context.Context, payment models.PaymentItem) error
	GetPaymentByID(ctx context.Context, paymentID string) (*models.PaymentItem, error)
	UpdatePayment(ctx context.Context, payment models.PaymentItem) error
	ListPayments(ctx context.Context, limit int32) ([]models.PaymentItem, error)
	GetUserPayments(ctx context.Context, userID string, limit int32) ([]models.PaymentItem, error)

	CreatePlan(ctx context.Context, plan models.MembershipPlanItem) error
	DeletePlan(ctx context.Context, planID string) error
	GetPlanByID(ctx context.Context, planID string) (*models.MembershipPlanItem, error)
	GetPlans(ctx context.Context, limit int32) ([]models.MembershipPlanItem, error)
	CountActiveMemberships(ctx context.Context) (int64, error)

	GetDashboardAnalytics(ctx context.Context) (*models.DashboardAnalytics, error)
}

type dynamoService struct {
	repo repository.DynamoRepository
}

func NewDynamoService(repo repository.DynamoRepository) DynamoService {
	return &dynamoService{repo: repo}
}

func (s *dynamoService) CreateUser(ctx context.Context, user models.UserItem) error {
	return s.repo.CreateUser(ctx, user)
}

func (s *dynamoService) DeleteUser(ctx context.Context, userID string) error {
	return s.repo.DeleteUser(ctx, userID)
}

func (s *dynamoService) GetUserByID(ctx context.Context, userID string) (*models.UserItem, error) {
	return s.repo.GetUserByID(ctx, userID)
}

func (s *dynamoService) ListUsers(ctx context.Context, limit int32) ([]models.UserItem, error) {
	return s.repo.ListUsers(ctx, limit)
}

func (s *dynamoService) UpdateUserProfile(ctx context.Context, userID, name, email, phone string) (*models.UserItem, error) {
	return s.repo.UpdateUserProfile(ctx, userID, name, email, phone)
}

func (s *dynamoService) DisableUser(ctx context.Context, userID string) (*models.UserItem, error) {
	return s.repo.SetUserDisabled(ctx, userID, true)
}

func (s *dynamoService) ResetUserPassword(ctx context.Context, userID string) (*models.UserItem, string, error) {
	temporaryPassword, err := generateTemporaryPassword()
	if err != nil {
		return nil, "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(temporaryPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user, err := s.repo.UpdateUserPasswordHash(ctx, userID, string(hash))
	if err != nil {
		return nil, "", err
	}

	return user, temporaryPassword, nil
}

func (s *dynamoService) CreateMembership(ctx context.Context, membership models.MembershipItem) error {
	return s.repo.CreateMembership(ctx, membership)
}

func (s *dynamoService) GetMembershipByID(ctx context.Context, membershipID string) (*models.MembershipItem, error) {
	return s.repo.GetMembershipByID(ctx, membershipID)
}

func (s *dynamoService) GetUserMembership(ctx context.Context, userID string) (*models.MembershipItem, error) {
	return s.repo.GetUserMembership(ctx, userID)
}

func (s *dynamoService) ListMemberships(ctx context.Context, limit int32) ([]models.MembershipItem, error) {
	return s.repo.ListMemberships(ctx, limit)
}

func (s *dynamoService) CancelMembership(ctx context.Context, membershipID string) error {
	return s.repo.CancelMembership(ctx, membershipID)
}

func (s *dynamoService) ListAvailableSlots(ctx context.Context, datePrefix string, limit int32) ([]models.SlotItem, error) {
	return s.repo.ListAvailableSlots(ctx, datePrefix, limit)
}

func (s *dynamoService) CreateSlot(ctx context.Context, slot models.SlotItem) error {
	return s.repo.CreateSlot(ctx, slot)
}

func (s *dynamoService) DeleteSlot(ctx context.Context, slotID string) error {
	return s.repo.DeleteSlot(ctx, slotID)
}

func (s *dynamoService) GetSlotByID(ctx context.Context, slotID string) (*models.SlotItem, error) {
	return s.repo.GetSlotByID(ctx, slotID)
}

func (s *dynamoService) CreateBooking(ctx context.Context, booking models.BookingItem) error {
	membership, err := s.repo.GetUserMembership(ctx, booking.UserID)
	if err != nil {
		return err
	}
	if membership == nil {
		return ErrActiveMembershipRequired
	}

	existingBookings, err := s.repo.GetUserBookings(ctx, booking.UserID, 300)
	if err != nil {
		return err
	}
	for _, existingBooking := range existingBookings {
		if existingBooking.SlotID == booking.SlotID && existingBooking.Status != models.BookingStatusCancelled {
			return ErrDuplicateBooking
		}
	}

	return s.repo.CreateBooking(ctx, booking)
}

func (s *dynamoService) ListBookings(ctx context.Context, limit int32) ([]models.BookingItem, error) {
	return s.repo.ListBookings(ctx, limit)
}

func (s *dynamoService) GetUserBookings(ctx context.Context, userID string, limit int32) ([]models.BookingItem, error) {
	return s.repo.GetUserBookings(ctx, userID, limit)
}

func (s *dynamoService) CancelBooking(ctx context.Context, bookingID string) error {
	return s.repo.CancelBooking(ctx, bookingID)
}

func (s *dynamoService) CreatePayment(ctx context.Context, payment models.PaymentItem) error {
	return s.repo.CreatePayment(ctx, payment)
}

func (s *dynamoService) GetPaymentByID(ctx context.Context, paymentID string) (*models.PaymentItem, error) {
	return s.repo.GetPaymentByID(ctx, paymentID)
}

func (s *dynamoService) UpdatePayment(ctx context.Context, payment models.PaymentItem) error {
	return s.repo.UpdatePayment(ctx, payment)
}

func (s *dynamoService) ListPayments(ctx context.Context, limit int32) ([]models.PaymentItem, error) {
	return s.repo.ListPayments(ctx, limit)
}

func (s *dynamoService) GetUserPayments(ctx context.Context, userID string, limit int32) ([]models.PaymentItem, error) {
	return s.repo.GetUserPayments(ctx, userID, limit)
}

func (s *dynamoService) CreatePlan(ctx context.Context, plan models.MembershipPlanItem) error {
	return s.repo.CreatePlan(ctx, plan)
}

func (s *dynamoService) DeletePlan(ctx context.Context, planID string) error {
	return s.repo.DeletePlan(ctx, planID)
}

func (s *dynamoService) GetPlanByID(ctx context.Context, planID string) (*models.MembershipPlanItem, error) {
	return s.repo.GetPlanByID(ctx, planID)
}

func (s *dynamoService) GetPlans(ctx context.Context, limit int32) ([]models.MembershipPlanItem, error) {
	return s.repo.GetPlans(ctx, limit)
}

func (s *dynamoService) CountActiveMemberships(ctx context.Context) (int64, error) {
	return s.repo.CountActiveMemberships(ctx)
}

func (s *dynamoService) GetDashboardAnalytics(ctx context.Context) (*models.DashboardAnalytics, error) {
	return s.repo.GetDashboardAnalytics(ctx)
}

func generateTemporaryPassword() (string, error) {
	randomBytes := make([]byte, 12)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	password := base64.RawURLEncoding.EncodeToString(randomBytes)
	if len(password) > 16 {
		password = password[:16]
	}
	return password, nil
}
