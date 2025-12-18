package models

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// APIError represents a standardized API error response
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	return e.Message
}

// Predefined errors
var (
	ErrUserNotFound   = &APIError{Code: fiber.StatusNotFound, Message: "User not found"}
	ErrInvalidInput   = &APIError{Code: fiber.StatusBadRequest, Message: "Invalid input"}
	ErrInternalServer = &APIError{Code: fiber.StatusInternalServerError, Message: "Internal server error"}
	ErrInvalidID      = &APIError{Code: fiber.StatusBadRequest, Message: "Invalid user ID"}
	ErrInvalidDOB     = &APIError{Code: fiber.StatusBadRequest, Message: "Invalid date of birth format. Use YYYY-MM-DD"}
)

// NewValidationError creates a new validation error with a custom message
func NewValidationError(message string) *APIError {
	return &APIError{
		Code:    fiber.StatusBadRequest,
		Message: message,
	}
}

// NewNotFoundError creates a new not found error with a custom message
func NewNotFoundError(resource string) *APIError {
	return &APIError{
		Code:    fiber.StatusNotFound,
		Message: fmt.Sprintf("%s not found", resource),
	}
}

// NewInternalError creates a new internal server error with a custom message
func NewInternalError(message string) *APIError {
	return &APIError{
		Code:    fiber.StatusInternalServerError,
		Message: message,
	}
}

// ErrorResponse creates a JSON-serializable error response
type ErrorResponse struct {
	Error APIError `json:"error"`
}
