package handlers

import (
	"net/http"

	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// DashboardHandler handles the admin dashboard summary endpoint (Req 15.1,
// 15.2, 15.3).
type DashboardHandler struct {
	svc *service.DashboardService
}

// NewDashboardHandler constructs a DashboardHandler.
func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

// Get handles GET /admin/dashboard. Returns the total content counts, the
// unread-message count, and the 5 most recent Messages (Req 15.1, 15.2, 15.3).
func (h *DashboardHandler) Get(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.Summary(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, summary)
}
