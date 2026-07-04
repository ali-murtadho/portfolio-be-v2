package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
	"github.com/portfolio/portfolio-api/internal/service"
)

// ProfileHandler handles the public and admin profile endpoints.
type ProfileHandler struct {
	profileSvc *service.ProfileService
}

// NewProfileHandler constructs a ProfileHandler with the required service.
func NewProfileHandler(profileSvc *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{profileSvc: profileSvc}
}

// GetPublic handles GET /profile. It returns the profile fields, CV reference,
// and ordered social links (Req 3.3, 3.4, 4.4).
func (h *ProfileHandler) GetPublic(w http.ResponseWriter, r *http.Request) {
	pub, err := h.profileSvc.GetPublic(r.Context())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			render.Error(w, r, render.NewNotFound("profile not found"))
			return
		}
		render.Error(w, r, render.NewInternal(err))
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, pub)
}

// UpdateAdmin handles PUT /admin/profile. It persists the updated profile
// fields (Req 3.2, 3.5).
func (h *ProfileHandler) UpdateAdmin(w http.ResponseWriter, r *http.Request) {
	var input service.UpdateProfileInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	profile, err := h.profileSvc.Update(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusOK, profile)
}
