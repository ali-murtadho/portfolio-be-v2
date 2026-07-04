package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// ContactHandler handles the public contact submission endpoint (Req 12.1).
type ContactHandler struct {
	svc *service.ContactService
}

// NewContactHandler constructs a ContactHandler.
func NewContactHandler(svc *service.ContactService) *ContactHandler {
	return &ContactHandler{svc: svc}
}

// Create handles POST /contact. It persists the submitted message and returns
// 201; an invalid sender email or empty body yields 400 (Req 12.1, 12.2, 12.3).
func (h *ContactHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.ContactInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	msg, err := h.svc.Create(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, msg)
}
