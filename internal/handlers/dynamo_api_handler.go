package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"repclub-api/internal/models"
	"repclub-api/internal/repository"
	"repclub-api/internal/services"

	"github.com/gin-gonic/gin"
)

func moneyToCents(value any) (int64, error) {
	switch v := value.(type) {
	case nil:
		return 0, nil
	case float64:
		// JSON numbers decode as float64. Convert BRL-style major units to cents.
		return int64(math.Round(v * 100)), nil
	case int:
		return int64(v) * 100, nil
	case int32:
		return int64(v) * 100, nil
	case int64:
		return v * 100, nil
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return 0, nil
		}
		// Accept "80,00" or "80.00"
		trimmed = strings.ReplaceAll(trimmed, ",", ".")
		parsed, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid price: %q", v)
		}
		return int64(math.Round(parsed * 100)), nil
	default:
		return 0, fmt.Errorf("invalid price type: %T", value)
	}
}

func centsToMoneyString(cents int64) string {
	abs := cents
	sign := ""
	if cents < 0 {
		sign = "-"
		abs = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, abs/100, abs%100)
}

type DynamoAPIHandler struct {
	service       services.DynamoService
	stripeService services.StripeService
	emailService  services.EmailService
}

type pageMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

type updateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type bookingRequest struct {
	UserID string `json:"user_id"`
	SlotID string `json:"slot_id"`
	Date   string `json:"date"`
	Time   string `json:"time"`
}

type disableUserRequest struct {
	UserID string `json:"userId"`
}

type resetPasswordRequest struct {
	UserID string `json:"userId"`
}

type adminCancelBookingRequest struct {
	BookingID string `json:"bookingId"`
}

type adminCreateSlotRequest struct {
	SlotID        string `json:"slotId"`
	SlotIDSnake   string `json:"slot_id"`
	Date          string `json:"date"`
	Time          string `json:"time"`
	DateTime      string `json:"dateTime"`
	DateTimeSnake string `json:"date_time"`
	Trainer       string `json:"trainer"`
	Status        string `json:"status"`
}

type adminCreateMembershipRequest struct {
	UserID           string `json:"userId"`
	UserIDSnake      string `json:"user_id"`
	PlanName         string `json:"planName"`
	PlanNameSnake    string `json:"plan_name"`
	PlanID           string `json:"planId"`
	PlanIDSnake      string `json:"plan_id"`
	DurationDays     int    `json:"durationDays"`
	DurationDaysAlt  int    `json:"duration_days"`
	SessionsIncluded int    `json:"sessionsIncluded"`
}

type createPlanRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Price        any    `json:"price"`
	PriceCents   int64  `json:"priceCents"`
	DurationDays int    `json:"durationDays"`
}

type createCheckoutSessionRequest struct {
	PlanID        string `json:"planId"`
	PlanIDSnake   string `json:"plan_id"`
	SuccessURL    string `json:"successUrl"`
	SuccessURLAlt string `json:"success_url"`
	CancelURL     string `json:"cancelUrl"`
	CancelURLAlt  string `json:"cancel_url"`
}

type contactFormRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func NewDynamoAPIHandler(service services.DynamoService, stripeService services.StripeService, emailService services.EmailService) *DynamoAPIHandler {
	return &DynamoAPIHandler{service: service, stripeService: stripeService, emailService: emailService}
}

func (h *DynamoAPIHandler) UpdateUser(c *gin.Context) {
	targetUserID, ok := resolveScopedUserID(c, c.Param("id"))
	if !ok {
		return
	}

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" || req.Email == "" {
		writeMessageError(c, http.StatusBadRequest, "name and email are required")
		return
	}

	user, err := h.service.UpdateUserProfile(c.Request.Context(), targetUserID, req.Name, strings.ToLower(strings.TrimSpace(req.Email)), strings.TrimSpace(req.Phone))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "user not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        user.UserID,
		"name":      user.Name,
		"email":     user.Email,
		"phone":     user.Phone,
		"role":      roleFromUserID(user.UserID),
		"createdAt": user.CreatedAt,
	})
}

func (h *DynamoAPIHandler) GetUserMembership(c *gin.Context) {
	targetUserID, ok := resolveScopedUserID(c, c.Param("userId"))
	if !ok {
		return
	}

	membership, err := h.service.GetUserMembership(c.Request.Context(), targetUserID)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	items := make([]gin.H, 0)
	if membership != nil {
		items = append(items, gin.H{
			"id":         membership.MembershipID,
			"user_id":    membership.UserID,
			"plan_name":  membership.PlanID,
			"status":     membership.Status,
			"started_at": membership.StartDate,
			"expires_at": membership.EndDate,
		})
	}

	c.JSON(http.StatusOK, gin.H{"memberships": items})
}

func (h *DynamoAPIHandler) CancelMembership(c *gin.Context) {
	membership, err := h.service.GetMembershipByID(c.Request.Context(), c.Param("membershipId"))
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if membership == nil {
		writeMessageError(c, http.StatusNotFound, "membership not found")
		return
	}
	if !authorizeSelfOrAdmin(c, membership.UserID) {
		return
	}

	if err := h.service.CancelMembership(c.Request.Context(), c.Param("membershipId")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "membership not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Membership cancelled"})
}

func (h *DynamoAPIHandler) ListAvailableSlots(c *gin.Context) {
	slots, err := h.service.ListAvailableSlots(c.Request.Context(), c.Query("date"), 300)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	out := make([]gin.H, 0, len(slots))
	for _, s := range slots {
		out = append(out, gin.H{
			"id":            s.SlotID,
			"date":          s.Date,
			"time":          s.Time,
			"trainer":       s.Trainer,
			"available":     s.Status == models.SlotStatusAvailable,
			"capacity_left": 1,
		})
	}

	c.JSON(http.StatusOK, gin.H{"slots": out})
}

func (h *DynamoAPIHandler) CreateBooking(c *gin.Context) {
	var req bookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.UserID == "" || req.SlotID == "" {
		writeMessageError(c, http.StatusBadRequest, "user_id and slot_id are required")
		return
	}

	now := time.Now().UTC()
	booking := models.BookingItem{
		BookingID: newID("booking"),
		UserID:    req.UserID,
		SlotID:    req.SlotID,
		Status:    models.BookingStatusBooked,
		CreatedAt: now.Format(time.RFC3339),
	}
	if err := h.service.CreateBooking(c.Request.Context(), booking); err != nil {
		if errors.Is(err, services.ErrActiveMembershipRequired) {
			writeMessageError(c, http.StatusForbidden, "active membership required to book sessions")
			return
		}
		if errors.Is(err, services.ErrDuplicateBooking) {
			writeMessageError(c, http.StatusConflict, "user already has a booking for this slot")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	slot, _ := h.service.GetSlotByID(c.Request.Context(), req.SlotID)
	date := req.Date
	timeValue := req.Time
	trainer := ""
	if slot != nil {
		if date == "" {
			date = slot.Date
		}
		if timeValue == "" {
			timeValue = slot.Time
		}
		trainer = slot.Trainer
	}

	if user, err := h.service.GetUserByID(c.Request.Context(), booking.UserID); err == nil && user != nil && strings.TrimSpace(user.Email) != "" {
		details := fmt.Sprintf("slot=%s", booking.SlotID)
		_ = h.emailService.SendBookingConfirmation(c.Request.Context(), user.Email, services.BookingConfirmationEmailData{
			UserName:       user.Name,
			Date:           date,
			Time:           timeValue,
			Trainer:        trainer,
			BookingDetails: details,
			BookingID:      booking.BookingID,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Session booked",
		"booking": gin.H{
			"id":      booking.BookingID,
			"user_id": booking.UserID,
			"slot_id": booking.SlotID,
			"date":    date,
			"time":    timeValue,
			"trainer": trainer,
			"status":  "confirmed",
		},
	})
}

func (h *DynamoAPIHandler) ContactForm(c *gin.Context) {
	var req contactFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Message) == "" {
		writeMessageError(c, http.StatusBadRequest, "name, email and message are required")
		return
	}

	now := time.Now().UTC()
	dateValue, timeValue := services.FormatEmailDateTime(now)
	subject := strings.TrimSpace(req.Subject)
	if subject == "" {
		subject = "Website contact form"
	}
	if err := h.emailService.SendContactFormMessage(c.Request.Context(), services.ContactFormEmailData{
		UserName:  strings.TrimSpace(req.Name),
		UserEmail: strings.TrimSpace(strings.ToLower(req.Email)),
		Subject:   subject,
		Message:   strings.TrimSpace(req.Message),
		Date:      dateValue,
		Time:      timeValue,
	}); err != nil {
		writeMessageError(c, http.StatusServiceUnavailable, "failed to send contact message")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Contact message received"})
}

func (h *DynamoAPIHandler) GetUserBookings(c *gin.Context) {
	targetUserID, ok := resolveScopedUserID(c, c.Param("userId"))
	if !ok {
		return
	}

	bookings, err := h.service.GetUserBookings(c.Request.Context(), targetUserID, 300)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	out := make([]gin.H, 0, len(bookings))
	for _, b := range bookings {
		slot, _ := h.service.GetSlotByID(c.Request.Context(), b.SlotID)
		date := ""
		timeValue := ""
		trainer := ""
		if slot != nil {
			date = slot.Date
			timeValue = slot.Time
			trainer = slot.Trainer
		}
		status := "confirmed"
		if b.Status == models.BookingStatusCancelled {
			status = "cancelled"
		}
		out = append(out, gin.H{
			"id":      b.BookingID,
			"user_id": b.UserID,
			"slot_id": b.SlotID,
			"date":    date,
			"time":    timeValue,
			"trainer": trainer,
			"status":  status,
		})
	}

	c.JSON(http.StatusOK, gin.H{"bookings": out})
}

func (h *DynamoAPIHandler) CancelBooking(c *gin.Context) {
	if err := h.service.CancelBooking(c.Request.Context(), c.Param("bookingId")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "booking not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled"})
}

func (h *DynamoAPIHandler) GetUserPayments(c *gin.Context) {
	targetUserID, ok := resolveScopedUserID(c, c.Param("userId"))
	if !ok {
		return
	}

	payments, err := h.service.GetUserPayments(c.Request.Context(), targetUserID, 300)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	out := make([]gin.H, 0, len(payments))
	for _, p := range payments {
		out = append(out, gin.H{
			"id":          p.PaymentID,
			"user_id":     p.UserID,
			"plan_id":     p.PlanID,
			"amount":      p.Amount,
			"amountEur":   p.Amount,
			"currency":    p.Currency,
			"description": "Membership payment",
			"status":      paymentStatusLabel(p.Status),
			"paid_at":     p.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"payments": out})
}

func (h *DynamoAPIHandler) CreateCheckoutSession(c *gin.Context) {
	userID, _ := c.Get("userID")
	authUserID, _ := userID.(string)
	if strings.TrimSpace(authUserID) == "" {
		writeMessageError(c, http.StatusUnauthorized, "invalid user in token")
		return
	}

	var req createCheckoutSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}

	planID := strings.TrimSpace(req.PlanID)
	if planID == "" {
		planID = strings.TrimSpace(req.PlanIDSnake)
	}
	if planID == "" {
		writeMessageError(c, http.StatusBadRequest, "planId is required")
		return
	}

	successURL := strings.TrimSpace(req.SuccessURL)
	if successURL == "" {
		successURL = strings.TrimSpace(req.SuccessURLAlt)
	}
	cancelURL := strings.TrimSpace(req.CancelURL)
	if cancelURL == "" {
		cancelURL = strings.TrimSpace(req.CancelURLAlt)
	}

	checkoutSession, err := h.stripeService.CreateCheckoutSession(c.Request.Context(), services.CheckoutSessionInput{
		UserID:     authUserID,
		PlanID:     planID,
		SuccessURL: successURL,
		CancelURL:  cancelURL,
	})
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserNotFound):
			writeMessageError(c, http.StatusNotFound, "user not found")
		case errors.Is(err, services.ErrPlanNotFound):
			writeMessageError(c, http.StatusNotFound, "plan not found")
		case errors.Is(err, services.ErrActiveMembershipExists):
			writeMessageError(c, http.StatusConflict, "user already has an active membership")
		case errors.Is(err, services.ErrStripeNotConfigured), errors.Is(err, services.ErrInvalidStripeConfig):
			writeMessageError(c, http.StatusServiceUnavailable, err.Error())
		default:
			writeMessageError(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Checkout session created",
		"paymentId":    checkoutSession.PaymentID,
		"sessionId":    checkoutSession.SessionID,
		"checkoutUrl":  checkoutSession.URL,
		"checkout_url": checkoutSession.URL,
		"payment_id":   checkoutSession.PaymentID,
		"session_id":   checkoutSession.SessionID,
	})
}

func (h *DynamoAPIHandler) StripeWebhook(c *gin.Context) {
	payload, err := c.GetRawData()
	if err != nil {
		writeMessageError(c, http.StatusBadRequest, "failed to read webhook body")
		return
	}

	err = h.stripeService.HandleWebhook(c.Request.Context(), payload, c.GetHeader("Stripe-Signature"))
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidStripeSignature):
			writeMessageError(c, http.StatusBadRequest, "invalid stripe signature")
		case errors.Is(err, services.ErrStripeNotConfigured), errors.Is(err, services.ErrInvalidStripeConfig):
			writeMessageError(c, http.StatusServiceUnavailable, err.Error())
		default:
			writeMessageError(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (h *DynamoAPIHandler) AdminListUsers(c *gin.Context) {
	users, err := h.service.ListUsers(c.Request.Context(), 500)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	items := make([]gin.H, 0)
	for _, u := range users {
		if search != "" {
			bucket := strings.ToLower(u.Name + " " + u.Email + " " + u.Phone + " " + u.UserID)
			if !strings.Contains(bucket, search) {
				continue
			}
		}
		items = append(items, gin.H{
			"id":        u.UserID,
			"name":      u.Name,
			"email":     u.Email,
			"phone":     u.Phone,
			"disabled":  u.Disabled,
			"role":      roleFromUserID(u.UserID),
			"createdAt": u.CreatedAt,
		})
	}

	page, pageSize := parsePage(c)
	paged, meta := paginate(items, page, pageSize)
	c.JSON(http.StatusOK, gin.H{"users": paged, "meta": meta})
}

func (h *DynamoAPIHandler) AdminGetUserByID(c *gin.Context) {
	user, err := h.service.GetUserByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if user == nil {
		writeMessageError(c, http.StatusNotFound, "user not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":        user.UserID,
			"name":      user.Name,
			"email":     user.Email,
			"phone":     user.Phone,
			"disabled":  user.Disabled,
			"role":      roleFromUserID(user.UserID),
			"createdAt": user.CreatedAt,
		},
	})
}

func (h *DynamoAPIHandler) AdminDisableUser(c *gin.Context) {
	var req disableUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.UserID == "" {
		writeMessageError(c, http.StatusBadRequest, "userId is required")
		return
	}
	user, err := h.service.DisableUser(c.Request.Context(), req.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "user not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "User disabled",
		"userId":   user.UserID,
		"disabled": user.Disabled,
	})
}

func (h *DynamoAPIHandler) AdminDeleteUser(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("id"))
	if userID == "" {
		writeMessageError(c, http.StatusBadRequest, "user id is required")
		return
	}
	if roleFromUserID(userID) == "admin" {
		writeMessageError(c, http.StatusForbidden, "admin user cannot be deleted")
		return
	}

	if err := h.service.DeleteUser(c.Request.Context(), userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "user not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted",
		"userId":  userID,
	})
}

func (h *DynamoAPIHandler) AdminResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.UserID == "" {
		writeMessageError(c, http.StatusBadRequest, "userId is required")
		return
	}
	user, temporaryPassword, err := h.service.ResetUserPassword(c.Request.Context(), req.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "user not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	now := time.Now().UTC()
	dateValue, timeValue := services.FormatEmailDateTime(now)
	if strings.TrimSpace(user.Email) != "" {
		_ = h.emailService.SendAdminPasswordChangeNotification(c.Request.Context(), user.Email, services.AdminPasswordChangeEmailData{
			UserName:          user.Name,
			TemporaryPassword: temporaryPassword,
			Date:              dateValue,
			Time:              timeValue,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"message":           "Password reset completed",
		"userId":            user.UserID,
		"temporaryPassword": temporaryPassword,
	})
}

func (h *DynamoAPIHandler) AdminListBookings(c *gin.Context) {
	bookings, err := h.service.ListBookings(c.Request.Context(), 500)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	items := make([]gin.H, 0)
	for _, b := range bookings {
		slot, _ := h.service.GetSlotByID(c.Request.Context(), b.SlotID)
		date := ""
		timeValue := ""
		trainer := ""
		if slot != nil {
			date = slot.Date
			timeValue = slot.Time
			trainer = slot.Trainer
		}
		status := "confirmed"
		if b.Status == models.BookingStatusCancelled {
			status = "cancelled"
		}
		candidate := strings.ToLower(fmt.Sprintf("%s %s %s %s", b.BookingID, b.UserID, b.SlotID, trainer))
		if search != "" && !strings.Contains(candidate, search) {
			continue
		}
		items = append(items, gin.H{
			"id":      b.BookingID,
			"user_id": b.UserID,
			"slot_id": b.SlotID,
			"date":    date,
			"time":    timeValue,
			"trainer": trainer,
			"status":  status,
		})
	}

	page, pageSize := parsePage(c)
	paged, meta := paginate(items, page, pageSize)
	c.JSON(http.StatusOK, gin.H{"bookings": paged, "meta": meta})
}

func (h *DynamoAPIHandler) AdminCancelBooking(c *gin.Context) {
	var req adminCancelBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.BookingID == "" {
		writeMessageError(c, http.StatusBadRequest, "bookingId is required")
		return
	}
	if err := h.service.CancelBooking(c.Request.Context(), req.BookingID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "booking not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled"})
}

func (h *DynamoAPIHandler) AdminCreateSlot(c *gin.Context) {
	var req adminCreateSlotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}

	date := strings.TrimSpace(req.Date)
	timeValue := strings.TrimSpace(req.Time)
	trainer := strings.TrimSpace(req.Trainer)
	if date == "" || timeValue == "" || trainer == "" {
		writeMessageError(c, http.StatusBadRequest, "date, time and trainer are required")
		return
	}

	slotID := strings.TrimSpace(req.SlotID)
	if slotID == "" {
		slotID = strings.TrimSpace(req.SlotIDSnake)
	}
	if slotID == "" {
		slotID = newID("slot")
	}

	dateTime := strings.TrimSpace(req.DateTime)
	if dateTime == "" {
		dateTime = strings.TrimSpace(req.DateTimeSnake)
	}
	if dateTime == "" {
		dateTime = fmt.Sprintf("%sT%s", date, timeValue)
	}

	status := strings.TrimSpace(strings.ToLower(req.Status))
	if status == "" {
		status = models.SlotStatusAvailable
	}
	if status != models.SlotStatusAvailable && status != models.SlotStatusBooked {
		writeMessageError(c, http.StatusBadRequest, "status must be available or booked")
		return
	}

	slot := models.SlotItem{
		SlotID:   slotID,
		Date:     date,
		Time:     timeValue,
		DateTime: dateTime,
		Trainer:  trainer,
		Status:   status,
	}

	if err := h.service.CreateSlot(c.Request.Context(), slot); err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			writeMessageError(c, http.StatusConflict, "slot already exists")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Slot created",
		"slot": gin.H{
			"id":        slot.SlotID,
			"slot_id":   slot.SlotID,
			"date":      slot.Date,
			"time":      slot.Time,
			"date_time": slot.DateTime,
			"trainer":   slot.Trainer,
			"status":    slot.Status,
		},
	})
}

func (h *DynamoAPIHandler) AdminDeleteSlot(c *gin.Context) {
	slotID := strings.TrimSpace(c.Param("slotId"))
	if slotID == "" {
		writeMessageError(c, http.StatusBadRequest, "slotId is required")
		return
	}

	if err := h.service.DeleteSlot(c.Request.Context(), slotID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "slot not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Slot deleted"})
}

func (h *DynamoAPIHandler) AdminListMemberships(c *gin.Context) {
	memberships, err := h.service.ListMemberships(c.Request.Context(), 500)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	items := make([]gin.H, 0)
	userNameByID := map[string]string{}
	for _, m := range memberships {
		userName, ok := userNameByID[m.UserID]
		if !ok {
			userName = ""
			user, userErr := h.service.GetUserByID(c.Request.Context(), m.UserID)
			if userErr == nil && user != nil {
				userName = user.Name
			}
			userNameByID[m.UserID] = userName
		}

		candidate := strings.ToLower(fmt.Sprintf("%s %s %s", m.MembershipID, m.UserID, m.PlanID))
		if userName != "" {
			candidate += " " + strings.ToLower(userName)
		}
		if search != "" && !strings.Contains(candidate, search) {
			continue
		}
		items = append(items, gin.H{
			"id":         m.MembershipID,
			"user_id":    m.UserID,
			"user_name":  userName,
			"userName":   userName,
			"name":       userName,
			"plan_name":  m.PlanID,
			"status":     m.Status,
			"started_at": m.StartDate,
			"expires_at": m.EndDate,
		})
	}

	page, pageSize := parsePage(c)
	paged, meta := paginate(items, page, pageSize)
	c.JSON(http.StatusOK, gin.H{"memberships": paged, "meta": meta})
}

func (h *DynamoAPIHandler) AdminCreateMembership(c *gin.Context) {
	var req adminCreateMembershipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		userID = strings.TrimSpace(req.UserIDSnake)
	}
	planID := strings.TrimSpace(req.PlanID)
	if planID == "" {
		planID = strings.TrimSpace(req.PlanIDSnake)
	}
	planName := strings.TrimSpace(req.PlanName)
	if planName == "" {
		planName = strings.TrimSpace(req.PlanNameSnake)
	}

	if userID == "" {
		writeMessageError(c, http.StatusBadRequest, "userId is required")
		return
	}
	if planID == "" && planName == "" {
		writeMessageError(c, http.StatusBadRequest, "planId or planName is required")
		return
	}
	if planID == "" {
		plans, err := h.service.GetPlans(c.Request.Context(), 500)
		if err != nil {
			writeMessageError(c, http.StatusInternalServerError, err.Error())
			return
		}
		for _, p := range plans {
			if strings.EqualFold(strings.TrimSpace(p.Name), planName) {
				planID = p.PlanID
				break
			}
		}
		if planID == "" {
			planID = slugID("plan", planName)
		}
	}

	if req.DurationDays <= 0 {
		req.DurationDays = req.DurationDaysAlt
	}
	if req.DurationDays <= 0 {
		req.DurationDays = 30
	}

	now := time.Now().UTC()
	membership := models.MembershipItem{
		MembershipID: newID("membership"),
		UserID:       userID,
		PlanID:       planID,
		StartDate:    now.Format(time.RFC3339),
		EndDate:      now.AddDate(0, 0, req.DurationDays).Format(time.RFC3339),
		Status:       models.MembershipStatusActive,
	}
	if err := h.service.CreateMembership(c.Request.Context(), membership); err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Membership assigned"})
}

func (h *DynamoAPIHandler) AdminListPlans(c *gin.Context) {
	plans, err := h.service.GetPlans(c.Request.Context(), 500)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	items := make([]gin.H, 0, len(plans))
	for _, p := range plans {
		items = append(items, gin.H{
			"id":           p.PlanID,
			"name":         p.Name,
			"description":  p.Description,
			"price":        centsToMoneyString(p.Price),
			"priceCents":   p.Price,
			"durationDays": p.DurationDays,
		})
	}
	c.JSON(http.StatusOK, gin.H{"plans": items})
}

func (h *DynamoAPIHandler) AdminCreatePlan(c *gin.Context) {
	var req createPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeMessageError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" || req.DurationDays <= 0 {
		writeMessageError(c, http.StatusBadRequest, "name and durationDays are required")
		return
	}

	plan := models.MembershipPlanItem{
		PlanID:       slugID("plan", req.Name),
		Name:         req.Name,
		Description:  req.Description,
		Price:        0,
		DurationDays: req.DurationDays,
	}

	if req.PriceCents > 0 {
		plan.Price = req.PriceCents
	} else {
		cents, err := moneyToCents(req.Price)
		if err != nil {
			writeMessageError(c, http.StatusBadRequest, err.Error())
			return
		}
		plan.Price = cents
	}
	if plan.Price <= 0 {
		writeMessageError(c, http.StatusBadRequest, "price is required")
		return
	}

	if err := h.service.CreatePlan(c.Request.Context(), plan); err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			writeMessageError(c, http.StatusConflict, "plan already exists")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Plan created"})
}

func (h *DynamoAPIHandler) DeleteMembershipPlan(c *gin.Context) {
	if err := h.service.DeletePlan(c.Request.Context(), c.Param("planId")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeMessageError(c, http.StatusNotFound, "plan not found")
			return
		}
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Plan deleted"})
}

func (h *DynamoAPIHandler) AdminListPayments(c *gin.Context) {
	payments, err := h.service.ListPayments(c.Request.Context(), 500)
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}

	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	items := make([]gin.H, 0)
	for _, p := range payments {
		candidate := strings.ToLower(fmt.Sprintf("%s %s %s", p.PaymentID, p.UserID, p.StripePaymentID))
		if search != "" && !strings.Contains(candidate, search) {
			continue
		}
		items = append(items, gin.H{
			"id":                  p.PaymentID,
			"user_id":             p.UserID,
			"plan_id":             p.PlanID,
			"amount":              p.Amount,
			"amountEur":           p.Amount,
			"currency":            p.Currency,
			"description":         "Membership payment",
			"status":              paymentStatusLabel(p.Status),
			"paid_at":             p.CreatedAt,
			"stripeTransactionId": p.StripePaymentID,
			"checkoutSessionId":   p.CheckoutSession,
		})
	}

	page, pageSize := parsePage(c)
	paged, meta := paginate(items, page, pageSize)
	c.JSON(http.StatusOK, gin.H{"payments": paged, "meta": meta})
}

func (h *DynamoAPIHandler) AdminAnalytics(c *gin.Context) {
	analytics, err := h.service.GetDashboardAnalytics(c.Request.Context())
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	activeMemberships, err := h.service.CountActiveMemberships(c.Request.Context())
	if err != nil {
		writeMessageError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"totalUsers":        analytics.UsersCount,
		"activeMemberships": activeMemberships,
		"totalBookings":     analytics.BookingsCount,
		"monthlyRevenue":    analytics.Revenue,
	})
}

func newID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UTC().UnixNano())
}

func slugID(prefix, input string) string {
	normalized := strings.ToLower(strings.TrimSpace(input))
	normalized = strings.ReplaceAll(normalized, " ", "_")
	normalized = strings.ReplaceAll(normalized, "-", "_")
	if normalized == "" {
		normalized = fmt.Sprintf("%d", time.Now().UTC().UnixNano())
	}
	return prefix + "_" + normalized
}

func parsePage(c *gin.Context) (int, int) {
	page := 1
	pageSize := 10
	if raw := c.Query("page"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			page = n
		}
	}
	if raw := c.Query("pageSize"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			pageSize = n
		}
	}
	return page, pageSize
}

func paginate(items []gin.H, page, pageSize int) ([]gin.H, pageMeta) {
	total := len(items)
	totalPages := 1
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(pageSize)))
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []gin.H{}, pageMeta{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], pageMeta{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}
}

func writeMessageError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message})
}

func paymentStatusLabel(status string) string {
	switch status {
	case models.PaymentStatusSucceeded:
		return "paid"
	case models.PaymentStatusFailed:
		return "failed"
	default:
		return "pending"
	}
}

func authorizeSelfOrAdmin(c *gin.Context, targetUserID string) bool {
	targetUserID = strings.TrimSpace(targetUserID)
	if targetUserID == "" {
		writeMessageError(c, http.StatusBadRequest, "invalid user id")
		return false
	}

	requester, _ := c.Get("userID")
	requesterID, _ := requester.(string)
	requesterID = strings.TrimSpace(requesterID)

	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)

	if requesterID == targetUserID || role == "admin" {
		return true
	}

	writeMessageError(c, http.StatusForbidden, "forbidden")
	return false
}

func resolveScopedUserID(c *gin.Context, requestedUserID string) (string, bool) {
	requester, _ := c.Get("userID")
	requesterID, _ := requester.(string)
	requesterID = strings.TrimSpace(requesterID)
	if requesterID == "" {
		writeMessageError(c, http.StatusUnauthorized, "invalid user in token")
		return "", false
	}

	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	if role == "admin" {
		targetUserID := strings.TrimSpace(requestedUserID)
		if targetUserID == "" {
			writeMessageError(c, http.StatusBadRequest, "invalid user id")
			return "", false
		}
		return targetUserID, true
	}

	targetUserID := strings.TrimSpace(requestedUserID)
	if targetUserID == "" || targetUserID == "undefined" || strings.EqualFold(targetUserID, "me") || strings.EqualFold(targetUserID, "self") {
		return requesterID, true
	}
	if targetUserID != requesterID {
		return requesterID, true
	}

	return requesterID, true
}
