package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// ProjectHandler handles project endpoints (Req 5.1, 5.6, 5.7, 5.8, 5.9).
type ProjectHandler struct {
	svc *service.ProjectService
}

// NewProjectHandler constructs a ProjectHandler.
func NewProjectHandler(svc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// List handles GET /projects. Returns all projects with their technologies and
// image references. When the ?technology=<id> query parameter is present, the
// result is filtered to projects associated with that technology (Req 5.7, 5.9).
func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	technologyID := r.URL.Query().Get("technology")
	projects, err := h.svc.List(r.Context(), technologyID)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, projects)
}

// GetBySlug handles GET /projects/{slug}. Returns the project detail or 404
// (Req 5.8).
func (h *ProjectHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		render.Error(w, r, render.NewValidationError("slug is required"))
		return
	}

	project, err := h.svc.GetBySlug(r.Context(), slug)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, project)
}

// Create handles POST /admin/projects. Returns 201 on success (Req 5.1).
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CreateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	project, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusCreated, project)
}

// Update handles PUT /admin/projects/{id}. Returns 200 on success (Req 5.6).
func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.UpdateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	project, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusOK, project)
}

// Delete handles DELETE /admin/projects/{id}. Returns 200 on success (Req 5.6).
func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
