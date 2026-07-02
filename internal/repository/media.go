package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// MediaRepository provides data access for the media_assets table, backing the
// upload and retrieval flows (Req 14).
type MediaRepository struct {
	*Base
}

// NewMediaRepository constructs a MediaRepository backed by the pool.
func NewMediaRepository(pool *pgxpool.Pool) *MediaRepository {
	return &MediaRepository{Base: NewBase(pool)}
}

// Create inserts a new media asset and populates its generated ID and
// created_at timestamp (Req 14.1).
func (r *MediaRepository) Create(ctx context.Context, m *domain.MediaAsset) error {
	const query = `INSERT INTO media_assets (id, reference, content_type, size_bytes, storage_path)
		VALUES (gen_random_uuid(), $1, $2, $3, $4)
		RETURNING id, created_at`
	row := r.Pool().QueryRow(ctx, query, m.Reference, m.ContentType, m.SizeBytes, m.StoragePath)
	return translateError(row.Scan(&m.ID, &m.CreatedAt))
}

// GetByReference returns the media asset addressed by its opaque reference.
// Returns ErrNotFound when no row matches the reference (Req 14.6).
func (r *MediaRepository) GetByReference(ctx context.Context, ref string) (*domain.MediaAsset, error) {
	const query = `SELECT id, reference, content_type, size_bytes, storage_path, created_at
		FROM media_assets WHERE reference = $1`
	asset, err := QueryOne[domain.MediaAsset](ctx, r.Pool(), query, ref)
	if err != nil {
		return nil, err
	}
	return &asset, nil
}
