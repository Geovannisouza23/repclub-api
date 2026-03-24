package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"repclub-api/internal/models"
	"repclub-api/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailAlreadyRegistered = errors.New("email already registered")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrPasswordResetUnavailable = errors.New("password reset is not available for this account")

type AuthService interface {
	Register(ctx context.Context, name, email, phone, password string) (*models.UserItem, error)
	Login(ctx context.Context, email, password string) (string, *models.UserItem, error)
	ForgotPassword(ctx context.Context, email string) error
	CreateMockSession(ctx context.Context, userID, name, email, role string) (string, *models.UserItem, error)
}

type authService struct {
	repo               repository.DynamoRepository
	emailService       EmailService
	jwtSecret          string
	adminEmail         string
	adminPassword      string
	enabledMockSession bool
}

var ErrMockSessionDisabled = errors.New("mock session is disabled")

func NewAuthService(
	repo repository.DynamoRepository,
	emailService EmailService,
	jwtSecret string,
	adminEmail string,
	adminPassword string,
	enableMockSession bool,
) AuthService {
	return &authService{
		repo:               repo,
		emailService:       emailService,
		jwtSecret:          jwtSecret,
		adminEmail:         strings.TrimSpace(strings.ToLower(adminEmail)),
		adminPassword:      adminPassword,
		enabledMockSession: enableMockSession,
	}
}

func (s *authService) Register(ctx context.Context, name, email, phone, password string) (*models.UserItem, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	name = strings.TrimSpace(name)
	phone = strings.TrimSpace(phone)

	if name == "" || email == "" || password == "" {
		return nil, errors.New("name, email and password are required")
	}
	if len(password) < 8 {
		return nil, errors.New("password must have at least 8 characters")
	}

	existing, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailAlreadyRegistered
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.UserItem{
		UserID:       uuid.NewString(),
		Name:         name,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}

	if err := s.repo.CreateUser(ctx, *user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, *models.UserItem, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return "", nil, ErrInvalidCredentials
	}

	if email == s.adminEmail && password == s.adminPassword {
		now := time.Now().UTC()
		adminUser := &models.UserItem{
			UserID:    "admin",
			Name:      "Admin",
			Email:     s.adminEmail,
			CreatedAt: now.Format(time.RFC3339),
		}
		claims := jwt.MapClaims{
			"sub":   adminUser.UserID,
			"email": adminUser.Email,
			"role":  "admin",
			"iat":   now.Unix(),
			"exp":   now.Add(24 * time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(s.jwtSecret))
		if err != nil {
			return "", nil, err
		}

		return tokenString, adminUser, nil
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, ErrInvalidCredentials
	}
	if user.Disabled {
		return "", nil, ErrUserDisabled
	}
	if user.PasswordHash == "" {
		return "", nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	claims := jwt.MapClaims{
		"sub":   user.UserID,
		"email": user.Email,
		"role":  "user",
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return tokenString, user, nil
}

func (s *authService) ForgotPassword(ctx context.Context, email string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return errors.New("email is required")
	}
	if s.emailService == nil || !s.emailService.Available() {
		return ErrPasswordResetUnavailable
	}
	if email == s.adminEmail {
		return nil
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user == nil {
		return nil
	}
	if user.Disabled {
		return nil
	}

	temporaryPassword, err := generateTemporaryPassword()
	if err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(temporaryPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	oldHash := user.PasswordHash
	updatedUser, err := s.repo.UpdateUserPasswordHash(ctx, user.UserID, string(hash))
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	dateValue, timeValue := FormatEmailDateTime(now)
	if err := s.emailService.SendPasswordReset(ctx, updatedUser.Email, PasswordResetEmailData{
		UserName:          updatedUser.Name,
		TemporaryPassword: temporaryPassword,
		Date:              dateValue,
		Time:              timeValue,
	}); err != nil {
		_, rollbackErr := s.repo.UpdateUserPasswordHash(ctx, user.UserID, oldHash)
		if rollbackErr != nil {
			return errors.Join(ErrPasswordResetUnavailable, err, rollbackErr)
		}
		return errors.Join(ErrPasswordResetUnavailable, err)
	}

	return nil
}

func (s *authService) CreateMockSession(ctx context.Context, userID, name, email, role string) (string, *models.UserItem, error) {
	if !s.enabledMockSession {
		return "", nil, ErrMockSessionDisabled
	}

	if strings.TrimSpace(userID) == "" {
		userID = uuid.NewString()
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Mock User"
	}
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		email = "mock.user@repclub.local"
	}
	role = strings.TrimSpace(strings.ToLower(role))
	if role == "" {
		role = "user"
	}

	now := time.Now().UTC()
	user := &models.UserItem{
		UserID:    userID,
		Name:      name,
		Email:     email,
		CreatedAt: now.Format(time.RFC3339),
	}

	if role != "admin" {
		persistedUser, err := s.ensureMockUser(ctx, user)
		if err != nil {
			return "", nil, err
		}
		user = persistedUser
	}

	claims := jwt.MapClaims{
		"sub":   user.UserID,
		"email": user.Email,
		"role":  role,
		"iat":   now.Unix(),
		"exp":   now.Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return tokenString, user, nil
}

func (s *authService) ensureMockUser(ctx context.Context, candidate *models.UserItem) (*models.UserItem, error) {
	existingByID, err := s.repo.GetUserByID(ctx, candidate.UserID)
	if err != nil {
		return nil, err
	}
	if existingByID != nil {
		if existingByID.Disabled {
			return nil, ErrUserDisabled
		}
		return existingByID, nil
	}

	existingByEmail, err := s.repo.GetUserByEmail(ctx, candidate.Email)
	if err != nil {
		return nil, err
	}
	if existingByEmail != nil {
		if existingByEmail.Disabled {
			return nil, ErrUserDisabled
		}
		return existingByEmail, nil
	}

	if err := s.repo.CreateUser(ctx, *candidate); err != nil {
		return nil, err
	}

	return candidate, nil
}
