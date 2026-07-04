package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// MessageHandler handles the admin message endpoints (Req 13.1, 13.3, 13.4).
type MessageHandler struct {
	svc *service.MessageService
}

// NewMessageHandler constructs a MessageHandler.
func NewMessageHandler(svc *service.MessageService) *MessageHandler {
	return &MessageHandler{svc: svc}
}

// List handles GET /admin/messages. Returns messages ordered by created_at
// descending (Req 13.1).
func (h *MessageHandler) List(w http.ResponseWriter, r *http.Request) {
	messages, err := h.svc.List(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, messages)
}

// MarkRead handles PATCH /admin/messages/{id}/read. Sets is_read = true and
// returns 200 (Req 13.3).
func (h *MessageHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	if err := h.svc.MarkRead(r.Context(), id); err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, map[string]string{"status": "ok"})
}

// Delete handles DELETE /admin/messages/{id}. Removes the message and returns
// 200 (Req 13.4).
func (h *MessageHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
