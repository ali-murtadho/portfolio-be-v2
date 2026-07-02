package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// ProfileRepository provides data access for the profile table. The profile is
// a single-row table (Req 3.1).
type ProfileRepository struct {
	*Base
}

// NewProfileRepository constructs a ProfileRepository backed by the given pool.
func NewProfileRepository(pool *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{Base: NewBase(pool)}
}

// Get returns the single profile row or ErrNotFound if no profile exists yet.
func (r *ProfileRepository) Get(ctx context.Context) (*domain.Profile, error) {
	const query = `SELECT id, full_name, headline, bio, photo_asset_id, cv_asset_id, updated_at FROM profile LIMIT 1`
	p, err := QueryOne[domain.Profile](ctx, r.Pool(), query)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Upsert inserts or updates the single profile row. If a row already exists it
// is replaced via ON CONFLICT on the primary key. This enforces the single-row
// invariant (Req 3.1).
func (r *ProfileRepository) Upsert(ctx context.Context, p *domain.Profile) error {
	const query = `
		INSERT INTO profile (id, full_name, headline, bio, photo_asset_id, cv_asset_id, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (id) DO UPDATE SET
			full_name      = EXCLUDED.full_name,
			headline       = EXCLUDED.headline,
			bio            = EXCLUDED.bio,
			photo_asset_id = EXCLUDED.photo_asset_id,
			cv_asset_id    = EXCLUDED.cv_asset_id,
			updated_at     = now()
		RETURNING updated_at`

	row := r.Pool().QueryRow(ctx, query,
		p.ID, p.FullName, p.Headline, p.Bio, p.PhotoAssetID, p.CVAssetID,
	)
	return row.Scan(&p.UpdatedAt)
}
