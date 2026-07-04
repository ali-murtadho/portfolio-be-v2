package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// SkillHandler handles the public skills endpoint and the admin skill-category
// and skill endpoints (Req 7.1–7.6).
type SkillHandler struct {
	svc *service.SkillService
}

// NewSkillHandler constructs a SkillHandler.
func NewSkillHandler(svc *service.SkillService) *SkillHandler {
	return &SkillHandler{svc: svc}
}

// ListGrouped handles GET /skills. Returns skills grouped by category (Req 7.6).
func (h *SkillHandler) ListGrouped(w http.ResponseWriter, r *http.Request) {
	groups, err := h.svc.ListGrouped(r.Context())
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, groups)
}

// ---------------------------------------------------------------------------
// Skill categories
// ---------------------------------------------------------------------------

// CreateCategory handles POST /admin/skill-categories. Returns 201 (Req 7.1).
func (h *SkillHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var input service.CreateSkillCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	category, err := h.svc.CreateCategory(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, category)
}

// UpdateCategory handles PUT /admin/skill-categories/{id}. Returns 200 (Req 7.5).
func (h *SkillHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.UpdateSkillCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	category, err := h.svc.UpdateCategory(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, category)
}

// DeleteCategory handles DELETE /admin/skill-categories/{id}. Returns 200 (Req 7.5).
func (h *SkillHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	if err := h.svc.DeleteCategory(r.Context(), id); err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

// ---------------------------------------------------------------------------
// Skills
// ---------------------------------------------------------------------------

// CreateSkill handles POST /admin/skills. Returns 201; proficiency outside
// [1,5] yields 400 (Req 7.2, 7.3, 7.4).
func (h *SkillHandler) CreateSkill(w http.ResponseWriter, r *http.Request) {
	var input service.CreateSkillInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	skill, err := h.svc.CreateSkill(r.Context(), input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusCreated, skill)
}

// UpdateSkill handles PUT /admin/skills/{id}. Returns 200 (Req 7.5).
func (h *SkillHandler) UpdateSkill(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	var input service.UpdateSkillInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	skill, err := h.svc.UpdateSkill(r.Context(), id, input)
	if err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, skill)
}

// DeleteSkill handles DELETE /admin/skills/{id}. Returns 200 (Req 7.5).
func (h *SkillHandler) DeleteSkill(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.Error(w, r, render.NewValidationError("id is required"))
		return
	}

	if err := h.svc.DeleteSkill(r.Context(), id); err != nil {
		render.Error(w, r, err)
		return
	}
	render.JSONWithRequest(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}
