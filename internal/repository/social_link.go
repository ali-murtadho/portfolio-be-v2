package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// SocialLinkRepository provides data access for the social_links table.
type SocialLinkRepository struct {
	*Base
}

// NewSocialLinkRepository constructs a SocialLinkRepository backed by the given pool.
func NewSocialLinkRepository(pool *pgxpool.Pool) *SocialLinkRepository {
	return &SocialLinkRepository{Base: NewBase(pool)}
}

// ListByProfile returns all social links for the given profile, ordered by
// display_order ascending (Req 4.4).
func (r *SocialLinkRepository) ListByProfile(ctx context.Context, profileID string) ([]domain.SocialLink, error) {
	const query = `SELECT id, profile_id, label, url, display_order
		FROM social_links WHERE profile_id = $1 ORDER BY display_order ASC, label ASC`
	return QueryAll[domain.SocialLink](ctx, r.Pool(), query, profileID)
}

// Create inserts a new social link and returns it with the generated ID.
func (r *SocialLinkRepository) Create(ctx context.Context, link *domain.SocialLink) error {
	const query = `INSERT INTO social_links (id, profile_id, label, url, display_order)
		VALUES (gen_random_uuid(), $1, $2, $3, $4)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query,
		link.ProfileID, link.Label, link.URL, link.DisplayOrder,
	)
	return row.Scan(&link.ID)
}

// Update modifies an existing social link's fields.
func (r *SocialLinkRepository) Update(ctx context.Context, link *domain.SocialLink) error {
	const query = `UPDATE social_links
		SET label = $1, url = $2, display_order = $3
		WHERE id = $4`
	tag, err := r.Pool().Exec(ctx, query, link.Label, link.URL, link.DisplayOrder, link.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a social link by ID.
func (r *SocialLinkRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM social_links WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetByID returns a single social link by its ID.
func (r *SocialLinkRepository) GetByID(ctx context.Context, id string) (*domain.SocialLink, error) {
	const query = `SELECT id, profile_id, label, url, display_order FROM social_links WHERE id = $1`
	link, err := QueryOne[domain.SocialLink](ctx, r.Pool(), query, id)
	if err != nil {
		return nil, err
	}
	return &link, nil
}
