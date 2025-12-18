package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saksham/user-api/db/sqlc"
)

// UserRepository handles database operations for users
type UserRepository struct {
	queries *sqlc.Queries
	pool    *pgxpool.Pool
}

// NewUserRepository creates a new user repository
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		queries: sqlc.New(pool),
		pool:    pool,
	}
}

// Create inserts a new user into the database
func (r *UserRepository) Create(ctx context.Context, params sqlc.CreateUserParams) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, params)
}

// GetByID retrieves a user by their ID
func (r *UserRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	return r.queries.GetUser(ctx, id)
}

// List retrieves all users with pagination
func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

// Count returns the total number of users
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}

// Update modifies an existing user
func (r *UserRepository) Update(ctx context.Context, params sqlc.UpdateUserParams) (sqlc.User, error) {
	return r.queries.UpdateUser(ctx, params)
}

// Delete removes a user from the database
func (r *UserRepository) Delete(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

// Exists checks if a user with the given ID exists
func (r *UserRepository) Exists(ctx context.Context, id int32) (bool, error) {
	return r.queries.UserExists(ctx, id)
}

// IsNotFoundError checks if the error is a "not found" error
func IsNotFoundError(err error) bool {
	return err == pgx.ErrNoRows
}
