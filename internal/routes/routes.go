package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/saksham/user-api/internal/handler"
)

// SetupRoutes configures all application routes
func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// Health check endpoint
	app.Get("/health", healthCheck)

	// API v1 group
	api := app.Group("/api/v1")

	// User routes
	users := api.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}

// healthCheck returns the health status of the API
func healthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
	})
}
