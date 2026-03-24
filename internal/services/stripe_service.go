package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"repclub-api/config"
	"repclub-api/internal/models"
	"repclub-api/internal/repository"

	"github.com/google/uuid"
)

var ErrStripeNotConfigured = errors.New("stripe is not configured")
var ErrInvalidStripeConfig = errors.New("stripe configuration is invalid")
var ErrInvalidStripeSignature = errors.New("invalid stripe signature")
var ErrUserNotFound = errors.New("user not found")
var ErrPlanNotFound = errors.New("plan not found")
var ErrActiveMembershipExists = errors.New("user already has an active membership")

type CheckoutSessionInput struct {
	UserID     string
	PlanID     string
	SuccessURL string
	CancelURL  string
}

type CheckoutSessionOutput struct {
	PaymentID string
	SessionID string
	URL       string
}

type StripeService interface {
	CreateCheckoutSession(ctx context.Context, input CheckoutSessionInput) (*CheckoutSessionOutput, error)
	HandleWebhook(ctx context.Context, payload []byte, signature string) error
}

type stripeService struct {
	repo              repository.DynamoRepository
	emailService      EmailService
	secretKey         string
	webhookSecret     string
	defaultSuccessURL string
	defaultCancelURL  string
	currency          string
	httpClient        *http.Client
}

type checkoutSessionWebhookPayload struct {
	ID                string            `json:"id"`
	ClientReferenceID string            `json:"client_reference_id"`
	PaymentIntent     string            `json:"payment_intent"`
	PaymentStatus     string            `json:"payment_status"`
	Metadata          map[string]string `json:"metadata"`
}

type paymentIntentWebhookPayload struct {
	ID       string            `json:"id"`
	Metadata map[string]string `json:"metadata"`
}

type stripeEventPayload struct {
	Type string `json:"type"`
	Data struct {
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}

type stripeCheckoutSessionResponse struct {
	ID    string `json:"id"`
	URL   string `json:"url"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewStripeService(repo repository.DynamoRepository, cfg *config.Config, emailService EmailService) StripeService {
	return &stripeService{
		repo:              repo,
		emailService:      emailService,
		secretKey:         strings.TrimSpace(cfg.StripeSecretKey),
		webhookSecret:     strings.TrimSpace(cfg.StripeWebhookSecret),
		defaultSuccessURL: strings.TrimSpace(cfg.StripeSuccessURL),
		defaultCancelURL:  strings.TrimSpace(cfg.StripeCancelURL),
		currency:          normalizedCurrency(cfg.StripeCurrency),
		httpClient:        &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *stripeService) CreateCheckoutSession(ctx context.Context, input CheckoutSessionInput) (*CheckoutSessionOutput, error) {
	if err := s.validateSecretKey(); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByID(ctx, strings.TrimSpace(input.UserID))
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	plan, err := s.resolvePlan(ctx, input.PlanID)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, ErrPlanNotFound
	}

	existingMembership, err := s.repo.GetUserMembership(ctx, user.UserID)
	if err != nil {
		return nil, err
	}
	if existingMembership != nil {
		return nil, ErrActiveMembershipExists
	}

	successURL, err := resolveCheckoutURL(input.SuccessURL, s.defaultSuccessURL, true)
	if err != nil {
		return nil, err
	}
	cancelURL, err := resolveCheckoutURL(input.CancelURL, s.defaultCancelURL, false)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	payment := models.PaymentItem{
		PaymentID: fmt.Sprintf("payment_%s", uuid.NewString()),
		UserID:    user.UserID,
		PlanID:    plan.PlanID,
		Currency:  s.currency,
		Amount:    plan.Price,
		Status:    models.PaymentStatusPending,
		CreatedAt: now.Format(time.RFC3339),
	}
	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}

	stripeSession, err := s.createStripeCheckoutSession(ctx, payment, plan, strings.TrimSpace(user.Email), successURL, cancelURL)
	if err != nil {
		payment.Status = models.PaymentStatusFailed
		_ = s.repo.UpdatePayment(ctx, payment)
		return nil, err
	}

	payment.CheckoutSession = stripeSession.ID
	if err := s.repo.UpdatePayment(ctx, payment); err != nil {
		return nil, err
	}

	return &CheckoutSessionOutput{
		PaymentID: payment.PaymentID,
		SessionID: stripeSession.ID,
		URL:       stripeSession.URL,
	}, nil
}

func (s *stripeService) HandleWebhook(ctx context.Context, payload []byte, signature string) error {
	if err := s.validateWebhookSecret(); err != nil {
		log.Printf("stripe webhook skipped: %v", err)
		return err
	}

	if err := validateStripeSignature(payload, signature, s.webhookSecret); err != nil {
		log.Printf("stripe webhook signature invalid: %v", err)
		return err
	}

	var event stripeEventPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	log.Printf("stripe webhook received: type=%s", event.Type)

	switch event.Type {
	case "checkout.session.completed":
		var sessionPayload checkoutSessionWebhookPayload
		if err := json.Unmarshal(event.Data.Object, &sessionPayload); err != nil {
			return err
		}
		log.Printf("stripe checkout completed: session_id=%s payment_status=%s", sessionPayload.ID, sessionPayload.PaymentStatus)
		return s.handleCheckoutCompleted(ctx, sessionPayload)
	case "checkout.session.expired":
		var sessionPayload checkoutSessionWebhookPayload
		if err := json.Unmarshal(event.Data.Object, &sessionPayload); err != nil {
			return err
		}
		log.Printf("stripe checkout expired: session_id=%s", sessionPayload.ID)
		return s.markPaymentFailed(ctx, paymentIDFromMetadata(sessionPayload.ClientReferenceID, sessionPayload.Metadata), "", sessionPayload.ID)
	case "payment_intent.payment_failed":
		var intentPayload paymentIntentWebhookPayload
		if err := json.Unmarshal(event.Data.Object, &intentPayload); err != nil {
			return err
		}
		log.Printf("stripe payment failed: payment_intent_id=%s", intentPayload.ID)
		return s.markPaymentFailed(ctx, paymentIDFromMetadata("", intentPayload.Metadata), intentPayload.ID, "")
	default:
		return nil
	}
}

func (s *stripeService) handleCheckoutCompleted(ctx context.Context, sessionPayload checkoutSessionWebhookPayload) error {
	if !strings.EqualFold(strings.TrimSpace(sessionPayload.PaymentStatus), "paid") {
		log.Printf("stripe checkout completed ignored: payment_status=%s", sessionPayload.PaymentStatus)
		return nil
	}

	paymentID := paymentIDFromMetadata(sessionPayload.ClientReferenceID, sessionPayload.Metadata)
	if paymentID == "" {
		log.Printf("stripe checkout completed ignored: missing payment_id in metadata")
		return nil
	}

	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil {
		log.Printf("stripe checkout completed ignored: payment not found: payment_id=%s", paymentID)
		return nil
	}
	if payment.Status == models.PaymentStatusSucceeded {
		log.Printf("stripe checkout completed ignored: already succeeded: payment_id=%s", paymentID)
		return nil
	}

	if payment.PlanID == "" {
		payment.PlanID = strings.TrimSpace(sessionPayload.Metadata["plan_id"])
	}
	payment.Status = models.PaymentStatusSucceeded
	payment.CheckoutSession = sessionPayload.ID
	payment.StripePaymentID = strings.TrimSpace(sessionPayload.PaymentIntent)
	if err := s.repo.UpdatePayment(ctx, *payment); err != nil {
		return err
	}
	log.Printf("stripe payment marked succeeded: payment_id=%s user_id=%s", payment.PaymentID, payment.UserID)

	existingMembership, err := s.repo.GetUserMembership(ctx, payment.UserID)
	if err != nil {
		return err
	}
	if existingMembership != nil {
		log.Printf("stripe payment email skipped: membership already exists: user_id=%s", payment.UserID)
		return nil
	}

	plan, err := s.repo.GetPlanByID(ctx, payment.PlanID)
	if err != nil {
		return err
	}
	if plan == nil {
		return ErrPlanNotFound
	}

	durationDays := plan.DurationDays
	if durationDays <= 0 {
		durationDays = 30
	}

	now := time.Now().UTC()
	membership := models.MembershipItem{
		MembershipID: fmt.Sprintf("membership_%s", uuid.NewString()),
		UserID:       payment.UserID,
		PlanID:       payment.PlanID,
		StartDate:    now.Format(time.RFC3339),
		EndDate:      now.AddDate(0, 0, durationDays).Format(time.RFC3339),
		Status:       models.MembershipStatusActive,
	}
	if err := s.repo.CreateMembership(ctx, membership); err != nil {
		return err
	}
	log.Printf("stripe membership created: membership_id=%s user_id=%s plan_id=%s", membership.MembershipID, membership.UserID, membership.PlanID)

	if user, err := s.repo.GetUserByID(ctx, payment.UserID); err == nil && user != nil && strings.TrimSpace(user.Email) != "" {
		dateValue, timeValue := FormatEmailDateTime(now)
		amountValue := fmt.Sprintf("%.2f %s", float64(payment.Amount)/100, strings.ToUpper(payment.Currency))
		if err := s.emailService.SendPaymentConfirmation(ctx, user.Email, PaymentConfirmationEmailData{
			UserName:         user.Name,
			PlanName:         plan.Name,
			Amount:           amountValue,
			Date:             dateValue,
			Time:             timeValue,
			MembershipEndsAt: membership.EndDate,
			PaymentID:        payment.PaymentID,
		}); err != nil {
			log.Printf("stripe payment email failed: payment_id=%s to=%s err=%v", payment.PaymentID, user.Email, err)
		}
	} else if err != nil {
		log.Printf("stripe payment email skipped: failed to load user: user_id=%s err=%v", payment.UserID, err)
	} else {
		log.Printf("stripe payment email skipped: missing user email: user_id=%s", payment.UserID)
	}

	return nil
}

func (s *stripeService) markPaymentFailed(ctx context.Context, paymentID, stripePaymentID, checkoutSessionID string) error {
	if strings.TrimSpace(paymentID) == "" {
		return nil
	}

	payment, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment == nil || payment.Status == models.PaymentStatusSucceeded {
		return nil
	}

	payment.Status = models.PaymentStatusFailed
	if strings.TrimSpace(stripePaymentID) != "" {
		payment.StripePaymentID = strings.TrimSpace(stripePaymentID)
	}
	if strings.TrimSpace(checkoutSessionID) != "" {
		payment.CheckoutSession = strings.TrimSpace(checkoutSessionID)
	}
	return s.repo.UpdatePayment(ctx, *payment)
}

func (s *stripeService) validateSecretKey() error {
	secretKey := strings.TrimSpace(s.secretKey)
	if secretKey == "" {
		return ErrStripeNotConfigured
	}
	if !strings.HasPrefix(secretKey, "sk_") {
		return fmt.Errorf("%w: STRIPE_SECRET_KEY must start with sk_", ErrInvalidStripeConfig)
	}
	return nil
}

func (s *stripeService) validateWebhookSecret() error {
	if strings.TrimSpace(s.webhookSecret) == "" {
		return ErrStripeNotConfigured
	}
	if !strings.HasPrefix(strings.TrimSpace(s.webhookSecret), "whsec_") {
		return fmt.Errorf("%w: STRIPE_WEBHOOK_SECRET must start with whsec_", ErrInvalidStripeConfig)
	}
	return nil
}

func normalizedCurrency(value string) string {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return "eur"
	}
	return trimmed
}

func resolveCheckoutURL(overrideURL, fallbackURL string, includeSessionID bool) (string, error) {
	resolved := strings.TrimSpace(overrideURL)
	if resolved == "" {
		resolved = strings.TrimSpace(fallbackURL)
	}
	if resolved == "" {
		return "", fmt.Errorf("%w: missing checkout redirect URL", ErrInvalidStripeConfig)
	}
	if includeSessionID && !strings.Contains(resolved, "{CHECKOUT_SESSION_ID}") {
		separator := "?session_id={CHECKOUT_SESSION_ID}"
		if strings.Contains(resolved, "?") {
			separator = "&session_id={CHECKOUT_SESSION_ID}"
		}
		resolved += separator
	}
	return resolved, nil
}

func paymentIDFromMetadata(clientReferenceID string, metadata map[string]string) string {
	if metadata != nil {
		if paymentID := strings.TrimSpace(metadata["payment_id"]); paymentID != "" {
			return paymentID
		}
	}
	return strings.TrimSpace(clientReferenceID)
}

func (s *stripeService) resolvePlan(ctx context.Context, rawPlanID string) (*models.MembershipPlanItem, error) {
	planID := strings.TrimSpace(rawPlanID)
	if planID == "" {
		return nil, nil
	}

	plan, err := s.repo.GetPlanByID(ctx, planID)
	if err != nil {
		return nil, err
	}
	if plan != nil {
		return plan, nil
	}

	plans, err := s.repo.GetPlans(ctx, 500)
	if err != nil {
		return nil, err
	}

	normalizedInput := normalizePlanLookup(planID)
	for _, candidate := range plans {
		if strings.EqualFold(strings.TrimSpace(candidate.PlanID), planID) {
			copy := candidate
			return &copy, nil
		}
		if normalizePlanLookup(candidate.PlanID) == normalizedInput {
			copy := candidate
			return &copy, nil
		}
		if strings.EqualFold(strings.TrimSpace(candidate.Name), planID) {
			copy := candidate
			return &copy, nil
		}
		if normalizePlanLookup(candidate.Name) == normalizedInput {
			copy := candidate
			return &copy, nil
		}
	}

	return nil, nil
}

func normalizePlanLookup(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	normalized = strings.ReplaceAll(normalized, " ", "_")
	return normalized
}

func (s *stripeService) createStripeCheckoutSession(ctx context.Context, payment models.PaymentItem, plan *models.MembershipPlanItem, customerEmail, successURL, cancelURL string) (*stripeCheckoutSessionResponse, error) {
	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("success_url", successURL)
	form.Set("cancel_url", cancelURL)
	form.Set("client_reference_id", payment.PaymentID)
	form.Set("billing_address_collection", "required")
	form.Set("phone_number_collection[enabled]", "true")
	form.Set("metadata[payment_id]", payment.PaymentID)
	form.Set("metadata[user_id]", payment.UserID)
	form.Set("metadata[plan_id]", payment.PlanID)
	form.Set("payment_intent_data[description]", fmt.Sprintf("RepClub membership payment for %s", plan.Name))
	form.Set("payment_intent_data[metadata][payment_id]", payment.PaymentID)
	form.Set("payment_intent_data[metadata][user_id]", payment.UserID)
	form.Set("payment_intent_data[metadata][plan_id]", payment.PlanID)
	form.Set("line_items[0][quantity]", "1")
	form.Set("line_items[0][price_data][currency]", s.currency)
	form.Set("line_items[0][price_data][unit_amount]", strconv.FormatInt(plan.Price, 10))
	form.Set("line_items[0][price_data][product_data][name]", plan.Name)
	if strings.TrimSpace(plan.Description) != "" {
		form.Set("line_items[0][price_data][product_data][description]", strings.TrimSpace(plan.Description))
	}
	if strings.TrimSpace(customerEmail) != "" {
		form.Set("customer_email", strings.TrimSpace(customerEmail))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.secretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var stripeResp stripeCheckoutSessionResponse
	if err := json.Unmarshal(body, &stripeResp); err != nil {
		return nil, err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		if stripeResp.Error != nil && strings.TrimSpace(stripeResp.Error.Message) != "" {
			return nil, errors.New(strings.TrimSpace(stripeResp.Error.Message))
		}
		return nil, fmt.Errorf("stripe checkout session request failed with status %d", resp.StatusCode)
	}
	if strings.TrimSpace(stripeResp.ID) == "" || strings.TrimSpace(stripeResp.URL) == "" {
		return nil, errors.New("stripe checkout session response is missing id or url")
	}

	return &stripeResp, nil
}

func validateStripeSignature(payload []byte, signatureHeader, secret string) error {
	timestamp, signatures, err := parseStripeSignature(signatureHeader)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidStripeSignature, err)
	}
	if time.Since(time.Unix(timestamp, 0)) > 5*time.Minute {
		return fmt.Errorf("%w: webhook timestamp outside tolerance", ErrInvalidStripeSignature)
	}

	signedPayload := fmt.Sprintf("%d.%s", timestamp, payload)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signedPayload))
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	for _, candidate := range signatures {
		if hmac.Equal([]byte(candidate), []byte(expectedSignature)) {
			return nil
		}
	}

	return fmt.Errorf("%w: no matching v1 signature", ErrInvalidStripeSignature)
}

func parseStripeSignature(signatureHeader string) (int64, []string, error) {
	parts := strings.Split(signatureHeader, ",")
	var timestamp int64
	var signatures []string

	for _, part := range parts {
		pieces := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(pieces) != 2 {
			continue
		}

		switch pieces[0] {
		case "t":
			parsedTimestamp, err := strconv.ParseInt(strings.TrimSpace(pieces[1]), 10, 64)
			if err != nil {
				return 0, nil, err
			}
			timestamp = parsedTimestamp
		case "v1":
			signatures = append(signatures, strings.TrimSpace(pieces[1]))
		}
	}

	if timestamp == 0 {
		return 0, nil, errors.New("missing timestamp in Stripe-Signature header")
	}
	if len(signatures) == 0 {
		return 0, nil, errors.New("missing v1 signature in Stripe-Signature header")
	}

	return timestamp, signatures, nil
}
