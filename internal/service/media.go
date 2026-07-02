package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"

	"github.com/portfolio/portfolio-api/internal/domain"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// maxUploadBytes is the hard ceiling for any uploaded file: 10 megabytes.
// Uploads exceeding this size are rejected with 413 (Req 14.5).
const maxUploadBytes = 10 * 1024 * 1024

// Accepted field types determine which sniffed content types are allowed for a
// given upload (Req 14.2, 14.3).
const (
	// FieldImage accepts JPEG, PNG, or WebP image uploads (Req 14.2).
	FieldImage = "image"
	// FieldCV accepts PDF document uploads only (Req 14.3).
	FieldCV = "cv"
)

// acceptedContentTypes maps each upload field to the set of content types that
// http.DetectContentType may report for it. Image uploads accept JPEG, PNG, and
// WebP; CV uploads accept PDF only (Req 14.2, 14.3).
var acceptedContentTypes = map[string]map[string]bool{
	FieldImage: {
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	},
	FieldCV: {
		"application/pdf": true,
	},
}

// MediaService encapsulates business logic for the Media_Asset aggregate:
// validating, storing, and retrieving uploaded files (Req 14).
type MediaService struct {
	assets      *repository.MediaRepository
	storagePath string
}

// NewMediaService constructs a MediaService that stores files under
// storagePath. The directory is created on demand at upload time.
func NewMediaService(assets *repository.MediaRepository, storagePath string) *MediaService {
	return &MediaService{assets: assets, storagePath: storagePath}
}

// Upload validates and stores an uploaded file for the given target field,
// returning the persisted MediaAsset with its retrievable reference.
//
// Validation order: the 10 MB ceiling is enforced first regardless of field
// (Req 14.5), then the content type is sniffed from the bytes via
// http.DetectContentType — never trusting any client-supplied header — and
// checked against the accepted set for the field (Req 14.2, 14.3, 14.4).
func (s *MediaService) Upload(ctx context.Context, field, filename string, data []byte) (*domain.MediaAsset, error) {
	// Enforce the 10 MB ceiling first; oversized uploads are rejected (Req 14.5).
	if int64(len(data)) > maxUploadBytes {
		return nil, render.NewPayloadTooLarge("uploaded file exceeds the 10 MB limit")
	}

	accepted, ok := acceptedContentTypes[field]
	if !ok {
		return nil, render.NewValidationError("unsupported upload field")
	}

	// Sniff the content type from the bytes; do not trust the client header
	// (Req 14.2, 14.3, 14.4).
	contentType := detectContentType(data)
	if !accepted[contentType] {
		return nil, render.NewUnsupportedMediaType("content type " + contentType + " is not accepted for this field")
	}

	// Ensure the storage directory exists.
	if err := os.MkdirAll(s.storagePath, 0o755); err != nil {
		return nil, render.NewInternal(err)
	}

	// Generate a unique opaque reference and write the file under storagePath.
	ref, err := newReference()
	if err != nil {
		return nil, render.NewInternal(err)
	}

	storagePath := filepath.Join(s.storagePath, ref)
	if err := os.WriteFile(storagePath, data, 0o644); err != nil {
		return nil, render.NewInternal(err)
	}

	asset := &domain.MediaAsset{
		Reference:   ref,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
		StoragePath: storagePath,
	}
	if err := s.assets.Create(ctx, asset); err != nil {
		// Best-effort cleanup of the orphaned file on persistence failure.
		_ = os.Remove(storagePath)
		return nil, err
	}

	return asset, nil
}

// Get returns the media asset metadata addressed by its reference, including
// the content type and storage path used to stream the file content back to a
// Visitor (Req 14.6). Returns a 404 NOT_FOUND when no asset matches.
func (s *MediaService) Get(ctx context.Context, ref string) (*domain.MediaAsset, error) {
	asset, err := s.assets.GetByReference(ctx, ref)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, render.NewNotFound("media asset not found")
		}
		return nil, err
	}
	return asset, nil
}

// detectContentType sniffs the content type of data using the standard library
// detector. http.DetectContentType inspects the leading bytes and reports
// "image/jpeg", "image/png", "image/webp", or "application/pdf" for the
// supported formats.
func detectContentType(data []byte) string {
	return http.DetectContentType(data)
}

// newReference returns a unique, URL-safe opaque reference for a media asset.
func newReference() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
