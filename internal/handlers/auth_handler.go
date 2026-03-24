package handlers

import (
	"errors"
	"io"
	"net/http"

	"repclub-api/internal/models"
	"repclub-api/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth         services.AuthService
	emailService services.EmailService
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type MockSessionRequest struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

const authTokenTTLSeconds = 86400

func NewAuthHandler(auth services.AuthService, emailService services.EmailService) *AuthHandler {
	return &AuthHandler{auth: auth, emailService: emailService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user, err := h.auth.Register(c.Request.Context(), req.Name, req.Email, req.Phone, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyRegistered) {
			c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	token, _, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create auth session"})
		return
	}

	writeAuthSession(c, token, user, "user")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	token, user, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrUserDisabled) {
			c.JSON(http.StatusForbidden, gin.H{"message": err.Error()})
			return
		}
		if errors.Is(err, services.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	writeAuthSession(c, token, user, roleFromUserID(user.UserID))
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	err := h.auth.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		if errors.Is(err, services.ErrPasswordResetUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"message": "password reset is temporarily unavailable"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "If the email exists, password reset instructions were sent",
	})
}

func (h *AuthHandler) MockSession(c *gin.Context) {
	var req MockSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if errors.Is(err, io.EOF) {
			req = MockSessionRequest{}
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
	}

	token, user, err := h.auth.CreateMockSession(c.Request.Context(), req.UserID, req.Name, req.Email, req.Role)
	if err != nil {
		if errors.Is(err, services.ErrUserDisabled) {
			c.JSON(http.StatusForbidden, gin.H{"message": err.Error()})
			return
		}
		if errors.Is(err, services.ErrMockSessionDisabled) {
			c.JSON(http.StatusForbidden, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	writeAuthSession(c, token, user, effectiveRole(req.Role))
}

func writeAuthSession(c *gin.Context, token string, user *models.UserItem, role string) {
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_in": authTokenTTLSeconds,
		"user": gin.H{
			"user_id":    user.UserID,
			"name":       user.Name,
			"email":      user.Email,
			"role":       role,
			"phone":      user.Phone,
			"created_at": user.CreatedAt,
		},
	})
}

func roleFromUserID(userID string) string {
	if userID == "admin" {
		return "admin"
	}
	return "user"
}

func effectiveRole(role string) string {
	if role == "" {
		return "user"
	}
	return role
}
