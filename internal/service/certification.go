package service

import (
	"context"
	"strings"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// CertificationService encapsulates business logic for the Certification
// aggregate (Req 10).
type CertificationService struct {
	certifications *repository.CertificationRepository
}

// NewCertificationService constructs a CertificationService.
func NewCertificationService(certifications *repository.CertificationRepository) *CertificationService {
	return &CertificationService{certifications: certifications}
}

// CertificationInput holds the fields accepted for creating or updating a
// certification. CredentialURL is optional; when present it must use an
// http/https scheme.
type CertificationInput struct {
	Name          string `json:"name"`
	Issuer        string `json:"issuer"`
	IssueDate     string `json:"issueDate"`
	CredentialURL string `json:"credentialUrl"`
}

// parse validates the input and converts it into a domain.Certification. The
// shared http/https URL validator backs the optional credential URL check
// (Req 10.2).
func (s *CertificationService) parse(input CertificationInput) (*domain.Certification, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, render.NewValidationError("name is required")
	}
	issuer := strings.TrimSpace(input.Issuer)
	if issuer == "" {
		return nil, render.NewValidationError("issuer is required")
	}
	issueDate, err := parseRequiredDate("issueDate", input.IssueDate)
	if err != nil {
		return nil, err
	}

	var credentialURL *string
	if trimmed := strings.TrimSpace(input.CredentialURL); trimmed != "" {
		if !domain.IsValidHTTPURL(trimmed) {
			return nil, render.NewValidationError("credentialUrl must use http or https scheme")
		}
		credentialURL = &trimmed
	}

	return &domain.Certification{
		Name:          name,
		Issuer:        issuer,
		IssueDate:     issueDate,
		CredentialURL: credentialURL,
	}, nil
}

// Create validates and persists a new certification, returning 201 on success
// (Req 10.1, 10.2).
func (s *CertificationService) Create(ctx context.Context, input CertificationInput) (*domain.Certification, error) {
	cert, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	if err := s.certifications.Create(ctx, cert); err != nil {
		return nil, err
	}
	return cert, nil
}

// Update validates and persists changes to an existing certification (Req 10.2,
// 10.3).
func (s *CertificationService) Update(ctx context.Context, id string, input CertificationInput) (*domain.Certification, error) {
	cert, err := s.parse(input)
	if err != nil {
		return nil, err
	}
	cert.ID = id
	if err := s.certifications.Update(ctx, cert); err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("certification not found")
		}
		return nil, err
	}
	return cert, nil
}

// Delete removes a certification by ID (Req 10.3).
func (s *CertificationService) Delete(ctx context.Context, id string) error {
	if err := s.certifications.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return render.NewNotFound("certification not found")
		}
		return err
	}
	return nil
}

// List returns all certifications ordered by issue date descending (Req 10.4).
func (s *CertificationService) List(ctx context.Context) ([]domain.Certification, error) {
	return s.certifications.List(ctx)
}
