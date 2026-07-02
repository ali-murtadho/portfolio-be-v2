package domain

import "time"

// MediaAsset represents an uploaded file such as a project image, profile
// photo, or CV document. Each asset is addressable by an opaque Reference and
// is retrievable by Visitors via that reference (Req 14.1, 14.6).
type MediaAsset struct {
	ID          string    `db:"id"           json:"id"`
	Reference   string    `db:"reference"    json:"reference"`
	ContentType string    `db:"content_type" json:"contentType"`
	SizeBytes   int64     `db:"size_bytes"   json:"sizeBytes"`
	StoragePath string    `db:"storage_path" json:"-"`
	CreatedAt   time.Time `db:"created_at"   json:"createdAt"`
}
