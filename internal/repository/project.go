package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// ProjectRepository provides data access for the projects table and its
// associated project_technologies and project_images join tables (Req 5).
type ProjectRepository struct {
	*Base
}

// NewProjectRepository constructs a ProjectRepository backed by the given pool.
func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{Base: NewBase(pool)}
}

// Create inserts a new project within the given transaction and populates its
// generated ID and created_at. Running inside a transaction keeps the project
// row and its associations atomic (Req 5.1). Returns ErrConflict if the slug
// already exists (UNIQUE constraint).
func (r *ProjectRepository) Create(ctx context.Context, tx pgx.Tx, p *domain.Project) error {
	const query = `INSERT INTO projects (id, title, slug, description, demo_url, repo_url)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)
		RETURNING id, created_at`
	row := tx.QueryRow(ctx, query, p.Title, p.Slug, p.Description, p.DemoURL, p.RepoURL)
	return translateError(row.Scan(&p.ID, &p.CreatedAt))
}

// Update modifies an existing project's fields within the given transaction.
// Returns ErrNotFound when no row matches the ID (Req 5.6). Returns ErrConflict
// if the new slug collides with another project.
func (r *ProjectRepository) Update(ctx context.Context, tx pgx.Tx, p *domain.Project) error {
	const query = `UPDATE projects
		SET title = $1, slug = $2, description = $3, demo_url = $4, repo_url = $5
		WHERE id = $6`
	tag, err := tx.Exec(ctx, query, p.Title, p.Slug, p.Description, p.DemoURL, p.RepoURL, p.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a project by ID. The ON DELETE CASCADE on project_images and
// project_technologies removes associated rows automatically (Req 5.6).
func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM projects WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetByID returns a single project by its ID, or ErrNotFound if none exists.
func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	const query = `SELECT id, title, slug, description, demo_url, repo_url, created_at
		FROM projects WHERE id = $1`
	p, err := QueryOne[domain.Project](ctx, r.Pool(), query, id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetBySlug returns a single project by its slug, or ErrNotFound if none exists
// (Req 5.8).
func (r *ProjectRepository) GetBySlug(ctx context.Context, slug string) (*domain.Project, error) {
	const query = `SELECT id, title, slug, description, demo_url, repo_url, created_at
		FROM projects WHERE slug = $1`
	p, err := QueryOne[domain.Project](ctx, r.Pool(), query, slug)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// List returns all projects ordered by creation time descending (Req 5.7).
func (r *ProjectRepository) List(ctx context.Context) ([]domain.Project, error) {
	const query = `SELECT id, title, slug, description, demo_url, repo_url, created_at
		FROM projects ORDER BY created_at DESC`
	return QueryAll[domain.Project](ctx, r.Pool(), query)
}

// ListByTechnology returns all projects associated with the given technology
// via the project_technologies join table (Req 5.9).
func (r *ProjectRepository) ListByTechnology(ctx context.Context, technologyID string) ([]domain.Project, error) {
	const query = `SELECT p.id, p.title, p.slug, p.description, p.demo_url, p.repo_url, p.created_at
		FROM projects p
		INNER JOIN project_technologies pt ON pt.project_id = p.id
		WHERE pt.technology_id = $1
		ORDER BY p.created_at DESC`
	return QueryAll[domain.Project](ctx, r.Pool(), query, technologyID)
}

// SlugExists reports whether a project with the given slug already exists. It
// is supplied to the Slug Service as an ExistsFn for collision detection
// (Req 5.2, 5.3).
func (r *ProjectRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM projects WHERE slug = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, slug).Scan(&exists)
	return exists, err
}

// DeleteTechnologies removes all project_technologies rows for the given
// project within the transaction. Used to re-sync technology associations on
// update before re-inserting the provided set (Req 5.4, 5.6).
func (r *ProjectRepository) DeleteTechnologies(ctx context.Context, tx pgx.Tx, projectID string) error {
	const query = `DELETE FROM project_technologies WHERE project_id = $1`
	_, err := tx.Exec(ctx, query, projectID)
	return translateError(err)
}

// AddImage inserts a project_images row within the given transaction (Req 5.5).
func (r *ProjectRepository) AddImage(ctx context.Context, tx pgx.Tx, image *domain.ProjectImage) error {
	const query = `INSERT INTO project_images (id, project_id, asset_id, display_order)
		VALUES (gen_random_uuid(), $1, $2, $3)
		RETURNING id`
	row := tx.QueryRow(ctx, query, image.ProjectID, image.AssetID, image.DisplayOrder)
	return translateError(row.Scan(&image.ID))
}

// DeleteImages removes all project_images rows for the given project within the
// transaction. Used to re-sync image associations on update (Req 5.6).
func (r *ProjectRepository) DeleteImages(ctx context.Context, tx pgx.Tx, projectID string) error {
	const query = `DELETE FROM project_images WHERE project_id = $1`
	_, err := tx.Exec(ctx, query, projectID)
	return translateError(err)
}

// ListImagesByProjectID returns all images for a project ordered by
// display_order ascending (Req 5.7).
func (r *ProjectRepository) ListImagesByProjectID(ctx context.Context, projectID string) ([]domain.ProjectImage, error) {
	const query = `SELECT id, project_id, asset_id, display_order
		FROM project_images WHERE project_id = $1
		ORDER BY display_order ASC`
	return QueryAll[domain.ProjectImage](ctx, r.Pool(), query, projectID)
}
