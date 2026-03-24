package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"repclub-api/internal/database"
	"repclub-api/internal/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	membershipsByUserIndex = "gsi_user_id_start_date"
	slotsByStatusIndex     = "gsi_status_date_time"
	bookingsByUserIndex    = "gsi_user_id_created_at"
	paymentsByUserIndex    = "gsi_user_id_created_at"
)

var ErrNotFound = errors.New("resource not found")
var ErrAlreadyExists = errors.New("resource already exists")

type DynamoRepository interface {
	CreateUser(ctx context.Context, user models.UserItem) error
	DeleteUser(ctx context.Context, userID string) error
	GetUserByID(ctx context.Context, userID string) (*models.UserItem, error)
	GetUserByEmail(ctx context.Context, email string) (*models.UserItem, error)
	ListUsers(ctx context.Context, limit int32) ([]models.UserItem, error)
	UpdateUserProfile(ctx context.Context, userID, name, email, phone string) (*models.UserItem, error)
	SetUserDisabled(ctx context.Context, userID string, disabled bool) (*models.UserItem, error)
	UpdateUserPasswordHash(ctx context.Context, userID, passwordHash string) (*models.UserItem, error)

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
	UpdateBookingStatus(ctx context.Context, bookingID, status string) error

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

type dynamoRepository struct {
	client *dynamodb.Client
	tables database.DynamoTables
}

func NewDynamoRepository(client *dynamodb.Client, tables database.DynamoTables) DynamoRepository {
	return &dynamoRepository{client: client, tables: tables}
}

func (r *dynamoRepository) CreateUser(ctx context.Context, user models.UserItem) error {
	item, err := attributevalue.MarshalMap(user)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Users),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(user_id)"),
	})
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *dynamoRepository) DeleteUser(ctx context.Context, userID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tables.Users),
		Key: map[string]ddbtypes.AttributeValue{
			"user_id": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
		ConditionExpression: aws.String("attribute_exists(user_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrNotFound
		}
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetUserByID(ctx context.Context, userID string) (*models.UserItem, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tables.Users),
		Key: map[string]ddbtypes.AttributeValue{
			"user_id": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if len(out.Item) == 0 {
		return nil, nil
	}

	var user models.UserItem
	if err := attributevalue.UnmarshalMap(out.Item, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *dynamoRepository) GetUserByEmail(ctx context.Context, email string) (*models.UserItem, error) {
	if email == "" {
		return nil, nil
	}

	input := &dynamodb.ScanInput{
		TableName:        aws.String(r.tables.Users),
		FilterExpression: aws.String("email = :email"),
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":email": &ddbtypes.AttributeValueMemberS{Value: email},
		},
	}

	for {
		out, err := r.client.Scan(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("get user by email: %w", err)
		}

		if len(out.Items) > 0 {
			var user models.UserItem
			if err := attributevalue.UnmarshalMap(out.Items[0], &user); err != nil {
				return nil, err
			}
			return &user, nil
		}

		if len(out.LastEvaluatedKey) == 0 {
			return nil, nil
		}

		input.ExclusiveStartKey = out.LastEvaluatedKey
	}
}

func (r *dynamoRepository) ListUsers(ctx context.Context, limit int32) ([]models.UserItem, error) {
	if limit <= 0 {
		limit = 50
	}

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tables.Users),
		Limit:     aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	var users []models.UserItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *dynamoRepository) UpdateUserProfile(ctx context.Context, userID, name, email, phone string) (*models.UserItem, error) {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tables.Users),
		Key: map[string]ddbtypes.AttributeValue{
			"user_id": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
		UpdateExpression: aws.String("SET #name = :name, email = :email, phone = :phone"),
		ExpressionAttributeNames: map[string]string{
			"#name": "name",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":name":  &ddbtypes.AttributeValueMemberS{Value: name},
			":email": &ddbtypes.AttributeValueMemberS{Value: email},
			":phone": &ddbtypes.AttributeValueMemberS{Value: phone},
		},
		ConditionExpression: aws.String("attribute_exists(user_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update user profile: %w", err)
	}

	return r.GetUserByID(ctx, userID)
}

func (r *dynamoRepository) SetUserDisabled(ctx context.Context, userID string, disabled bool) (*models.UserItem, error) {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tables.Users),
		Key: map[string]ddbtypes.AttributeValue{
			"user_id": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
		UpdateExpression: aws.String("SET disabled = :disabled"),
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":disabled": &ddbtypes.AttributeValueMemberBOOL{Value: disabled},
		},
		ConditionExpression: aws.String("attribute_exists(user_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("set user disabled: %w", err)
	}

	return r.GetUserByID(ctx, userID)
}

func (r *dynamoRepository) UpdateUserPasswordHash(ctx context.Context, userID, passwordHash string) (*models.UserItem, error) {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tables.Users),
		Key: map[string]ddbtypes.AttributeValue{
			"user_id": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
		UpdateExpression: aws.String("SET password_hash = :password_hash"),
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":password_hash": &ddbtypes.AttributeValueMemberS{Value: passwordHash},
		},
		ConditionExpression: aws.String("attribute_exists(user_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update user password hash: %w", err)
	}

	return r.GetUserByID(ctx, userID)
}

func (r *dynamoRepository) CreateMembership(ctx context.Context, membership models.MembershipItem) error {
	item, err := attributevalue.MarshalMap(membership)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Memberships),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(membership_id)"),
	})
	if err != nil {
		return fmt.Errorf("create membership: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetMembershipByID(ctx context.Context, membershipID string) (*models.MembershipItem, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tables.Memberships),
		Key: map[string]ddbtypes.AttributeValue{
			"membership_id": &ddbtypes.AttributeValueMemberS{Value: membershipID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get membership: %w", err)
	}
	if len(out.Item) == 0 {
		return nil, nil
	}

	var membership models.MembershipItem
	if err := attributevalue.UnmarshalMap(out.Item, &membership); err != nil {
		return nil, err
	}
	return &membership, nil
}

func (r *dynamoRepository) GetUserMembership(ctx context.Context, userID string) (*models.MembershipItem, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tables.Memberships),
		IndexName:              aws.String(membershipsByUserIndex),
		KeyConditionExpression: aws.String("user_id = :uid"),
		FilterExpression:       aws.String("#status = :active AND end_date >= :now"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":uid":    &ddbtypes.AttributeValueMemberS{Value: userID},
			":active": &ddbtypes.AttributeValueMemberS{Value: models.MembershipStatusActive},
			":now":    &ddbtypes.AttributeValueMemberS{Value: time.Now().UTC().Format(time.RFC3339)},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(25),
	}

	for {
		out, err := r.client.Query(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("get user membership: %w", err)
		}

		if len(out.Items) > 0 {
			var membership models.MembershipItem
			if err := attributevalue.UnmarshalMap(out.Items[0], &membership); err != nil {
				return nil, err
			}
			return &membership, nil
		}

		if len(out.LastEvaluatedKey) == 0 {
			return nil, nil
		}

		input.ExclusiveStartKey = out.LastEvaluatedKey
	}
}

func (r *dynamoRepository) ListMemberships(ctx context.Context, limit int32) ([]models.MembershipItem, error) {
	if limit <= 0 {
		limit = 100
	}

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tables.Memberships),
		Limit:            aws.Int32(limit),
		FilterExpression: aws.String("#status <> :cancelled"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":cancelled": &ddbtypes.AttributeValueMemberS{Value: models.MembershipStatusCancelled},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("list memberships: %w", err)
	}

	var memberships []models.MembershipItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &memberships); err != nil {
		return nil, err
	}
	return memberships, nil
}

func (r *dynamoRepository) CancelMembership(ctx context.Context, membershipID string) error {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tables.Memberships),
		Key: map[string]ddbtypes.AttributeValue{
			"membership_id": &ddbtypes.AttributeValueMemberS{Value: membershipID},
		},
		UpdateExpression: aws.String("SET #status = :cancelled, end_date = :now"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":cancelled": &ddbtypes.AttributeValueMemberS{Value: models.MembershipStatusCancelled},
			":now":       &ddbtypes.AttributeValueMemberS{Value: time.Now().UTC().Format(time.RFC3339)},
		},
		ConditionExpression: aws.String("attribute_exists(membership_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrNotFound
		}
		return fmt.Errorf("cancel membership: %w", err)
	}
	return nil
}

func (r *dynamoRepository) ListAvailableSlots(ctx context.Context, datePrefix string, limit int32) ([]models.SlotItem, error) {
	if limit <= 0 {
		limit = 100
	}

	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tables.Slots),
		IndexName:              aws.String(slotsByStatusIndex),
		KeyConditionExpression: aws.String("#status = :available"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":available": &ddbtypes.AttributeValueMemberS{Value: models.SlotStatusAvailable},
		},
		Limit: aws.Int32(limit),
	}

	if datePrefix != "" {
		input.KeyConditionExpression = aws.String("#status = :available AND begins_with(date_time, :date)")
		input.ExpressionAttributeValues[":date"] = &ddbtypes.AttributeValueMemberS{Value: datePrefix}
	}

	out, err := r.client.Query(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("list slots: %w", err)
	}

	var slots []models.SlotItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &slots); err != nil {
		return nil, err
	}
	return slots, nil
}

func (r *dynamoRepository) CreateSlot(ctx context.Context, slot models.SlotItem) error {
	item, err := attributevalue.MarshalMap(slot)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Slots),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(slot_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrAlreadyExists
		}
		return fmt.Errorf("create slot: %w", err)
	}

	return nil
}

func (r *dynamoRepository) DeleteSlot(ctx context.Context, slotID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tables.Slots),
		Key: map[string]ddbtypes.AttributeValue{
			"slot_id": &ddbtypes.AttributeValueMemberS{Value: slotID},
		},
		ConditionExpression: aws.String("attribute_exists(slot_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrNotFound
		}
		return fmt.Errorf("delete slot: %w", err)
	}

	return nil
}

func (r *dynamoRepository) GetSlotByID(ctx context.Context, slotID string) (*models.SlotItem, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tables.Slots),
		Key: map[string]ddbtypes.AttributeValue{
			"slot_id": &ddbtypes.AttributeValueMemberS{Value: slotID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get slot: %w", err)
	}
	if len(out.Item) == 0 {
		return nil, nil
	}

	var slot models.SlotItem
	if err := attributevalue.UnmarshalMap(out.Item, &slot); err != nil {
		return nil, err
	}
	return &slot, nil
}

func (r *dynamoRepository) CreateBooking(ctx context.Context, booking models.BookingItem) error {
	item, err := attributevalue.MarshalMap(booking)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Bookings),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(booking_id)"),
	})
	if err != nil {
		return fmt.Errorf("create booking: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetUserBookings(ctx context.Context, userID string, limit int32) ([]models.BookingItem, error) {
	if limit <= 0 {
		limit = 100
	}

	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tables.Bookings),
		IndexName:              aws.String(bookingsByUserIndex),
		KeyConditionExpression: aws.String("user_id = :uid"),
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":uid": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("get user bookings: %w", err)
	}

	var bookings []models.BookingItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &bookings); err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *dynamoRepository) ListBookings(ctx context.Context, limit int32) ([]models.BookingItem, error) {
	if limit <= 0 {
		limit = 100
	}

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tables.Bookings),
		Limit:     aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}

	var bookings []models.BookingItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &bookings); err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *dynamoRepository) CancelBooking(ctx context.Context, bookingID string) error {
	return r.UpdateBookingStatus(ctx, bookingID, models.BookingStatusCancelled)
}

func (r *dynamoRepository) UpdateBookingStatus(ctx context.Context, bookingID, status string) error {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tables.Bookings),
		Key: map[string]ddbtypes.AttributeValue{
			"booking_id": &ddbtypes.AttributeValueMemberS{Value: bookingID},
		},
		UpdateExpression: aws.String("SET #status = :status"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":status": &ddbtypes.AttributeValueMemberS{Value: status},
		},
		ConditionExpression: aws.String("attribute_exists(booking_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrNotFound
		}
		return fmt.Errorf("update booking status: %w", err)
	}
	return nil
}

func (r *dynamoRepository) CreatePayment(ctx context.Context, payment models.PaymentItem) error {
	item, err := attributevalue.MarshalMap(payment)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Payments),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(payment_id)"),
	})
	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetPaymentByID(ctx context.Context, paymentID string) (*models.PaymentItem, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tables.Payments),
		Key: map[string]ddbtypes.AttributeValue{
			"payment_id": &ddbtypes.AttributeValueMemberS{Value: paymentID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	if len(out.Item) == 0 {
		return nil, nil
	}

	var payment models.PaymentItem
	if err := attributevalue.UnmarshalMap(out.Item, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *dynamoRepository) UpdatePayment(ctx context.Context, payment models.PaymentItem) error {
	item, err := attributevalue.MarshalMap(payment)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Payments),
		Item:                item,
		ConditionExpression: aws.String("attribute_exists(payment_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrNotFound
		}
		return fmt.Errorf("update payment: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetUserPayments(ctx context.Context, userID string, limit int32) ([]models.PaymentItem, error) {
	if limit <= 0 {
		limit = 100
	}

	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tables.Payments),
		IndexName:              aws.String(paymentsByUserIndex),
		KeyConditionExpression: aws.String("user_id = :uid"),
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":uid": &ddbtypes.AttributeValueMemberS{Value: userID},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("get user payments: %w", err)
	}

	var payments []models.PaymentItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &payments); err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *dynamoRepository) ListPayments(ctx context.Context, limit int32) ([]models.PaymentItem, error) {
	if limit <= 0 {
		limit = 100
	}

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tables.Payments),
		Limit:     aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}

	var payments []models.PaymentItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &payments); err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *dynamoRepository) CreatePlan(ctx context.Context, plan models.MembershipPlanItem) error {
	item, err := attributevalue.MarshalMap(plan)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tables.Plans),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(plan_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrAlreadyExists
		}
		return fmt.Errorf("create plan: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetPlanByID(ctx context.Context, planID string) (*models.MembershipPlanItem, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tables.Plans),
		Key: map[string]ddbtypes.AttributeValue{
			"plan_id": &ddbtypes.AttributeValueMemberS{Value: planID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("get plan: %w", err)
	}
	if len(out.Item) == 0 {
		return nil, nil
	}

	var plan models.MembershipPlanItem
	if err := attributevalue.UnmarshalMap(out.Item, &plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *dynamoRepository) DeletePlan(ctx context.Context, planID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tables.Plans),
		Key: map[string]ddbtypes.AttributeValue{
			"plan_id": &ddbtypes.AttributeValueMemberS{Value: planID},
		},
		ConditionExpression: aws.String("attribute_exists(plan_id)"),
	})
	if err != nil {
		var conditionalErr *ddbtypes.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrNotFound
		}
		return fmt.Errorf("delete plan: %w", err)
	}
	return nil
}

func (r *dynamoRepository) GetPlans(ctx context.Context, limit int32) ([]models.MembershipPlanItem, error) {
	if limit <= 0 {
		limit = 100
	}

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tables.Plans),
		Limit:     aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list plans: %w", err)
	}

	var plans []models.MembershipPlanItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &plans); err != nil {
		return nil, err
	}
	return plans, nil
}

func (r *dynamoRepository) CountActiveMemberships(ctx context.Context) (int64, error) {
	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tables.Memberships),
		FilterExpression: aws.String("#status = :active"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":active": &ddbtypes.AttributeValueMemberS{Value: models.MembershipStatusActive},
		},
		Select: ddbtypes.SelectCount,
	})
	if err != nil {
		return 0, fmt.Errorf("count active memberships: %w", err)
	}

	return int64(out.Count), nil
}

func (r *dynamoRepository) GetDashboardAnalytics(ctx context.Context) (*models.DashboardAnalytics, error) {
	usersCount, err := r.countItems(ctx, r.tables.Users)
	if err != nil {
		return nil, err
	}

	bookingsCount, err := r.countItems(ctx, r.tables.Bookings)
	if err != nil {
		return nil, err
	}

	revenue, err := r.sumSucceededPayments(ctx)
	if err != nil {
		return nil, err
	}

	return &models.DashboardAnalytics{
		UsersCount:    usersCount,
		BookingsCount: bookingsCount,
		Revenue:       revenue,
	}, nil
}

func (r *dynamoRepository) countItems(ctx context.Context, table string) (int64, error) {
	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(table),
		Select:    ddbtypes.SelectCount,
	})
	if err != nil {
		return 0, err
	}
	return int64(out.Count), nil
}

func (r *dynamoRepository) sumSucceededPayments(ctx context.Context) (int64, error) {
	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tables.Payments),
		FilterExpression: aws.String("#status = :success"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]ddbtypes.AttributeValue{
			":success": &ddbtypes.AttributeValueMemberS{Value: models.PaymentStatusSucceeded},
		},
		ProjectionExpression: aws.String("amount"),
	})
	if err != nil {
		return 0, err
	}

	var total int64
	for _, item := range out.Items {
		val, ok := item["amount"]
		if !ok {
			continue
		}

		num, ok := val.(*ddbtypes.AttributeValueMemberN)
		if !ok {
			return 0, errors.New("payment amount must be numeric")
		}

		var amount int64
		if _, err := fmt.Sscan(num.Value, &amount); err != nil {
			return 0, err
		}
		total += amount
	}

	return total, nil
}
