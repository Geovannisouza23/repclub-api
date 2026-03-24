package main

import (
	"context"
	"fmt"

	"repclub-api/config"
	"repclub-api/internal/database"
	"repclub-api/internal/handlers"
	"repclub-api/internal/repository"
	"repclub-api/internal/routes"
	"repclub-api/internal/services"
)

func main() {
	cfg := config.Load()
	logger := config.NewLogger()

	ctx := context.Background()
	dynamoClient, err := database.NewDynamoDBClient(ctx, cfg)
	if err != nil {
		logger.Fatalf("failed to connect to dynamodb: %v", err)
	}
	tables := database.DynamoTableNames(cfg)
	dynamoRepo := repository.NewDynamoRepository(dynamoClient, tables)
	emailService := services.NewEmailService(ctx, cfg, logger)
	authService := services.NewAuthService(
		dynamoRepo,
		emailService,
		cfg.JWTSecret,
		cfg.AdminEmail,
		cfg.AdminPassword,
		cfg.EnableMockSession,
	)
	authHandler := handlers.NewAuthHandler(authService, emailService)
	dynamoService := services.NewDynamoService(dynamoRepo)
	stripeService := services.NewStripeService(dynamoRepo, cfg, emailService)
	dynamoHandler := handlers.NewDynamoAPIHandler(dynamoService, stripeService, emailService)

	r := routes.SetupDynamoRouter(routes.DynamoDependencies{
		AuthHandler: authHandler,
		Handler:     dynamoHandler,
		Logger:      logger,
		FrontendURL: cfg.FrontendURL,
		JWTSecret:   cfg.JWTSecret,
	})

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	logger.Printf("server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		logger.Fatalf("server failed: %v", err)
	}
}
