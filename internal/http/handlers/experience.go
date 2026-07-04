package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// ExperienceHandler handles the public experience endpoint and the admin
// experience endpoints (Req 8.1–8.5).
type ExperienceHandler struct {
	svc *service.ExperienceService
}

// NewExperienceHandler constructs an ExperienceHandler.
func NewExperienceHandler(svc *service.ExperienceService) *ExperienceHandler {
	return &ExperienceHandler{svc: svc}
}

// List handles GET /experience. Returns experiences ordered by start date
// descending, each tagged current when open-ended (Req 8.3, 8.4).
func (h *ExperienceHandler) List(w http.ResponseWriter, r *http.Request) {
	experiences, err := h.svc.List(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, experiences)
}

// Create handles POST /admin/experience. Returns 201; an end date before the
// start date yields 400 (Req 8.1, 8.2).
func (h *ExperienceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.ExperienceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	exp, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, exp)
}

// Update handles PUT /admin/experience/{id}. Returns 200 (Req 8.5).
func (h *ExperienceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.ExperienceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	exp, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, exp)
}

// Delete handles DELETE /admin/experience/{id}. Returns 200 (Req 8.5).
func (h *ExperienceHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
