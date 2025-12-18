package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/saksham/user-api/internal/models"
	"github.com/saksham/user-api/internal/service"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	service *service.UserService
	logger  *zap.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(service *service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service: service,
		logger:  logger,
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Code:    fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseUserID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrInvalidID)
	}

	user, err := h.service.GetUser(c.Context(), id)
	if err != nil {
		return handleServiceError(c, err)
	}

	return c.JSON(user)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseUserID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrInvalidID)
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Code:    fiber.StatusBadRequest,
			Message: "Invalid request body",
		})
	}

	user, err := h.service.UpdateUser(c.Context(), id, req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return c.JSON(user)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseUserID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrInvalidID)
	}

	if err := h.service.DeleteUser(c.Context(), id); err != nil {
		return handleServiceError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ListUsers handles GET /users
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	// Parse pagination parameters
	page := c.QueryInt("page", 1)
	perPage := c.QueryInt("per_page", 10)

	users, err := h.service.ListUsers(c.Context(), page, perPage)
	if err != nil {
		return handleServiceError(c, err)
	}

	return c.JSON(users)
}

// parseUserID extracts and validates the user ID from URL parameters
func parseUserID(c *fiber.Ctx) (int32, error) {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(id), nil
}

// handleServiceError converts service errors to appropriate HTTP responses
func handleServiceError(c *fiber.Ctx, err error) error {
	if apiErr, ok := err.(*models.APIError); ok {
		return c.Status(apiErr.Code).JSON(apiErr)
	}

	// Default to internal server error
	return c.Status(fiber.StatusInternalServerError).JSON(models.ErrInternalServer)
}
