package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// UserRepository provides data access for the users table. It embeds the shared
// Base for connection-pool access and transaction support.
type UserRepository struct {
	*Base
}

// NewUserRepository constructs a UserRepository backed by the given pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{Base: NewBase(pool)}
}

// FindByEmail looks up an admin user by their unique email address. It returns
// repository.ErrNotFound when no matching row exists.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`
	user, err := QueryOne[domain.User](ctx, r.Pool(), query, email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ExistsByID reports whether a user with the given ID exists. It is used to
// validate the author of a blog post resolved from the authenticated admin's
// JWT claims.
func (r *UserRepository) ExistsByID(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, id).Scan(&exists)
	return exists, err
}
