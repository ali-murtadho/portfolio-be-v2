package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// CertificationRepository provides data access for the certifications table
// (Req 10).
type CertificationRepository struct {
	*Base
}

// NewCertificationRepository constructs a CertificationRepository backed by the
// pool.
func NewCertificationRepository(pool *pgxpool.Pool) *CertificationRepository {
	return &CertificationRepository{Base: NewBase(pool)}
}

// List returns all certifications ordered by issue_date descending (Req 10.4).
func (r *CertificationRepository) List(ctx context.Context) ([]domain.Certification, error) {
	const query = `SELECT id, name, issuer, issue_date, credential_url
		FROM certifications ORDER BY issue_date DESC`
	return QueryAll[domain.Certification](ctx, r.Pool(), query)
}

// Create inserts a new certification and populates its generated ID (Req 10.1).
func (r *CertificationRepository) Create(ctx context.Context, c *domain.Certification) error {
	const query = `INSERT INTO certifications (id, name, issuer, issue_date, credential_url)
		VALUES (gen_random_uuid(), $1, $2, $3, $4)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query, c.Name, c.Issuer, c.IssueDate, c.CredentialURL)
	return translateError(row.Scan(&c.ID))
}

// Update modifies an existing certification. Returns ErrNotFound when no row
// matches the ID (Req 10.3).
func (r *CertificationRepository) Update(ctx context.Context, c *domain.Certification) error {
	const query = `UPDATE certifications
		SET name = $1, issuer = $2, issue_date = $3, credential_url = $4
		WHERE id = $5`
	tag, err := r.Pool().Exec(ctx, query, c.Name, c.Issuer, c.IssueDate, c.CredentialURL, c.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a certification by ID (Req 10.3).
func (r *CertificationRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM certifications WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
