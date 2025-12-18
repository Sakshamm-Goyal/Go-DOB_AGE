package service

import (
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"

	"github.com/saksham/user-api/db/sqlc"
	"github.com/saksham/user-api/internal/models"
	"github.com/saksham/user-api/internal/repository"
)

// UserService handles business logic for user operations
type UserService struct {
	repo      *repository.UserRepository
	validator *validator.Validate
	logger    *zap.Logger
}

// NewUserService creates a new user service
func NewUserService(repo *repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repo:      repo,
		validator: validator.New(validator.WithRequiredStructEnabled()),
		logger:    logger,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	// Validate input
	if err := s.validator.Struct(req); err != nil {
		s.logger.Warn("Validation failed for create user", zap.Error(err))
		return nil, models.NewValidationError(formatValidationError(err))
	}

	// Parse DOB
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		s.logger.Warn("Invalid DOB format", zap.String("dob", req.DOB), zap.Error(err))
		return nil, models.ErrInvalidDOB
	}

	// Create user in database
	user, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob: pgtype.Date{
			Time:  dob,
			Valid: true,
		},
	})
	if err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, models.ErrInternalServer
	}

	s.logger.Info("User created successfully", zap.Int32("user_id", user.ID), zap.String("name", user.Name))

	// Return response without age (as per task spec for POST)
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
	}, nil
}

// GetUser retrieves a user by ID with calculated age
func (s *UserService) GetUser(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFoundError(err) {
			s.logger.Warn("User not found", zap.Int32("user_id", id))
			return nil, models.ErrUserNotFound
		}
		s.logger.Error("Failed to get user", zap.Int32("user_id", id), zap.Error(err))
		return nil, models.ErrInternalServer
	}

	s.logger.Debug("User retrieved", zap.Int32("user_id", user.ID))

	// Return response with age (as per task spec for GET)
	return s.toUserResponseWithAge(user), nil
}

// ListUsers retrieves all users with pagination
func (s *UserService) ListUsers(ctx context.Context, page, perPage int) (*models.PaginatedUsersResponse, error) {
	// Validate pagination params
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}

	// Calculate offset
	offset := (page - 1) * perPage

	// Get total count
	total, err := s.repo.Count(ctx)
	if err != nil {
		s.logger.Error("Failed to count users", zap.Error(err))
		return nil, models.ErrInternalServer
	}

	// Get users
	users, err := s.repo.List(ctx, int32(perPage), int32(offset))
	if err != nil {
		s.logger.Error("Failed to list users", zap.Error(err))
		return nil, models.ErrInternalServer
	}

	// Convert to response with age
	userResponses := make([]models.UserResponse, len(users))
	for i, user := range users {
		resp := s.toUserResponseWithAge(user)
		userResponses[i] = *resp
	}

	// Calculate total pages
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	s.logger.Debug("Users listed", zap.Int("count", len(users)), zap.Int("page", page))

	return &models.PaginatedUsersResponse{
		Users:      userResponses,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	// Validate input
	if err := s.validator.Struct(req); err != nil {
		s.logger.Warn("Validation failed for update user", zap.Error(err))
		return nil, models.NewValidationError(formatValidationError(err))
	}

	// Check if user exists
	exists, err := s.repo.Exists(ctx, id)
	if err != nil {
		s.logger.Error("Failed to check user existence", zap.Int32("user_id", id), zap.Error(err))
		return nil, models.ErrInternalServer
	}
	if !exists {
		s.logger.Warn("User not found for update", zap.Int32("user_id", id))
		return nil, models.ErrUserNotFound
	}

	// Parse DOB
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		s.logger.Warn("Invalid DOB format", zap.String("dob", req.DOB), zap.Error(err))
		return nil, models.ErrInvalidDOB
	}

	// Update user in database
	user, err := s.repo.Update(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob: pgtype.Date{
			Time:  dob,
			Valid: true,
		},
	})
	if err != nil {
		if repository.IsNotFoundError(err) {
			return nil, models.ErrUserNotFound
		}
		s.logger.Error("Failed to update user", zap.Int32("user_id", id), zap.Error(err))
		return nil, models.ErrInternalServer
	}

	s.logger.Info("User updated successfully", zap.Int32("user_id", user.ID), zap.String("name", user.Name))

	// Return response without age (as per task spec for PUT)
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
	}, nil
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	// Check if user exists
	exists, err := s.repo.Exists(ctx, id)
	if err != nil {
		s.logger.Error("Failed to check user existence", zap.Int32("user_id", id), zap.Error(err))
		return models.ErrInternalServer
	}
	if !exists {
		s.logger.Warn("User not found for deletion", zap.Int32("user_id", id))
		return models.ErrUserNotFound
	}

	// Delete user
	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete user", zap.Int32("user_id", id), zap.Error(err))
		return models.ErrInternalServer
	}

	s.logger.Info("User deleted successfully", zap.Int32("user_id", id))

	return nil
}

// toUserResponseWithAge converts a database user to a response with calculated age
func (s *UserService) toUserResponseWithAge(user sqlc.User) *models.UserResponse {
	age := models.CalculateAge(user.Dob.Time)
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
		Age:  &age,
	}
}

// formatValidationError formats validation errors into a user-friendly message
func formatValidationError(err error) string {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			switch e.Tag() {
			case "required":
				return e.Field() + " is required"
			case "min":
				return e.Field() + " must be at least " + e.Param() + " characters"
			case "max":
				return e.Field() + " must be at most " + e.Param() + " characters"
			case "datetime":
				return e.Field() + " must be a valid date in format YYYY-MM-DD"
			}
		}
	}
	return "Validation failed"
}
