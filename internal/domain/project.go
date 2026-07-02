package domain

import "time"

// Project represents a portfolio project with an admin-managed title,
// description, and optional demo/repository URLs. Each Project carries a unique
// URL-safe slug generated from its title (Req 5.1, 5.2). The description,
// demoURL, and repoURL columns are nullable.
type Project struct {
	ID          string    `db:"id"          json:"id"`
	Title       string    `db:"title"       json:"title"`
	Slug        string    `db:"slug"        json:"slug"`
	Description *string   `db:"description" json:"description"`
	DemoURL     *string   `db:"demo_url"    json:"demoUrl"`
	RepoURL     *string   `db:"repo_url"    json:"repoUrl"`
	CreatedAt   time.Time `db:"created_at"  json:"createdAt"`
}

// ProjectImage references a media asset attached to a Project, ordered by
// display_order for presentation. Images are persisted in the project_images
// join table (Req 5.5).
type ProjectImage struct {
	ID           string `db:"id"            json:"id"`
	ProjectID    string `db:"project_id"    json:"projectId"`
	AssetID      string `db:"asset_id"      json:"assetId"`
	DisplayOrder int    `db:"display_order" json:"displayOrder"`
}
