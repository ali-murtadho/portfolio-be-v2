package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// EducationHandler handles the public education endpoint and the admin
// education endpoints (Req 9.1–9.4).
type EducationHandler struct {
	svc *service.EducationService
}

// NewEducationHandler constructs an EducationHandler.
func NewEducationHandler(svc *service.EducationService) *EducationHandler {
	return &EducationHandler{svc: svc}
}

// List handles GET /education. Returns education entries ordered by start date
// descending (Req 9.4).
func (h *EducationHandler) List(w http.ResponseWriter, r *http.Request) {
	education, err := h.svc.List(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, education)
}

// Create handles POST /admin/education. Returns 201; an end date before the
// start date yields 400 (Req 9.1, 9.2).
func (h *EducationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.EducationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	edu, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, edu)
}

// Update handles PUT /admin/education/{id}. Returns 200 (Req 9.3).
func (h *EducationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.EducationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	edu, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, edu)
}

// Delete handles DELETE /admin/education/{id}. Returns 200 (Req 9.3).
func (h *EducationHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
