package handlers

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/service"
)

// maxUploadBytes is the hard ceiling on the request body for an upload. It
// matches the service-level 10 MB limit so oversized bodies are rejected with
// 413 before being buffered (Req 14.5).
const maxUploadBytes = 10 * 1024 * 1024

// MediaHandler handles media upload and retrieval endpoints (Req 14.1–14.6).
type MediaHandler struct {
	svc     *service.MediaService
	baseURL string
}

// NewMediaHandler constructs a MediaHandler. baseURL is the public base URL used
// to build a retrievable reference URL in the upload response.
func NewMediaHandler(svc *service.MediaService, baseURL string) *MediaHandler {
	return &MediaHandler{svc: svc, baseURL: baseURL}
}

// uploadResponse is the wire shape returned on a successful upload (Req 14.1).
type uploadResponse struct {
	Reference   string `json:"reference"`
	URL         string `json:"url"`
	ContentType string `json:"contentType"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// Upload handles POST /admin/media. It parses the multipart form, reads the
// file bytes, and delegates type/size validation to the service. The optional
// "field" form value selects the accepted content-type set (default "image").
// Returns 201 with a retrievable reference on success (Req 14.1, 14.4, 14.5).
func (h *MediaHandler) Upload(w http.ResponseWriter, r *http.Request) {
	// Bound the request body so oversized uploads map to 413 (Req 14.5).
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)

	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			render.Error(w, r, render.NewPayloadTooLarge("uploaded file exceeds the 10 MB limit"))
			return
		}
		render.Error(w, r, render.NewValidationError("invalid multipart form"))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		render.Error(w, r, render.NewValidationError("file field is required"))
		return
	}
	defer file.Close()

	field := strings.TrimSpace(r.FormValue("field"))
	if field == "" {
		field = service.FieldImage
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, file); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			render.Error(w, r, render.NewPayloadTooLarge("uploaded file exceeds the 10 MB limit"))
			return
		}
		render.Error(w, r, render.NewInternal(err))
		return
	}

	filename := ""
	if header != nil {
		filename = header.Filename
	}

	asset, err := h.svc.Upload(r.Context(), field, filename, buf.Bytes())
	if err != nil {
		render.Error(w, r, err)
		return
	}

	render.JSONWithRequest(w, r, http.StatusCreated, uploadResponse{
		Reference:   asset.Reference,
		URL:         h.referenceURL(asset.Reference),
		ContentType: asset.ContentType,
		SizeBytes:   asset.SizeBytes,
	})
}

// Get handles GET /media/{ref}. It looks up the asset by reference, sets the
// stored Content-Type, and streams the file content back to the Visitor
// (Req 14.6). Returns a JSON 404 envelope when the reference is unknown.
func (h *MediaHandler) Get(w http.ResponseWriter, r *http.Request) {
	ref := chi.URLParam(r, "ref")
	if ref == "" {
		render.Error(w, r, render.NewValidationError("reference is required"))
		return
	}

	asset, err := h.svc.Get(r.Context(), ref)
	if err != nil {
		render.Error(w, r, err)
		return
	}

	f, err := os.Open(asset.StoragePath)
	if err != nil {
		render.Error(w, r, render.NewNotFound("media asset not found"))
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		render.Error(w, r, render.NewInternal(err))
		return
	}

	w.Header().Set("Content-Type", asset.ContentType)
	http.ServeContent(w, r, asset.Reference, info.ModTime(), f)
}

// referenceURL builds the public retrievable URL for a stored reference,
// joining the configured base URL with the media path.
func (h *MediaHandler) referenceURL(ref string) string {
	base := strings.TrimRight(h.baseURL, "/")
	if base == "" {
		return "/api/v1/media/" + ref
	}
	return base + "/" + ref
}
