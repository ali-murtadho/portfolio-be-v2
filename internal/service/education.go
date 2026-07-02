package service

import (
	"context"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// EducationService encapsulates business logic for the Education aggregate
// (Req 9).
type EducationService struct {
	education *repository.EducationRepository
}

// NewEducationService constructs an EducationService.
func NewEducationService(education *repository.EducationRepository) *EducationService {
	return &EducationService{education: education}
}

// EducationInput holds the fields accepted for creating or updating an
// education entry. EndDate is optional.
type EducationInput struct {
	Institution   string `json:"institution"`
	Qualification string `json:"qualification"`
	StartDate     string `json:"startDate"`
	EndDate       string `json:"endDate"`
}

// parse validates the input and converts it into a domain.Education. The shared
// date-range validator rejects an end date before the start date (Req 9.2).
func (s *EducationService) parse(input EducationInput) (*domain.Education, error) {
	institution := strings.TrimSpace(input.Institution)
	if institution == "" {
		return nil, render.NewValidationError("institution is required")
	}
	qualification := strings.TrimSpace(input.Qualification)
	if qualification == "" {
		return nil, render.NewValidationError("qualification is required")
	}
	start, err := parseRequiredDate("startDate", input.StartDate)
	if err != nil {
		return nil, err
	}
	end, err := parseOptionalDate("endDate", input.EndDate)
	if err != nil {
		return nil, err
	}
	if !domain.IsValidDateRange(start, end) {
		return nil, render.NewValidationError("endDate must not precede startDate")
	}
	return &domain.Education{
		Institution:   institution,
		Qualification: qualification,
		StartDate:     start,
		EndDate:       end,
	}, nil
}

// Create validates and persists a new education entry, returning 201 on success
// (Req 9.1, 9.2).
func (s *EducationService) Create(ctx context.Context, input EducationInput) (*domain.Education, error) {
	edu, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	if err := s.education.Create(ctx, edu); err != nil {
		return nil, err
	}
	return edu, nil
}

// Update validates and persists changes to an existing education entry (Req 9.2,
// 9.3).
func (s *EducationService) Update(ctx context.Context, id string, input EducationInput) (*domain.Education, error) {
	edu, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	edu.ID = id
	if err := s.education.Update(ctx, edu); err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("education entry not found")
		}
		return nil, err
	}
	return edu, nil
}

// Delete removes an education entry by ID (Req 9.3).
func (s *EducationService) Delete(ctx context.Context, id string) error {
	if err := s.education.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("education entry not found")
		}
		return err
	}
	return nil
}

// List returns all education entries ordered by start date descending (Req 9.4).
func (s *EducationService) List(ctx context.Context) ([]domain.Education, error) {
	return s.education.List(ctx)
}
