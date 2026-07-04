package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// SocialLinkHandler handles admin social-link endpoints (Req 4.1, 4.2, 4.3).
type SocialLinkHandler struct {
	svc *service.SocialLinkService
}

// NewSocialLinkHandler constructs a SocialLinkHandler.
func NewSocialLinkHandler(svc *service.SocialLinkService) *SocialLinkHandler {
	return &SocialLinkHandler{svc: svc}
}

// Create handles POST /admin/social-links. Returns 201 on success (Req 4.1).
func (h *SocialLinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CreateSocialLinkInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	link, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusCreated, link)
}

// Update handles PUT /admin/social-links/{id}. Returns 200 on success (Req 4.2).
func (h *SocialLinkHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.UpdateSocialLinkInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	link, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusOK, link)
}

// Delete handles DELETE /admin/social-links/{id}. Returns 200 on success (Req 4.2).
func (h *SocialLinkHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
