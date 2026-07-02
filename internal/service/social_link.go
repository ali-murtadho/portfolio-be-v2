package service

import (
	"context"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// SocialLinkService encapsulates business logic for social links (Req 4).
type SocialLinkService struct {
	socialLinks *repository.SocialLinkRepository
	profiles    *repository.ProfileRepository
}

// NewSocialLinkService constructs a SocialLinkService.
func NewSocialLinkService(
	socialLinks *repository.SocialLinkRepository,
	profiles *repository.ProfileRepository,
) *SocialLinkService {
	return &SocialLinkService{
		socialLinks: socialLinks,
		profiles:    profiles,
	}
}

// CreateInput holds the fields for creating a social link.
type CreateSocialLinkInput struct {
	Label        string `json:"label"`
	URL          string `json:"url"`
	DisplayOrder int    `json:"displayOrder"`
}

// Create validates and persists a new social link, returning 201 on success
// (Req 4.1, 4.3).
func (s *SocialLinkService) Create(ctx context.Context, input CreateSocialLinkInput) (*domain.SocialLink, error) {
	if err := s.validate(input.Label, input.URL); err != nil {
		return nil, err
	}

	// Ensure a profile exists to associate the link with.
	profile, err := s.profiles.Get(ctx)
	if err != nil {
		return nil, err
	}

	link := &domain.SocialLink{
		ProfileID:    profile.ID,
		Label:        strings.TrimSpace(input.Label),
		URL:          strings.TrimSpace(input.URL),
		DisplayOrder: input.DisplayOrder,
	}

	if err := s.socialLinks.Create(ctx, link); err != nil {
		return nil, err
	}

	return link, nil
}

// UpdateSocialLinkInput holds the fields for updating a social link.
type UpdateSocialLinkInput struct {
	Label        string `json:"label"`
	URL          string `json:"url"`
	DisplayOrder int    `json:"displayOrder"`
}

// Update validates and persists changes to an existing social link (Req 4.2, 4.3).
func (s *SocialLinkService) Update(ctx context.Context, id string, input UpdateSocialLinkInput) (*domain.SocialLink, error) {
	if err := s.validate(input.Label, input.URL); err != nil {
		return nil, err
	}

	link := &domain.SocialLink{
		ID:           id,
		Label:        strings.TrimSpace(input.Label),
		URL:          strings.TrimSpace(input.URL),
		DisplayOrder: input.DisplayOrder,
	}

	if err := s.socialLinks.Update(ctx, link); err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("social link not found")
		}
		return nil, err
	}

	return link, nil
}

// Delete removes a social link by ID (Req 4.2).
func (s *SocialLinkService) Delete(ctx context.Context, id string) error {
	if err := s.socialLinks.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("social link not found")
		}
		return err
	}
	return nil
}

// validate checks shared constraints for social link creation and update.
func (s *SocialLinkService) validate(label, rawURL string) error {
	if strings.TrimSpace(label) == "" {
		return render.NewValidationError("label is required")
	}
	if strings.TrimSpace(rawURL) == "" {
		return render.NewValidationError("url is required")
	}
	if !domain.IsValidHTTPURL(rawURL) {
		return render.NewValidationError("url must use http or https scheme")
	}
	return nil
}
