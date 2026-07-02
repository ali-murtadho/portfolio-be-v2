package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// ExperienceRepository provides data access for the experiences table (Req 8).
type ExperienceRepository struct {
	*Base
}

// NewExperienceRepository constructs an ExperienceRepository backed by the pool.
func NewExperienceRepository(pool *pgxpool.Pool) *ExperienceRepository {
	return &ExperienceRepository{Base: NewBase(pool)}
}

// List returns all experiences ordered by start_date descending (Req 8.4).
func (r *ExperienceRepository) List(ctx context.Context) ([]domain.Experience, error) {
	const query = `SELECT id, role, organization, start_date, end_date
		FROM experiences ORDER BY start_date DESC`
	return QueryAll[domain.Experience](ctx, r.Pool(), query)
}

// Create inserts a new experience and populates its generated ID (Req 8.1).
func (r *ExperienceRepository) Create(ctx context.Context, e *domain.Experience) error {
	const query = `INSERT INTO experiences (id, role, organization, start_date, end_date)
		VALUES (gen_random_uuid(), $1, $2, $3, $4)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query, e.Role, e.Organization, e.StartDate, e.EndDate)
	return translateError(row.Scan(&e.ID))
}

// Update modifies an existing experience. Returns ErrNotFound when no row
// matches the ID (Req 8.5).
func (r *ExperienceRepository) Update(ctx context.Context, e *domain.Experience) error {
	const query = `UPDATE experiences
		SET role = $1, organization = $2, start_date = $3, end_date = $4
		WHERE id = $5`
	tag, err := r.Pool().Exec(ctx, query, e.Role, e.Organization, e.StartDate, e.EndDate, e.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes an experience by ID (Req 8.5).
func (r *ExperienceRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM experiences WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
