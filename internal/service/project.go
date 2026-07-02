package service

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// ProjectService encapsulates business logic for the Project aggregate. It
// coordinates slug generation, the project row, and its technology/image
// associations within a single transaction (Req 5).
type ProjectService struct {
	projects     *repository.ProjectRepository
	technologies *repository.TechnologyRepository
	slugs        *SlugService
}

// NewProjectService constructs a ProjectService.
func NewProjectService(
	projects *repository.ProjectRepository,
	technologies *repository.TechnologyRepository,
	slugs *SlugService,
) *ProjectService {
	return &ProjectService{
		projects:     projects,
		technologies: technologies,
		slugs:        slugs,
	}
}

// ProjectImageInput describes a single image association supplied on create or
// update. AssetID references an existing media asset (Req 5.5).
type ProjectImageInput struct {
	AssetID      string `json:"assetId"`
	DisplayOrder int    `json:"displayOrder"`
}

// CreateProjectInput holds the fields accepted for creating a project. Title is
// required; description, demoURL, and repoURL are optional (Req 5.1).
type CreateProjectInput struct {
	Title         string              `json:"title"`
	Description   *string             `json:"description"`
	DemoURL       *string             `json:"demoUrl"`
	RepoURL       *string             `json:"repoUrl"`
	TechnologyIDs []string            `json:"technologyIds"`
	Images        []ProjectImageInput `json:"images"`
}

// UpdateProjectInput holds the fields accepted for updating a project. The
// provided technology and image sets replace the existing associations (Req 5.6).
type UpdateProjectInput struct {
	Title         string              `json:"title"`
	Description   *string             `json:"description"`
	DemoURL       *string             `json:"demoUrl"`
	RepoURL       *string             `json:"repoUrl"`
	TechnologyIDs []string            `json:"technologyIds"`
	Images        []ProjectImageInput `json:"images"`
}

// PublicProject is the response shape for the public project endpoints. It
// embeds the project fields plus its technologies and image references
// (Req 5.7, 5.8, 5.9).
type PublicProject struct {
	ID           string                `json:"id"`
	Title        string                `json:"title"`
	Slug         string                `json:"slug"`
	Description  *string               `json:"description"`
	DemoURL      *string               `json:"demoUrl"`
	RepoURL      *string               `json:"repoUrl"`
	CreatedAt    string                `json:"createdAt"`
	Technologies []domain.Technology   `json:"technologies"`
	Images       []domain.ProjectImage `json:"images"`
}

// Create validates input, generates a unique slug, and persists the project
// along with its technology and image associations atomically (Req 5.1, 5.2,
// 5.4, 5.5).
func (s *ProjectService) Create(ctx context.Context, input CreateProjectInput) (*domain.Project, error) {
	if err := validateProjectFields(input.Title, input.DemoURL, input.RepoURL); err != nil {
		return nil, err
	}
	if err := s.validateTechnologyIDs(ctx, input.TechnologyIDs); err != nil {
		return nil, err
	}

	slug, err := s.slugs.Generate(ctx, input.Title, s.projects.SlugExists)
	if err != nil {
		return nil, err
	}

	project := &domain.Project{
		Title:       strings.TrimSpace(input.Title),
		Slug:        slug,
		Description: input.Description,
		DemoURL:     input.DemoURL,
		RepoURL:     input.RepoURL,
	}

	err = s.projects.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.projects.Create(ctx, tx, project); err != nil {
			return err
		}
		if err := s.syncAssociations(ctx, tx, project.ID, input.TechnologyIDs, input.Images); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, mapProjectError(err)
	}

	return project, nil
}

// Update validates input and replaces the project's fields and associations
// atomically. Returns 404 when the project does not exist (Req 5.6).
func (s *ProjectService) Update(ctx context.Context, id string, input UpdateProjectInput) (*domain.Project, error) {
	if err := validateProjectFields(input.Title, input.DemoURL, input.RepoURL); err != nil {
		return nil, err
	}
	if err := s.validateTechnologyIDs(ctx, input.TechnologyIDs); err != nil {
		return nil, err
	}

	existing, err := s.projects.GetByID(ctx, id)
	if err != nil {
		return nil, mapProjectError(err)
	}

	project := &domain.Project{
		ID:          id,
		Title:       strings.TrimSpace(input.Title),
		Slug:        existing.Slug,
		Description: input.Description,
		DemoURL:     input.DemoURL,
		RepoURL:     input.RepoURL,
		CreatedAt:   existing.CreatedAt,
	}

	err = s.projects.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.projects.Update(ctx, tx, project); err != nil {
			return err
		}
		if err := s.projects.DeleteTechnologies(ctx, tx, id); err != nil {
			return err
		}
		if err := s.projects.DeleteImages(ctx, tx, id); err != nil {
			return err
		}
		if err := s.syncAssociations(ctx, tx, id, input.TechnologyIDs, input.Images); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, mapProjectError(err)
	}

	return project, nil
}

// Delete removes a project by ID. The ON DELETE CASCADE removes associations
// (Req 5.6).
func (s *ProjectService) Delete(ctx context.Context, id string) error {
	if err := s.projects.Delete(ctx, id); err != nil {
		return mapProjectError(err)
	}
	return nil
}

// List returns all projects with their technologies and image references. When
// technologyID is non-empty the result is filtered to projects associated with
// that technology (Req 5.7, 5.9).
func (s *ProjectService) List(ctx context.Context, technologyID string) ([]PublicProject, error) {
	var (
		projects []domain.Project
		err      error
	)
	if strings.TrimSpace(technologyID) != "" {
		projects, err = s.projects.ListByTechnology(ctx, technologyID)
	} else {
		projects, err = s.projects.List(ctx)
	}
	if err != nil {
		return nil, err
	}

	views := make([]PublicProject, 0, len(projects))
	for i := range projects {
		view, err := s.toPublicProject(ctx, &projects[i])
		if err != nil {
			return nil, err
		}
		views = append(views, *view)
	}
	return views, nil
}

// GetBySlug returns a single project detail with technologies and images, or a
// 404 when no project matches the slug (Req 5.8).
func (s *ProjectService) GetBySlug(ctx context.Context, slug string) (*PublicProject, error) {
	project, err := s.projects.GetBySlug(ctx, slug)
	if err != nil {
		return nil, mapProjectError(err)
	}
	return s.toPublicProject(ctx, project)
}

// syncAssociations inserts the technology and image associations for a project
// within the given transaction (Req 5.4, 5.5).
func (s *ProjectService) syncAssociations(ctx context.Context, tx pgx.Tx, projectID string, technologyIDs []string, images []ProjectImageInput) error {
	for _, techID := range technologyIDs {
		if err := s.technologies.AssociateWithProject(ctx, tx, projectID, techID); err != nil {
			return err
		}
	}
	for _, img := range images {
		image := &domain.ProjectImage{
			ProjectID:    projectID,
			AssetID:      img.AssetID,
			DisplayOrder: img.DisplayOrder,
		}
		if err := s.projects.AddImage(ctx, tx, image); err != nil {
			return err
		}
	}
	return nil
}

// toPublicProject loads a project's technologies and images and assembles the
// public response shape (Req 5.7, 5.8).
func (s *ProjectService) toPublicProject(ctx context.Context, p *domain.Project) (*PublicProject, error) {
	techs, err := s.technologies.ListByProjectID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	images, err := s.projects.ListImagesByProjectID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	return &PublicProject{
		ID:           p.ID,
		Title:        p.Title,
		Slug:         p.Slug,
		Description:  p.Description,
		DemoURL:      p.DemoURL,
		RepoURL:      p.RepoURL,
		CreatedAt:    p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		Technologies: techs,
		Images:       images,
	}, nil
}

// validateTechnologyIDs ensures every referenced technology exists, returning a
// 400 validation error otherwise (Req 5.4).
func (s *ProjectService) validateTechnologyIDs(ctx context.Context, ids []string) error {
	for _, id := range ids {
		exists, err := s.technologies.ExistsByID(ctx, id)
		if err != nil {
			return err
		}
		if !exists {
			return render.NewValidationError("technology does not exist: " + id)
		}
	}
	return nil
}

// validateProjectFields enforces the required title and validates any provided
// (non-empty) demo/repo URLs (Req 5.1).
func validateProjectFields(title string, demoURL, repoURL *string) error {
	if strings.TrimSpace(title) == "" {
		return render.NewValidationError("title is required")
	}
	if demoURL != nil && strings.TrimSpace(*demoURL) != "" && !domain.IsValidHTTPURL(*demoURL) {
		return render.NewValidationError("demoUrl must use http or https scheme")
	}
	if repoURL != nil && strings.TrimSpace(*repoURL) != "" && !domain.IsValidHTTPURL(*repoURL) {
		return render.NewValidationError("repoUrl must use http or https scheme")
	}
	return nil
}

// mapProjectError translates repository sentinels into HTTP-aware AppErrors.
func mapProjectError(err error) error {
	switch err {
	case repository.ErrNotFound:
		return render.NewNotFound("project not found")
	case repository.ErrConflict:
		return render.NewConflict("project slug already exists")
	default:
		return err
	}
}
