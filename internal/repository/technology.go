package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// TechnologyRepository provides data access for the technologies table.
type TechnologyRepository struct {
	*Base
}

// NewTechnologyRepository constructs a TechnologyRepository backed by the given pool.
func NewTechnologyRepository(pool *pgxpool.Pool) *TechnologyRepository {
	return &TechnologyRepository{Base: NewBase(pool)}
}

// List returns all technologies (Req 6.4).
func (r *TechnologyRepository) List(ctx context.Context) ([]domain.Technology, error) {
	const query = `SELECT id, name FROM technologies ORDER BY name ASC`
	return QueryAll[domain.Technology](ctx, r.Pool(), query)
}

// GetByID returns a single technology by its ID.
func (r *TechnologyRepository) GetByID(ctx context.Context, id string) (*domain.Technology, error) {
	const query = `SELECT id, name FROM technologies WHERE id = $1`
	tech, err := QueryOne[domain.Technology](ctx, r.Pool(), query, id)
	if err != nil {
		return nil, err
	}
	return &tech, nil
}

// Create inserts a new technology and populates its generated ID.
// Returns ErrConflict if the name already exists (UNIQUE constraint).
func (r *TechnologyRepository) Create(ctx context.Context, tech *domain.Technology) error {
	const query = `INSERT INTO technologies (id, name) VALUES (gen_random_uuid(), $1) RETURNING id`
	row := r.Pool().QueryRow(ctx, query, tech.Name)
	err := row.Scan(&tech.ID)
	return translateError(err)
}

// Delete removes a technology by ID. Because project_technologies has
// ON DELETE CASCADE, associated rows are removed automatically (Req 6.3).
func (r *TechnologyRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM technologies WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ExistsByName reports whether a technology with the given name already exists.
func (r *TechnologyRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM technologies WHERE name = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, name).Scan(&exists)
	return exists, err
}

// ExistsByID reports whether a technology with the given ID exists.
func (r *TechnologyRepository) ExistsByID(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM technologies WHERE id = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, id).Scan(&exists)
	return exists, err
}

// ListByProjectID returns all technologies associated with a project via the
// project_technologies join table.
func (r *TechnologyRepository) ListByProjectID(ctx context.Context, projectID string) ([]domain.Technology, error) {
	const query = `SELECT t.id, t.name FROM technologies t
		INNER JOIN project_technologies pt ON pt.technology_id = t.id
		WHERE pt.project_id = $1
		ORDER BY t.name ASC`
	return QueryAll[domain.Technology](ctx, r.Pool(), query, projectID)
}

// AssociateWithProject links a technology to a project in the join table.
func (r *TechnologyRepository) AssociateWithProject(ctx context.Context, tx pgx.Tx, projectID, technologyID string) error {
	const query = `INSERT INTO project_technologies (project_id, technology_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := tx.Exec(ctx, query, projectID, technologyID)
	return translateError(err)
}

// DissociateFromProject removes a technology link from a project.
func (r *TechnologyRepository) DissociateFromProject(ctx context.Context, tx pgx.Tx, projectID, technologyID string) error {
	const query = `DELETE FROM project_technologies WHERE project_id = $1 AND technology_id = $2`
	_, err := tx.Exec(ctx, query, projectID, technologyID)
	return translateError(err)
}
