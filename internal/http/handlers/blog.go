package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/middleware"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// BlogHandler handles the optional blog endpoints: public listing and detail,
// plus admin CRUD for posts, categories, and tags (Req 11.1–11.7).
type BlogHandler struct {
	svc *service.BlogService
}

// NewBlogHandler constructs a BlogHandler.
func NewBlogHandler(svc *service.BlogService) *BlogHandler {
	return &BlogHandler{svc: svc}
}

// ---------------------------------------------------------------------------
// Public posts
// ---------------------------------------------------------------------------

// List handles GET /blog. Returns only published posts. When the ?category=<id>
// or ?tag=<id> query parameter is present, the result is filtered to matching
// published posts (Req 11.4, 11.7).
func (h *BlogHandler) List(w http.ResponseWriter, r *http.Request) {
	categoryID := r.URL.Query().Get("category")
	tagID := r.URL.Query().Get("tag")

	posts, err := h.svc.ListPublic(r.Context(), categoryID, tagID)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, posts)
}

// GetBySlug handles GET /blog/{slug}. Returns the published post detail or 404
// when the post is missing or in draft status (Req 11.5).
func (h *BlogHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		render.Error(w, r, render.NewValidationError("slug is required"))
		return
	}

	post, err := h.svc.GetPublicBySlug(r.Context(), slug)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, post)
}

// ---------------------------------------------------------------------------
// Admin posts
// ---------------------------------------------------------------------------

// ListAdmin handles GET /admin/blog/posts. Returns all posts including drafts
// (Req 11.1).
func (h *BlogHandler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	posts, err := h.svc.ListAll(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, posts)
}

// CreatePost handles POST /admin/blog/posts. The author is resolved from the
// authenticated admin's JWT claims. Returns 201 on success (Req 11.2).
func (h *BlogHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var input service.CreateBlogPostInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	if claims := middleware.AdminClaimsFrom(r.Context()); claims != nil {
		input.AuthorID = claims.AdminID
	}

	post, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, post)
}

// UpdatePost handles PUT /admin/blog/posts/{id}. Returns 200 on success
// (Req 11.1).
func (h *BlogHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.UpdateBlogPostInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	post, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, post)
}

// DeletePost handles DELETE /admin/blog/posts/{id}. Returns 200 on success
// (Req 11.1).
func (h *BlogHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

// ---------------------------------------------------------------------------
// Admin categories
// ---------------------------------------------------------------------------

// ListCategories handles GET /admin/blog/categories. Returns all categories
// (Req 11.1).
func (h *BlogHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.svc.ListCategories(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, categories)
}

// CreateCategory handles POST /admin/blog/categories. Returns 201 (Req 11.1).
func (h *BlogHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var input service.CreateBlogCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	category, err := h.svc.CreateCategory(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, category)
}

// UpdateCategory handles PUT /admin/blog/categories/{id}. Returns 200 (Req 11.1).
func (h *BlogHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.UpdateBlogCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	category, err := h.svc.UpdateCategory(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, category)
}

// DeleteCategory handles DELETE /admin/blog/categories/{id}. Returns 200
// (Req 11.1).
func (h *BlogHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	if err := h.svc.DeleteCategory(r.Context(), id); err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

// ---------------------------------------------------------------------------
// Admin tags
// ---------------------------------------------------------------------------

// ListTags handles GET /admin/blog/tags. Returns all tags (Req 11.1).
func (h *BlogHandler) ListTags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.svc.ListTags(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, tags)
}

// CreateTag handles POST /admin/blog/tags. Returns 201; duplicate name yields
// 409 (Req 11.1).
func (h *BlogHandler) CreateTag(w http.ResponseWriter, r *http.Request) {
	var input service.CreateTagInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	tag, err := h.svc.CreateTag(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, tag)
}

// DeleteTag handles DELETE /admin/blog/tags/{id}. Returns 200 (Req 11.1).
func (h *BlogHandler) DeleteTag(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	if err := h.svc.DeleteTag(r.Context(), id); err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}
