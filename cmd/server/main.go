package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/saksham/user-api/config"
	"github.com/saksham/user-api/internal/handler"
	"github.com/saksham/user-api/internal/logger"
	"github.com/saksham/user-api/internal/middleware"
	"github.com/saksham/user-api/internal/repository"
	"github.com/saksham/user-api/internal/routes"
	"github.com/saksham/user-api/internal/service"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	if err := logger.Initialize(cfg.Logger.Environment); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer logger.Sync()

	logger.Info("Starting User API server",
		zap.String("environment", cfg.Logger.Environment),
		zap.String("address", cfg.Server.Address()),
	)

	// Connect to database
	dbURL := cfg.Database.ConnectionString()
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	// Verify database connection
	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatal("Failed to ping database", zap.Error(err))
	}
	logger.Info("Connected to database successfully")

	// Initialize layers
	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo, logger.Named("service"))
	userHandler := handler.NewUserHandler(userService, logger.Named("handler"))

	// Create Fiber app with custom configuration
	app := fiber.New(fiber.Config{
		// Disable startup message for cleaner logs
		DisableStartupMessage: true,
		// Custom error handler
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(recover.New())                                  // Panic recovery
	app.Use(middleware.RequestID())                         // Request ID injection
	app.Use(middleware.RequestLogger(logger.Named("http"))) // Request logging

	// Setup routes
	routes.SetupRoutes(app, userHandler)

	// Start server in a goroutine
	go func() {
		if err := app.Listen(cfg.Server.Address()); err != nil {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	logger.Info("Server started successfully",
		zap.String("address", cfg.Server.Address()),
	)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	if err := app.Shutdown(); err != nil {
		logger.Error("Server shutdown failed", zap.Error(err))
	}

	logger.Info("Server stopped")
}

// customErrorHandler handles errors returned from handlers
func customErrorHandler(c *fiber.Ctx, err error) error {
	// Default status code
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"code":    code,
		"message": message,
	})
}
