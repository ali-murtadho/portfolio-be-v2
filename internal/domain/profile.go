package domain

import "time"

// Profile represents the single-row personal summary of the Admin (Req 3.1).
// The photo and CV references point to media_assets; they are nullable.
type Profile struct {
	ID           string    `db:"id"            json:"id"`
	FullName     string    `db:"full_name"     json:"fullName"`
	Headline     *string   `db:"headline"      json:"headline"`
	Bio          *string   `db:"bio"           json:"bio"`
	PhotoAssetID *string   `db:"photo_asset_id" json:"photoAssetId,omitempty"`
	CVAssetID    *string   `db:"cv_asset_id"   json:"cvAssetId,omitempty"`
	UpdatedAt    time.Time `db:"updated_at"    json:"updatedAt"`
}

// SocialLink represents an external URL associated with the profile (e.g.
// GitHub, LinkedIn). Links are displayed in display_order (Req 4.4).
type SocialLink struct {
	ID           string `db:"id"            json:"id"`
	ProfileID    string `db:"profile_id"    json:"profileId"`
	Label        string `db:"label"         json:"label"`
	URL          string `db:"url"           json:"url"`
	DisplayOrder int    `db:"display_order" json:"displayOrder"`
}
