package service

import (
	"context"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// defaultProfileID is a fixed UUID used for the single-row profile. This
// ensures that upserts always target the same row (Req 3.1).
const defaultProfileID = "00000000-0000-0000-0000-000000000001"

// ProfileService encapsulates business logic for the Profile aggregate.
type ProfileService struct {
	profiles    *repository.ProfileRepository
	socialLinks *repository.SocialLinkRepository
}

// NewProfileService constructs a ProfileService.
func NewProfileService(
	profiles *repository.ProfileRepository,
	socialLinks *repository.SocialLinkRepository,
) *ProfileService {
	return &ProfileService{
		profiles:    profiles,
		socialLinks: socialLinks,
	}
}

// PublicProfile is the response shape for the public profile endpoint. It
// includes the profile fields and ordered social links (Req 3.3, 3.4, 4.4).
type PublicProfile struct {
	ID           string              `json:"id"`
	FullName     string              `json:"fullName"`
	Headline     *string             `json:"headline"`
	Bio          *string             `json:"bio"`
	PhotoAssetID *string             `json:"photoAssetId,omitempty"`
	CVAssetID    *string             `json:"cvAssetId,omitempty"`
	SocialLinks  []domain.SocialLink `json:"socialLinks"`
}

// GetPublic returns the profile with its ordered social links for the public
// endpoint (Req 3.3, 3.4, 4.4).
func (s *ProfileService) GetPublic(ctx context.Context) (*PublicProfile, error) {
	profile, err := s.profiles.Get(ctx)
	if err != nil {
		return nil, err
	}

	links, err := s.socialLinks.ListByProfile(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	return &PublicProfile{
		ID:           profile.ID,
		FullName:     profile.FullName,
		Headline:     profile.Headline,
		Bio:          profile.Bio,
		PhotoAssetID: profile.PhotoAssetID,
		CVAssetID:    profile.CVAssetID,
		SocialLinks:  links,
	}, nil
}

// UpdateProfileInput holds the fields accepted for profile update.
type UpdateProfileInput struct {
	FullName     string  `json:"fullName"`
	Headline     *string `json:"headline"`
	Bio          *string `json:"bio"`
	PhotoAssetID *string `json:"photoAssetId"`
	CVAssetID    *string `json:"cvAssetId"`
}

// Update persists the profile. Full name is required (Req 3.5). The profile is
// enforced as a single row using a fixed ID (Req 3.1).
func (s *ProfileService) Update(ctx context.Context, input UpdateProfileInput) (*domain.Profile, error) {
	if strings.TrimSpace(input.FullName) == "" {
		return nil, render.NewValidationError("full_name is required")
	}

	profile := &domain.Profile{
		ID:           defaultProfileID,
		FullName:     strings.TrimSpace(input.FullName),
		Headline:     input.Headline,
		Bio:          input.Bio,
		PhotoAssetID: input.PhotoAssetID,
		CVAssetID:    input.CVAssetID,
	}

	if err := s.profiles.Upsert(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}
