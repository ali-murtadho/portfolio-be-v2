package service

import (
	"context"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// TechnologyService encapsulates business logic for the Technology aggregate (Req 6).
type TechnologyService struct {
	technologies *repository.TechnologyRepository
}

// NewTechnologyService constructs a TechnologyService.
func NewTechnologyService(technologies *repository.TechnologyRepository) *TechnologyService {
	return &TechnologyService{technologies: technologies}
}

// CreateTechnologyInput holds the fields accepted for creating a technology.
type CreateTechnologyInput struct {
	Name string `json:"name"`
}

// Create validates and persists a new technology. Returns 409 on duplicate name (Req 6.1, 6.2).
func (s *TechnologyService) Create(ctx context.Context, input CreateTechnologyInput) (*domain.Technology, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}

	tech := &domain.Technology{Name: name}
	if err := s.technologies.Create(ctx, tech); err != nil {
		if err == repository.ErrConflict {
			return nil, render.NewConflict("technology with this name already exists")
		}
		return nil, err
	}

	return tech, nil
}

// List returns all technologies (Req 6.4).
func (s *TechnologyService) List(ctx context.Context) ([]domain.Technology, error) {
	return s.technologies.List(ctx)
}

// Delete removes a technology by ID. The ON DELETE CASCADE on
// project_technologies ensures associations are removed (Req 6.3).
func (s *TechnologyService) Delete(ctx context.Context, id string) error {
	if err := s.technologies.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("technology not found")
		}
		return err
	}
	return nil
}
