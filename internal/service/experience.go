package service

import (
	"context"
	"strings"
	"time"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// dateLayout is the wire format accepted for date-only fields (YYYY-MM-DD).
const dateLayout = "2006-01-02"

// parseRequiredDate parses a required YYYY-MM-DD date string, returning a
// validation error when it is empty or malformed.
func parseRequiredDate(field, value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, render.NewValidationError(field + " is required")
	}
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, render.NewValidationError(field + " must be a valid date in YYYY-MM-DD format")
	}
	return t, nil
}

// parseOptionalDate parses an optional YYYY-MM-DD date string. An empty string
// yields a nil pointer (denoting an open-ended range); a malformed value yields
// a validation error.
func parseOptionalDate(field, value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		return nil, render.NewValidationError(field + " must be a valid date in YYYY-MM-DD format")
	}
	return &t, nil
}

// ExperienceService encapsulates business logic for the Experience aggregate
// (Req 8).
type ExperienceService struct {
	experiences *repository.ExperienceRepository
}

// NewExperienceService constructs an ExperienceService.
func NewExperienceService(experiences *repository.ExperienceRepository) *ExperienceService {
	return &ExperienceService{experiences: experiences}
}

// ExperienceInput holds the fields accepted for creating or updating an
// experience. EndDate is optional; an empty value denotes a current position.
type ExperienceInput struct {
	Role         string `json:"role"`
	Organization string `json:"organization"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
}

// parse validates the input and converts it into a domain.Experience. The
// shared date-range validator rejects an end date before the start date
// (Req 8.2).
func (s *ExperienceService) parse(input ExperienceInput) (*domain.Experience, error) {
	role := strings.TrimSpace(input.Role)
	if role == "" {
		return nil, render.NewValidationError("role is required")
	}
	organization := strings.TrimSpace(input.Organization)
	if organization == "" {
		return nil, render.NewValidationError("organization is required")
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
	return &domain.Experience{
		Role:         role,
		Organization: organization,
		StartDate:    start,
		EndDate:      end,
	}, nil
}

// Create validates and persists a new experience, returning 201 on success
// (Req 8.1, 8.2).
func (s *ExperienceService) Create(ctx context.Context, input ExperienceInput) (*domain.Experience, error) {
	exp, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	if err := s.experiences.Create(ctx, exp); err != nil {
		return nil, err
	}
	return exp, nil
}

// Update validates and persists changes to an existing experience (Req 8.2,
// 8.5).
func (s *ExperienceService) Update(ctx context.Context, id string, input ExperienceInput) (*domain.Experience, error) {
	exp, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	exp.ID = id
	if err := s.experiences.Update(ctx, exp); err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("experience not found")
		}
		return nil, err
	}
	return exp, nil
}

// Delete removes an experience by ID (Req 8.5).
func (s *ExperienceService) Delete(ctx context.Context, id string) error {
	if err := s.experiences.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("experience not found")
		}
		return err
	}
	return nil
}

// PublicExperience is the public response shape for an experience. It includes
// a derived `current` flag for open-ended entries (Req 8.3).
type PublicExperience struct {
	domain.Experience
	Current bool `json:"current"`
}

// List returns all experiences ordered by start date descending, each tagged
// with whether it is current (Req 8.3, 8.4).
func (s *ExperienceService) List(ctx context.Context) ([]PublicExperience, error) {
	experiences, err := s.experiences.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]PublicExperience, 0, len(experiences))
	for _, e := range experiences {
		result = append(result, PublicExperience{Experience: e, Current: e.IsCurrent()})
	}
	return result, nil
}
