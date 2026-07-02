package render

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSON_WritesPayloadAndStatus(t *testing.T) {
	rec := httptest.NewRecorder()

	JSON(rec, http.StatusCreated, map[string]string{"id": "abc"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q, want application/json", got)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body["id"] != "abc" {
		t.Fatalf("body = %v, want id=abc", body)
	}
}

func TestJSON_NilPayloadWritesNoBody(t *testing.T) {
	rec := httptest.NewRecorder()

	JSON(rec, http.StatusNoContent, nil)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", rec.Body.String())
	}
}

// decodeEnvelope decodes a recorded error envelope for assertions.
func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) errorEnvelope {
	t.Helper()
	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal envelope: %v (body=%q)", err, rec.Body.String())
	}
	return env
}

func TestError_StatusMappingPerCode(t *testing.T) {
	cases := []struct {
		err  *AppError
		code Code
		want int
	}{
		{NewValidationError("bad"), CodeValidation, http.StatusBadRequest},
		{NewUnauthorized("nope"), CodeUnauthorized, http.StatusUnauthorized},
		{NewNotFound("gone"), CodeNotFound, http.StatusNotFound},
		{NewConflict("dup"), CodeConflict, http.StatusConflict},
		{NewUnsupportedMediaType("type"), CodeUnsupportedMedia, http.StatusUnsupportedMediaType},
		{NewPayloadTooLarge("big"), CodePayloadTooLarge, http.StatusRequestEntityTooLarge},
		{NewRateLimited("slow"), CodeRateLimited, http.StatusTooManyRequests},
		{NewInternal(errors.New("boom")), CodeInternal, http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(string(tc.code), func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)

			Error(rec, req, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("content-type = %q, want application/json", got)
			}
			env := decodeEnvelope(t, rec)
			if env.Error.Code != tc.code {
				t.Fatalf("envelope code = %q, want %q", env.Error.Code, tc.code)
			}
		})
	}
}

func TestError_AttachesCorrelationID(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(WithCorrelationID(req.Context(), "corr-123"))

	Error(rec, req, NewValidationError("full_name is required"))

	env := decodeEnvelope(t, rec)
	if env.Error.CorrelationID != "corr-123" {
		t.Fatalf("correlationId = %q, want corr-123", env.Error.CorrelationID)
	}
	if env.Error.Message != "full_name is required" {
		t.Fatalf("message = %q, want full_name is required", env.Error.Message)
	}
}

func TestError_MissingCorrelationIDIsEmpty(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	Error(rec, req, NewNotFound("missing"))

	env := decodeEnvelope(t, rec)
	if env.Error.CorrelationID != "" {
		t.Fatalf("correlationId = %q, want empty", env.Error.CorrelationID)
	}
}

func TestError_InternalSanitizesCause(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	secret := "db password leaked in cause"

	Error(rec, req, NewInternal(errors.New(secret)))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("response body leaked cause: %q", rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env.Error.Message != genericInternalMessage {
		t.Fatalf("message = %q, want %q", env.Error.Message, genericInternalMessage)
	}
}

func TestError_NonAppErrorTreatedAsInternal(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	Error(rec, req, errors.New("raw failure detail"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "raw failure detail") {
		t.Fatalf("response body leaked raw error: %q", rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env.Error.Code != CodeInternal {
		t.Fatalf("code = %q, want INTERNAL", env.Error.Code)
	}
}

func TestError_WrappedAppErrorIsResolved(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	base := NewConflict("slug exists")
	chain := errors.Join(errors.New("context"), base)

	Error(rec, req, chain)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	env := decodeEnvelope(t, rec)
	if env.Error.Code != CodeConflict {
		t.Fatalf("code = %q, want CONFLICT", env.Error.Code)
	}
}

func TestAppError_UnwrapExposesCause(t *testing.T) {
	cause := errors.New("root cause")
	appErr := NewInternal(cause)

	if !errors.Is(appErr, cause) {
		t.Fatalf("errors.Is did not find cause through Unwrap")
	}

	var target *AppError
	if !errors.As(NewValidationError("x"), &target) {
		t.Fatalf("errors.As did not resolve *AppError")
	}
}
