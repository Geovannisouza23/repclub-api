package services

import (
	"context"
	"time"

	"repclub-api/internal/models"
	"repclub-api/internal/repository"
)

// ExampleDynamoWorkflow shows end-to-end DynamoDB usage with AWS SDK v2-backed repository:
// 1) insert user
// 2) query membership by user_id GSI
// 3) update booking status
func ExampleDynamoWorkflow(ctx context.Context, repo repository.DynamoRepository) error {
	now := time.Now().UTC().Format(time.RFC3339)

	user := models.UserItem{
		UserID:    "user_123",
		Name:      "Taylor REP",
		Email:     "taylor@repclub.com",
		Phone:     "+12025550199",
		CreatedAt: now,
	}
	if err := repo.CreateUser(ctx, user); err != nil {
		return err
	}

	membership := models.MembershipItem{
		MembershipID: "membership_001",
		UserID:       user.UserID,
		PlanID:       "plan_pro",
		StartDate:    now,
		EndDate:      time.Now().UTC().AddDate(0, 1, 0).Format(time.RFC3339),
		Status:       models.MembershipStatusActive,
	}
	if err := repo.CreateMembership(ctx, membership); err != nil {
		return err
	}

	if _, err := repo.GetUserMembership(ctx, user.UserID); err != nil {
		return err
	}

	booking := models.BookingItem{
		BookingID: "booking_100",
		UserID:    user.UserID,
		SlotID:    "slot_900",
		Status:    models.BookingStatusBooked,
		CreatedAt: now,
	}
	if err := repo.CreateBooking(ctx, booking); err != nil {
		return err
	}

	if err := repo.UpdateBookingStatus(ctx, booking.BookingID, models.BookingStatusCancelled); err != nil {
		return err
	}

	return nil
}
