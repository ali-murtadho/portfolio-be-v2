package service

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// BlogService encapsulates business logic for the optional Blog aggregate. It
// coordinates slug generation, the blog_posts row, its category and tag
// associations, and the draft/published publication lifecycle (Req 11).
type BlogService struct {
	blog  *repository.BlogRepository
	users *repository.UserRepository
	slugs *SlugService
}

// NewBlogService constructs a BlogService.
func NewBlogService(
	blog *repository.BlogRepository,
	users *repository.UserRepository,
	slugs *SlugService,
) *BlogService {
	return &BlogService{blog: blog, users: users, slugs: slugs}
}

// ---------------------------------------------------------------------------
// Blog categories
// ---------------------------------------------------------------------------

// CreateBlogCategoryInput holds the fields accepted for creating a category.
type CreateBlogCategoryInput struct {
	Name string `json:"name"`
}

// UpdateBlogCategoryInput holds the fields accepted for updating a category.
type UpdateBlogCategoryInput struct {
	Name string `json:"name"`
}

// ListCategories returns all blog categories (Req 11.1).
func (s *BlogService) ListCategories(ctx context.Context) ([]domain.BlogCategory, error) {
	categories, err := s.blog.ListCategories(ctx)
	if err != nil {
		return nil, mapBlogError(err)
	}
	return categories, nil
}

// CreateCategory validates input, generates a unique slug from the name, and
// persists the category (Req 11.1).
func (s *BlogService) CreateCategory(ctx context.Context, input CreateBlogCategoryInput) (*domain.BlogCategory, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}

	slug, err := s.slugs.Generate(ctx, name, s.blog.CategorySlugExists)
	if err != nil {
		return nil, err
	}

	category := &domain.BlogCategory{Name: name, Slug: slug}
	if err := s.blog.CreateCategory(ctx, category); err != nil {
		return nil, mapBlogError(err)
	}
	return category, nil
}

// UpdateCategory validates input and persists changes to an existing category,
// regenerating the slug from the new name (Req 11.1).
func (s *BlogService) UpdateCategory(ctx context.Context, id string, input UpdateBlogCategoryInput) (*domain.BlogCategory, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}

	slug, err := s.slugs.Generate(ctx, name, s.blog.CategorySlugExists)
	if err != nil {
		return nil, err
	}

	category := &domain.BlogCategory{ID: id, Name: name, Slug: slug}
	if err := s.blog.UpdateCategory(ctx, category); err != nil {
		return nil, mapBlogError(err)
	}
	return category, nil
}

// DeleteCategory removes a blog category by ID (Req 11.1).
func (s *BlogService) DeleteCategory(ctx context.Context, id string) error {
	if err := s.blog.DeleteCategory(ctx, id); err != nil {
		return mapBlogError(err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Tags
// ---------------------------------------------------------------------------

// CreateTagInput holds the fields accepted for creating a tag.
type CreateTagInput struct {
	Name string `json:"name"`
}

// ListTags returns all tags (Req 11.1).
func (s *BlogService) ListTags(ctx context.Context) ([]domain.Tag, error) {
	tags, err := s.blog.ListTags(ctx)
	if err != nil {
		return nil, mapBlogError(err)
	}
	return tags, nil
}

// CreateTag validates and persists a new tag. Returns 409 on duplicate name
// (Req 11.1).
func (s *BlogService) CreateTag(ctx context.Context, input CreateTagInput) (*domain.Tag, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}

	tag := &domain.Tag{Name: name}
	if err := s.blog.CreateTag(ctx, tag); err != nil {
		return nil, mapBlogError(err)
	}
	return tag, nil
}

// DeleteTag removes a tag by ID. The ON DELETE CASCADE on post_tags removes
// associations automatically (Req 11.1).
func (s *BlogService) DeleteTag(ctx context.Context, id string) error {
	if err := s.blog.DeleteTag(ctx, id); err != nil {
		return mapBlogError(err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Blog posts
// ---------------------------------------------------------------------------

// CreateBlogPostInput holds the fields accepted for creating a blog post. Title
// is required; body, categoryId, status, and tagIds are optional. AuthorID is
// supplied by the handler from the authenticated admin's JWT claims, not the
// request body (Req 11.2, 11.6).
type CreateBlogPostInput struct {
	AuthorID   string   `json:"-"`
	Title      string   `json:"title"`
	Body       *string  `json:"body"`
	CategoryID *string  `json:"categoryId"`
	Status     string   `json:"status"`
	TagIDs     []string `json:"tagIds"`
}

// UpdateBlogPostInput holds the fields accepted for updating a blog post. The
// provided tag set replaces the existing associations (Req 11.6).
type UpdateBlogPostInput struct {
	Title      string   `json:"title"`
	Body       *string  `json:"body"`
	CategoryID *string  `json:"categoryId"`
	Status     string   `json:"status"`
	TagIDs     []string `json:"tagIds"`
}

// PublicBlogPost is the response shape for the public and admin blog endpoints.
// It embeds the post fields plus its category and tags (Req 11.4, 11.5, 11.7).
type PublicBlogPost struct {
	ID          string               `json:"id"`
	AuthorID    string               `json:"authorId"`
	Title       string               `json:"title"`
	Slug        string               `json:"slug"`
	Body        *string              `json:"body"`
	Status      string               `json:"status"`
	PublishedAt *string              `json:"publishedAt"`
	Category    *domain.BlogCategory `json:"category"`
	Tags        []domain.Tag         `json:"tags"`
}

// Create validates input, generates a unique slug, and persists the post along
// with its tag associations atomically. The publication status defaults to
// draft when omitted; publishing stamps published_at with the current time
// (Req 11.2, 11.3, 11.6).
func (s *BlogService) Create(ctx context.Context, input CreateBlogPostInput) (*domain.BlogPost, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, render.NewValidationError("title is required")
	}

	status, err := normalizeStatus(input.Status)
	if err != nil {
		return nil, err
	}
	if err := s.requireAuthor(ctx, input.AuthorID); err != nil {
		return nil, err
	}
	if err := s.validateCategory(ctx, input.CategoryID); err != nil {
		return nil, err
	}
	if err := s.validateTagIDs(ctx, input.TagIDs); err != nil {
		return nil, err
	}

	slug, err := s.slugs.Generate(ctx, title, s.blog.SlugExists)
	if err != nil {
		return nil, err
	}

	post := &domain.BlogPost{
		AuthorID:    input.AuthorID,
		CategoryID:  normalizeOptionalID(input.CategoryID),
		Title:       title,
		Slug:        slug,
		Body:        input.Body,
		Status:      status,
		PublishedAt: publishedAtFor(status, nil),
	}

	err = s.blog.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.blog.Create(ctx, tx, post); err != nil {
			return err
		}
		return s.syncTags(ctx, tx, post.ID, input.TagIDs)
	})
	if err != nil {
		return nil, mapBlogError(err)
	}

	return post, nil
}

// Update validates input and replaces the post's fields and tag associations
// atomically. Returns 404 when the post does not exist. Transitioning to
// published stamps published_at if not already set (Req 11.1, 11.6).
func (s *BlogService) Update(ctx context.Context, id string, input UpdateBlogPostInput) (*domain.BlogPost, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, render.NewValidationError("title is required")
	}

	status, err := normalizeStatus(input.Status)
	if err != nil {
		return nil, err
	}
	if err := s.validateCategory(ctx, input.CategoryID); err != nil {
		return nil, err
	}
	if err := s.validateTagIDs(ctx, input.TagIDs); err != nil {
		return nil, err
	}

	existing, err := s.blog.GetByID(ctx, id)
	if err != nil {
		return nil, mapBlogError(err)
	}

	post := &domain.BlogPost{
		ID:          id,
		AuthorID:    existing.AuthorID,
		CategoryID:  normalizeOptionalID(input.CategoryID),
		Title:       title,
		Slug:        existing.Slug,
		Body:        input.Body,
		Status:      status,
		PublishedAt: publishedAtFor(status, existing.PublishedAt),
	}

	err = s.blog.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.blog.Update(ctx, tx, post); err != nil {
			return err
		}
		if err := s.blog.DeletePostTags(ctx, tx, id); err != nil {
			return err
		}
		return s.syncTags(ctx, tx, id, input.TagIDs)
	})
	if err != nil {
		return nil, mapBlogError(err)
	}

	return post, nil
}

// Delete removes a blog post by ID. The ON DELETE CASCADE removes its tag
// associations (Req 11.1).
func (s *BlogService) Delete(ctx context.Context, id string) error {
	if err := s.blog.Delete(ctx, id); err != nil {
		return mapBlogError(err)
	}
	return nil
}

// ListAll returns every blog post (draft and published) with category and tags.
// It backs the admin listing.
func (s *BlogService) ListAll(ctx context.Context) ([]PublicBlogPost, error) {
	posts, err := s.blog.List(ctx)
	if err != nil {
		return nil, mapBlogError(err)
	}
	return s.toPublicBlogPosts(ctx, posts)
}

// ListPublic returns only published posts with their category and tags. When
// categoryID or tagID is provided, the result is filtered to matching published
// posts (Req 11.4, 11.7).
func (s *BlogService) ListPublic(ctx context.Context, categoryID, tagID string) ([]PublicBlogPost, error) {
	var (
		posts []domain.BlogPost
		err   error
	)
	switch {
	case strings.TrimSpace(categoryID) != "":
		posts, err = s.blog.ListPublishedByCategory(ctx, categoryID)
	case strings.TrimSpace(tagID) != "":
		posts, err = s.blog.ListPublishedByTag(ctx, tagID)
	default:
		posts, err = s.blog.ListPublished(ctx)
	}
	if err != nil {
		return nil, mapBlogError(err)
	}
	return s.toPublicBlogPosts(ctx, posts)
}

// GetPublicBySlug returns a single published post by slug. A draft or missing
// post yields a 404 so unpublished content is never exposed (Req 11.5).
func (s *BlogService) GetPublicBySlug(ctx context.Context, slug string) (*PublicBlogPost, error) {
	post, err := s.blog.GetBySlug(ctx, slug)
	if err != nil {
		return nil, mapBlogError(err)
	}
	if post.Status != domain.BlogStatusPublished {
		return nil, render.NewNotFound("blog post not found")
	}
	return s.toPublicBlogPost(ctx, post)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// syncTags inserts the tag associations for a post within the transaction
// (Req 11.6).
func (s *BlogService) syncTags(ctx context.Context, tx pgx.Tx, postID string, tagIDs []string) error {
	for _, tagID := range tagIDs {
		if err := s.blog.AssociateTagWithPost(ctx, tx, postID, tagID); err != nil {
			return err
		}
	}
	return nil
}

// toPublicBlogPosts maps a slice of posts into the public response shape.
func (s *BlogService) toPublicBlogPosts(ctx context.Context, posts []domain.BlogPost) ([]PublicBlogPost, error) {
	views := make([]PublicBlogPost, 0, len(posts))
	for i := range posts {
		view, err := s.toPublicBlogPost(ctx, &posts[i])
		if err != nil {
			return nil, err
		}
		views = append(views, *view)
	}
	return views, nil
}

// toPublicBlogPost loads a post's tags and (optional) category and assembles the
// public response shape (Req 11.4, 11.5, 11.7).
func (s *BlogService) toPublicBlogPost(ctx context.Context, p *domain.BlogPost) (*PublicBlogPost, error) {
	tags, err := s.blog.ListTagsByPostID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if tags == nil {
		tags = []domain.Tag{}
	}

	var category *domain.BlogCategory
	if p.CategoryID != nil {
		categories, err := s.blog.ListCategories(ctx)
		if err != nil {
			return nil, err
		}
		for i := range categories {
			if categories[i].ID == *p.CategoryID {
				category = &categories[i]
				break
			}
		}
	}

	var publishedAt *string
	if p.PublishedAt != nil {
		formatted := p.PublishedAt.Format(time.RFC3339)
		publishedAt = &formatted
	}

	return &PublicBlogPost{
		ID:          p.ID,
		AuthorID:    p.AuthorID,
		Title:       p.Title,
		Slug:        p.Slug,
		Body:        p.Body,
		Status:      p.Status,
		PublishedAt: publishedAt,
		Category:    category,
		Tags:        tags,
	}, nil
}

// requireAuthor validates that the resolved author (the authenticated admin)
// exists, returning a 401 when the claim is absent and a 400 when the user is
// unknown (Req 11.2).
func (s *BlogService) requireAuthor(ctx context.Context, authorID string) error {
	if strings.TrimSpace(authorID) == "" {
		return render.NewUnauthorized("authenticated admin required")
	}
	exists, err := s.users.ExistsByID(ctx, authorID)
	if err != nil {
		return err
	}
	if !exists {
		return render.NewValidationError("author does not exist: " + authorID)
	}
	return nil
}

// validateCategory ensures the referenced category (when provided) exists,
// returning a 400 validation error otherwise (Req 11.6).
func (s *BlogService) validateCategory(ctx context.Context, categoryID *string) error {
	id := normalizeOptionalID(categoryID)
	if id == nil {
		return nil
	}
	exists, err := s.blog.CategoryExistsByID(ctx, *id)
	if err != nil {
		return err
	}
	if !exists {
		return render.NewValidationError("blog category does not exist: " + *id)
	}
	return nil
}

// validateTagIDs ensures every referenced tag exists, returning a 400 validation
// error otherwise (Req 11.6).
func (s *BlogService) validateTagIDs(ctx context.Context, ids []string) error {
	for _, id := range ids {
		exists, err := s.blog.TagExistsByID(ctx, id)
		if err != nil {
			return err
		}
		if !exists {
			return render.NewValidationError("tag does not exist: " + id)
		}
	}
	return nil
}

// normalizeStatus trims the status and applies the draft default when empty.
// An unrecognized value yields a 400 validation error (Req 11.3).
func normalizeStatus(status string) (string, error) {
	status = strings.TrimSpace(status)
	if status == "" {
		return domain.BlogStatusDraft, nil
	}
	if !domain.IsValidBlogStatus(status) {
		return "", render.NewValidationError("status must be one of: draft, published")
	}
	return status, nil
}

// normalizeOptionalID trims an optional ID pointer, returning nil for nil or
// blank values so blank strings are stored as SQL NULL.
func normalizeOptionalID(id *string) *string {
	if id == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*id)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// publishedAtFor decides the published_at timestamp for a post given its status
// and any existing timestamp. Publishing stamps the current time when not
// already set; reverting to draft clears the timestamp (Req 11.3).
func publishedAtFor(status string, existing *time.Time) *time.Time {
	if status != domain.BlogStatusPublished {
		return nil
	}
	if existing != nil {
		return existing
	}
	now := time.Now().UTC()
	return &now
}

// mapBlogError translates repository sentinels into HTTP-aware AppErrors.
func mapBlogError(err error) error {
	switch err {
	case repository.ErrNotFound:
		return render.NewNotFound("blog resource not found")
	case repository.ErrConflict:
		return render.NewConflict("blog resource already exists")
	default:
		return err
	}
}
