package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// CertificationHandler handles the public certifications endpoint and the admin
// certification endpoints (Req 10.1–10.4).
type CertificationHandler struct {
	svc *service.CertificationService
}

// NewCertificationHandler constructs a CertificationHandler.
func NewCertificationHandler(svc *service.CertificationService) *CertificationHandler {
	return &CertificationHandler{svc: svc}
}

// List handles GET /certifications. Returns certifications ordered by issue
// date descending (Req 10.4).
func (h *CertificationHandler) List(w http.ResponseWriter, r *http.Request) {
	certifications, err := h.svc.List(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, certifications)
}

// Create handles POST /admin/certifications. Returns 201; a malformed
// credential URL yields 400 (Req 10.1, 10.2).
func (h *CertificationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CertificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	cert, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, cert)
}

// Update handles PUT /admin/certifications/{id}. Returns 200 (Req 10.3).
func (h *CertificationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.CertificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	cert, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, cert)
}

// Delete handles DELETE /admin/certifications/{id}. Returns 200 (Req 10.3).
func (h *CertificationHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
