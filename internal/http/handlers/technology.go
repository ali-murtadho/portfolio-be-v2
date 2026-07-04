package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// TechnologyHandler handles technology endpoints (Req 6.1–6.4).
type TechnologyHandler struct {
	svc *service.TechnologyService
}

// NewTechnologyHandler constructs a TechnologyHandler.
func NewTechnologyHandler(svc *service.TechnologyService) *TechnologyHandler {
	return &TechnologyHandler{svc: svc}
}

// List handles GET /technologies. Returns all technologies (Req 6.4).
func (h *TechnologyHandler) List(w http.ResponseWriter, r *http.Request) {
	techs, err := h.svc.List(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, techs)
}

// Create handles POST /admin/technologies. Returns 201 on success (Req 6.1).
func (h *TechnologyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CreateTechnologyInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	tech, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusCreated, tech)
}

// Delete handles DELETE /admin/technologies/{id}. Returns 200 on success (Req 6.3).
func (h *TechnologyHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
