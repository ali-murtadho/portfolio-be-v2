package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// EducationRepository provides data access for the education table (Req 9).
type EducationRepository struct {
	*Base
}

// NewEducationRepository constructs an EducationRepository backed by the pool.
func NewEducationRepository(pool *pgxpool.Pool) *EducationRepository {
	return &EducationRepository{Base: NewBase(pool)}
}

// List returns all education entries ordered by start_date descending (Req 9.4).
func (r *EducationRepository) List(ctx context.Context) ([]domain.Education, error) {
	const query = `SELECT id, institution, qualification, start_date, end_date
		FROM education ORDER BY start_date DESC`
	return QueryAll[domain.Education](ctx, r.Pool(), query)
}

// Create inserts a new education entry and populates its generated ID (Req 9.1).
func (r *EducationRepository) Create(ctx context.Context, e *domain.Education) error {
	const query = `INSERT INTO education (id, institution, qualification, start_date, end_date)
		VALUES (gen_random_uuid(), $1, $2, $3, $4)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query, e.Institution, e.Qualification, e.StartDate, e.EndDate)
	return translateError(row.Scan(&e.ID))
}

// Update modifies an existing education entry. Returns ErrNotFound when no row
// matches the ID (Req 9.3).
func (r *EducationRepository) Update(ctx context.Context, e *domain.Education) error {
	const query = `UPDATE education
		SET institution = $1, qualification = $2, start_date = $3, end_date = $4
		WHERE id = $5`
	tag, err := r.Pool().Exec(ctx, query, e.Institution, e.Qualification, e.StartDate, e.EndDate, e.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes an education entry by ID (Req 9.3).
func (r *EducationRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM education WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
