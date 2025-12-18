package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	// RequestIDHeader is the header key for request ID
	RequestIDHeader = "X-Request-ID"
	// RequestIDKey is the context key for request ID
	RequestIDKey = "requestID"
)

// RequestID is a middleware that injects a unique request ID into each request
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if request ID already exists in headers
		requestID := c.Get(RequestIDHeader)
		if requestID == "" {
			// Generate a new UUID if not present
			requestID = uuid.New().String()
		}

		// Set the request ID in response headers
		c.Set(RequestIDHeader, requestID)

		// Store request ID in context for use in handlers and logging
		c.Locals(RequestIDKey, requestID)

		return c.Next()
	}
}

// GetRequestID retrieves the request ID from the Fiber context
func GetRequestID(c *fiber.Ctx) string {
	if id, ok := c.Locals(RequestIDKey).(string); ok {
		return id
	}
	return ""
}
