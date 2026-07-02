package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// BlogRepository provides data access for the blog_categories, blog_posts,
// tags, and post_tags tables backing the optional blog feature (Req 11).
type BlogRepository struct {
	*Base
}

// NewBlogRepository constructs a BlogRepository backed by the given pool.
func NewBlogRepository(pool *pgxpool.Pool) *BlogRepository {
	return &BlogRepository{Base: NewBase(pool)}
}

// ---------------------------------------------------------------------------
// Blog categories
// ---------------------------------------------------------------------------

// ListCategories returns all blog categories ordered by name ascending
// (Req 11.1).
func (r *BlogRepository) ListCategories(ctx context.Context) ([]domain.BlogCategory, error) {
	const query = `SELECT id, name, slug FROM blog_categories ORDER BY name ASC`
	return QueryAll[domain.BlogCategory](ctx, r.Pool(), query)
}

// CreateCategory inserts a new blog category and populates its generated ID.
// Returns ErrConflict if the slug already exists (UNIQUE constraint) (Req 11.1).
func (r *BlogRepository) CreateCategory(ctx context.Context, c *domain.BlogCategory) error {
	const query = `INSERT INTO blog_categories (id, name, slug)
		VALUES (gen_random_uuid(), $1, $2)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query, c.Name, c.Slug)
	return translateError(row.Scan(&c.ID))
}

// UpdateCategory modifies an existing blog category. Returns ErrNotFound when
// no row matches the ID, or ErrConflict if the new slug collides (Req 11.1).
func (r *BlogRepository) UpdateCategory(ctx context.Context, c *domain.BlogCategory) error {
	const query = `UPDATE blog_categories SET name = $1, slug = $2 WHERE id = $3`
	tag, err := r.Pool().Exec(ctx, query, c.Name, c.Slug, c.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCategory removes a blog category by ID. The category_id FK on
// blog_posts is nullable, so posts referencing it are not cascade-deleted
// (Req 11.1).
func (r *BlogRepository) DeleteCategory(ctx context.Context, id string) error {
	const query = `DELETE FROM blog_categories WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CategoryExistsByID reports whether a blog category with the given ID exists.
func (r *BlogRepository) CategoryExistsByID(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM blog_categories WHERE id = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, id).Scan(&exists)
	return exists, err
}

// CategorySlugExists reports whether a blog category with the given slug exists.
// It is supplied to the Slug Service as an ExistsFn for collision detection
// (Req 11.2).
func (r *BlogRepository) CategorySlugExists(ctx context.Context, slug string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM blog_categories WHERE slug = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, slug).Scan(&exists)
	return exists, err
}

// ---------------------------------------------------------------------------
// Tags
// ---------------------------------------------------------------------------

// ListTags returns all tags ordered by name ascending (Req 11.1).
func (r *BlogRepository) ListTags(ctx context.Context) ([]domain.Tag, error) {
	const query = `SELECT id, name FROM tags ORDER BY name ASC`
	return QueryAll[domain.Tag](ctx, r.Pool(), query)
}

// CreateTag inserts a new tag and populates its generated ID. Returns
// ErrConflict if the name already exists (UNIQUE constraint) (Req 11.1).
func (r *BlogRepository) CreateTag(ctx context.Context, t *domain.Tag) error {
	const query = `INSERT INTO tags (id, name) VALUES (gen_random_uuid(), $1) RETURNING id`
	row := r.Pool().QueryRow(ctx, query, t.Name)
	return translateError(row.Scan(&t.ID))
}

// DeleteTag removes a tag by ID. Because post_tags has ON DELETE CASCADE,
// associations are removed automatically (Req 11.1).
func (r *BlogRepository) DeleteTag(ctx context.Context, id string) error {
	const query = `DELETE FROM tags WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// TagExistsByID reports whether a tag with the given ID exists.
func (r *BlogRepository) TagExistsByID(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM tags WHERE id = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, id).Scan(&exists)
	return exists, err
}

// ListTagsByPostID returns all tags associated with a post via the post_tags
// join table (Req 11.6).
func (r *BlogRepository) ListTagsByPostID(ctx context.Context, postID string) ([]domain.Tag, error) {
	const query = `SELECT t.id, t.name FROM tags t
		INNER JOIN post_tags pt ON pt.tag_id = t.id
		WHERE pt.post_id = $1
		ORDER BY t.name ASC`
	return QueryAll[domain.Tag](ctx, r.Pool(), query, postID)
}

// AssociateTagWithPost links a tag to a post in the post_tags join table
// (Req 11.6).
func (r *BlogRepository) AssociateTagWithPost(ctx context.Context, tx pgx.Tx, postID, tagID string) error {
	const query = `INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := tx.Exec(ctx, query, postID, tagID)
	return translateError(err)
}

// DeletePostTags removes all post_tags rows for the given post within the
// transaction. Used to re-sync tag associations on update before re-inserting
// the provided set (Req 11.6).
func (r *BlogRepository) DeletePostTags(ctx context.Context, tx pgx.Tx, postID string) error {
	const query = `DELETE FROM post_tags WHERE post_id = $1`
	_, err := tx.Exec(ctx, query, postID)
	return translateError(err)
}

// ---------------------------------------------------------------------------
// Blog posts
// ---------------------------------------------------------------------------

const blogPostColumns = `id, author_id, category_id, title, slug, body, status, published_at`

// Create inserts a new blog post within the given transaction and populates its
// generated ID. Running inside a transaction keeps the post row and its tag
// associations atomic (Req 11.2). Returns ErrConflict if the slug already
// exists (UNIQUE constraint).
func (r *BlogRepository) Create(ctx context.Context, tx pgx.Tx, p *domain.BlogPost) error {
	const query = `INSERT INTO blog_posts (id, author_id, category_id, title, slug, body, status, published_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7)
		RETURNING id`
	row := tx.QueryRow(ctx, query, p.AuthorID, p.CategoryID, p.Title, p.Slug, p.Body, p.Status, p.PublishedAt)
	return translateError(row.Scan(&p.ID))
}

// Update modifies an existing blog post's fields within the given transaction.
// Returns ErrNotFound when no row matches the ID, or ErrConflict if the new
// slug collides (Req 11.1).
func (r *BlogRepository) Update(ctx context.Context, tx pgx.Tx, p *domain.BlogPost) error {
	const query = `UPDATE blog_posts
		SET category_id = $1, title = $2, slug = $3, body = $4, status = $5, published_at = $6
		WHERE id = $7`
	tag, err := tx.Exec(ctx, query, p.CategoryID, p.Title, p.Slug, p.Body, p.Status, p.PublishedAt, p.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a blog post by ID. The ON DELETE CASCADE on post_tags removes
// associated rows automatically (Req 11.1).
func (r *BlogRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM blog_posts WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetByID returns a single blog post by its ID, or ErrNotFound if none exists.
func (r *BlogRepository) GetByID(ctx context.Context, id string) (*domain.BlogPost, error) {
	const query = `SELECT ` + blogPostColumns + ` FROM blog_posts WHERE id = $1`
	p, err := QueryOne[domain.BlogPost](ctx, r.Pool(), query, id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetBySlug returns a single blog post by its slug, or ErrNotFound if none
// exists. The service applies the draft/published filter (Req 11.5).
func (r *BlogRepository) GetBySlug(ctx context.Context, slug string) (*domain.BlogPost, error) {
	const query = `SELECT ` + blogPostColumns + ` FROM blog_posts WHERE slug = $1`
	p, err := QueryOne[domain.BlogPost](ctx, r.Pool(), query, slug)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// List returns all blog posts (draft and published) ordered by published_at
// descending with newest first; nulls last. Used by the admin listing.
func (r *BlogRepository) List(ctx context.Context) ([]domain.BlogPost, error) {
	const query = `SELECT ` + blogPostColumns + ` FROM blog_posts
		ORDER BY published_at DESC NULLS LAST, title ASC`
	return QueryAll[domain.BlogPost](ctx, r.Pool(), query)
}

// ListPublished returns only blog posts whose status is published, ordered by
// published_at descending (Req 11.4).
func (r *BlogRepository) ListPublished(ctx context.Context) ([]domain.BlogPost, error) {
	const query = `SELECT ` + blogPostColumns + ` FROM blog_posts
		WHERE status = 'published'
		ORDER BY published_at DESC NULLS LAST, title ASC`
	return QueryAll[domain.BlogPost](ctx, r.Pool(), query)
}

// ListPublishedByCategory returns only published posts belonging to the given
// category, ordered by published_at descending (Req 11.7).
func (r *BlogRepository) ListPublishedByCategory(ctx context.Context, categoryID string) ([]domain.BlogPost, error) {
	const query = `SELECT ` + blogPostColumns + ` FROM blog_posts
		WHERE status = 'published' AND category_id = $1
		ORDER BY published_at DESC NULLS LAST, title ASC`
	return QueryAll[domain.BlogPost](ctx, r.Pool(), query, categoryID)
}

// ListPublishedByTag returns only published posts associated with the given tag
// via the post_tags join table, ordered by published_at descending (Req 11.7).
func (r *BlogRepository) ListPublishedByTag(ctx context.Context, tagID string) ([]domain.BlogPost, error) {
	const query = `SELECT p.id, p.author_id, p.category_id, p.title, p.slug, p.body, p.status, p.published_at
		FROM blog_posts p
		INNER JOIN post_tags pt ON pt.post_id = p.id
		WHERE p.status = 'published' AND pt.tag_id = $1
		ORDER BY p.published_at DESC NULLS LAST, p.title ASC`
	return QueryAll[domain.BlogPost](ctx, r.Pool(), query, tagID)
}

// SlugExists reports whether a blog post with the given slug already exists. It
// is supplied to the Slug Service as an ExistsFn for collision detection
// (Req 11.2).
func (r *BlogRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM blog_posts WHERE slug = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, slug).Scan(&exists)
	return exists, err
}
