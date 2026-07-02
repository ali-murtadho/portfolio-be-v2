package service

import (
	"context"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// SkillService encapsulates business logic for the SkillCategory and Skill
// aggregates (Req 7).
type SkillService struct {
	skills *repository.SkillRepository
}

// NewSkillService constructs a SkillService.
func NewSkillService(skills *repository.SkillRepository) *SkillService {
	return &SkillService{skills: skills}
}

// ---------------------------------------------------------------------------
// Skill categories
// ---------------------------------------------------------------------------

// CreateSkillCategoryInput holds the fields accepted for creating a category.
type CreateSkillCategoryInput struct {
	Name         string `json:"name"`
	DisplayOrder int    `json:"displayOrder"`
}

// Create validates and persists a new skill category, returning 201 on success
// (Req 7.1).
func (s *SkillService) CreateCategory(ctx context.Context, input CreateSkillCategoryInput) (*domain.SkillCategory, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}

	category := &domain.SkillCategory{Name: name, DisplayOrder: input.DisplayOrder}
	if err := s.skills.CreateCategory(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

// UpdateSkillCategoryInput holds the fields accepted for updating a category.
type UpdateSkillCategoryInput struct {
	Name         string `json:"name"`
	DisplayOrder int    `json:"displayOrder"`
}

// UpdateCategory validates and persists changes to an existing category
// (Req 7.5).
func (s *SkillService) UpdateCategory(ctx context.Context, id string, input UpdateSkillCategoryInput) (*domain.SkillCategory, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}

	category := &domain.SkillCategory{ID: id, Name: name, DisplayOrder: input.DisplayOrder}
	if err := s.skills.UpdateCategory(ctx, category); err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("skill category not found")
		}
		return nil, err
	}
	return category, nil
}

// DeleteCategory removes a skill category by ID. Skills in the category are
// removed via ON DELETE CASCADE (Req 7.5).
func (s *SkillService) DeleteCategory(ctx context.Context, id string) error {
	if err := s.skills.DeleteCategory(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("skill category not found")
		}
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// Skills
// ---------------------------------------------------------------------------

// CreateSkillInput holds the fields accepted for creating a skill.
type CreateSkillInput struct {
	CategoryID  string `json:"categoryId"`
	Name        string `json:"name"`
	Proficiency int    `json:"proficiency"`
}

// CreateSkill validates and persists a new skill, returning 201 on success.
// Proficiency must be an integer in [1,5]; otherwise a 400 is returned
// (Req 7.2, 7.3, 7.4).
func (s *SkillService) CreateSkill(ctx context.Context, input CreateSkillInput) (*domain.Skill, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}
	if !domain.IsValidProficiency(input.Proficiency) {
		return nil, render.NewValidationError("proficiency must be an integer between 1 and 5")
	}
	if err := s.requireCategory(ctx, input.CategoryID); err != nil {
		return nil, err
	}

	skill := &domain.Skill{
		CategoryID:  input.CategoryID,
		Name:        name,
		Proficiency: input.Proficiency,
	}
	if err := s.skills.CreateSkill(ctx, skill); err != nil {
		return nil, err
	}
	return skill, nil
}

// UpdateSkillInput holds the fields accepted for updating a skill.
type UpdateSkillInput struct {
	CategoryID  string `json:"categoryId"`
	Name        string `json:"name"`
	Proficiency int    `json:"proficiency"`
}

// UpdateSkill validates and persists changes to an existing skill (Req 7.3,
// 7.4, 7.5).
func (s *SkillService) UpdateSkill(ctx context.Context, id string, input UpdateSkillInput) (*domain.Skill, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}
	if !domain.IsValidProficiency(input.Proficiency) {
		return nil, render.NewValidationError("proficiency must be an integer between 1 and 5")
	}
	if err := s.requireCategory(ctx, input.CategoryID); err != nil {
		return nil, err
	}

	skill := &domain.Skill{
		ID:          id,
		CategoryID:  input.CategoryID,
		Name:        name,
		Proficiency: input.Proficiency,
	}
	if err := s.skills.UpdateSkill(ctx, skill); err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("skill not found")
		}
		return nil, err
	}
	return skill, nil
}

// DeleteSkill removes a skill by ID (Req 7.5).
func (s *SkillService) DeleteSkill(ctx context.Context, id string) error {
	if err := s.skills.DeleteSkill(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("skill not found")
		}
		return err
	}
	return nil
}

// requireCategory validates that the referenced category exists, returning a
// 400 validation error otherwise (Req 7.2).
func (s *SkillService) requireCategory(ctx context.Context, categoryID string) error {
	if strings.TrimSpace(categoryID) == "" {
		return render.NewValidationError("categoryId is required")
	}
	exists, err := s.skills.CategoryExists(ctx, categoryID)
	if err != nil {
		return err
	}
	if !exists {
		return render.NewValidationError("skill category does not exist: " + categoryID)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Public grouped view
// ---------------------------------------------------------------------------

// PublicSkillCategory is the public response shape: a category together with
// the skills that belong to it (Req 7.6).
type PublicSkillCategory struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	DisplayOrder int            `json:"displayOrder"`
	Skills       []domain.Skill `json:"skills"`
}

// ListGrouped returns all skills grouped under their owning category, ordered
// by category display_order (Req 7.6).
func (s *SkillService) ListGrouped(ctx context.Context) ([]PublicSkillCategory, error) {
	categories, err := s.skills.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	skills, err := s.skills.ListSkills(ctx)
	if err != nil {
		return nil, err
	}

	byCategory := make(map[string][]domain.Skill, len(categories))
	for _, skill := range skills {
		byCategory[skill.CategoryID] = append(byCategory[skill.CategoryID], skill)
	}

	groups := make([]PublicSkillCategory, 0, len(categories))
	for _, c := range categories {
		group := PublicSkillCategory{
			ID:           c.ID,
			Name:         c.Name,
			DisplayOrder: c.DisplayOrder,
			Skills:       byCategory[c.ID],
		}
		if group.Skills == nil {
			group.Skills = []domain.Skill{}
		}
		groups = append(groups, group)
	}
	return groups, nil
}
