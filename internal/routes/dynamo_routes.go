package routes

import (
	"log"
	"strings"
	"time"

	"repclub-api/internal/handlers"
	"repclub-api/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type DynamoDependencies struct {
	AuthHandler *handlers.AuthHandler
	Handler     *handlers.DynamoAPIHandler
	Logger      *log.Logger
	FrontendURL string
	JWTSecret   string
}

func SetupDynamoRouter(deps DynamoDependencies) *gin.Engine {
	if deps.Logger == nil {
		deps.Logger = log.Default()
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins(deps.FrontendURL),
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(middleware.RequestLogger(deps.Logger))

	registerHealthRoute(r)
	registerHTTPRoutes(r, deps)

	return r
}

func registerHealthRoute(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "database": "dynamodb"})
	})
}

func registerHTTPRoutes(r *gin.Engine, deps DynamoDependencies) {
	registerAuthRoutes(r, deps)
	r.POST("/contact", deps.Handler.ContactForm)
	r.POST("/webhooks/stripe", deps.Handler.StripeWebhook)
	registerAuthedRoutes(r, deps)
	registerAdminRoutes(r, deps)
}

func registerAuthRoutes(r *gin.Engine, deps DynamoDependencies) {
	auth := r.Group("/auth")
	auth.POST("/register", deps.AuthHandler.Register)
	auth.POST("/login", deps.AuthHandler.Login)
	auth.POST("/forgot-password", deps.AuthHandler.ForgotPassword)
	auth.POST("/mock-session", deps.AuthHandler.MockSession)
}

func registerAuthedRoutes(r *gin.Engine, deps DynamoDependencies) {
	authed := r.Group("/")
	authed.Use(middleware.RequireAuth(deps.JWTSecret))
	authed.PATCH("/users/:id", deps.Handler.UpdateUser)
	authed.GET("/memberships/user/:userId", deps.Handler.GetUserMembership)
	authed.PATCH("/memberships/:membershipId/cancel", deps.Handler.CancelMembership)
	authed.GET("/slots", deps.Handler.ListAvailableSlots)
	authed.POST("/bookings", deps.Handler.CreateBooking)
	authed.GET("/bookings/user/:userId", deps.Handler.GetUserBookings)
	authed.PATCH("/bookings/:bookingId/cancel", deps.Handler.CancelBooking)
	authed.POST("/payments/checkout-session", deps.Handler.CreateCheckoutSession)
	authed.GET("/payments/user/:userId", deps.Handler.GetUserPayments)
}

func registerAdminRoutes(r *gin.Engine, deps DynamoDependencies) {
	admin := r.Group("/admin")
	admin.Use(middleware.RequireAuth(deps.JWTSecret), middleware.RequireRole("admin"))
	admin.GET("/users", deps.Handler.AdminListUsers)
	admin.GET("/users/:id", deps.Handler.AdminGetUserByID)
	admin.DELETE("/users/:id", deps.Handler.AdminDeleteUser)
	admin.POST("/users/disable", deps.Handler.AdminDisableUser)
	admin.POST("/users/reset-password", deps.Handler.AdminResetPassword)

	admin.GET("/bookings", deps.Handler.AdminListBookings)
	admin.POST("/bookings/cancel", deps.Handler.AdminCancelBooking)
	admin.POST("/slots/create", deps.Handler.AdminCreateSlot)
	admin.DELETE("/slots/:slotId", deps.Handler.AdminDeleteSlot)

	admin.GET("/memberships", deps.Handler.AdminListMemberships)
	admin.POST("/memberships/create", deps.Handler.AdminCreateMembership)
	admin.GET("/memberships/plans", deps.Handler.AdminListPlans)
	admin.POST("/memberships/plans/create", deps.Handler.AdminCreatePlan)
	admin.DELETE("/memberships/plans/:planId", deps.Handler.DeleteMembershipPlan)

	admin.GET("/payments", deps.Handler.AdminListPayments)
	admin.GET("/analytics", deps.Handler.AdminAnalytics)
}

func allowedOrigins(frontendURL string) []string {
	origins := []string{
		"http://localhost:3000",
		"http://127.0.0.1:3000",
		"http://localhost:5173",
		"http://127.0.0.1:5173",
	}
	seen := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		seen[origin] = struct{}{}
	}

	if strings.TrimSpace(frontendURL) != "" {
		parts := strings.Split(frontendURL, ",")
		for _, p := range parts {
			origin := strings.TrimSpace(p)
			if origin != "" {
				if _, exists := seen[origin]; exists {
					continue
				}
				seen[origin] = struct{}{}
				origins = append(origins, origin)
			}
		}
	}

	return origins
}
