package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/portfolio/portfolio-api/internal/http/render"
)

// errorEnvelope mirrors the wire shape produced by render.Error so tests can
// assert on the sanitized body without exporting the render internals.
type errorEnvelope struct {
	Error struct {
		Code          string `json:"code"`
		Message       string `json:"message"`
		CorrelationID string `json:"correlationId"`
	} `json:"error"`
}

func TestCorrelationID_HonorsIncomingHeader(t *testing.T) {
	const incoming = "incoming-correlation-id"

	var seenInContext string
	handler := CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenInContext = render.CorrelationID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Correlation-ID", incoming)

	handler.ServeHTTP(rec, req)

	if seenInContext != incoming {
		t.Fatalf("context correlation ID = %q, want %q", seenInContext, incoming)
	}
	if got := rec.Header().Get("X-Correlation-ID"); got != incoming {
		t.Fatalf("response header = %q, want %q", got, incoming)
	}
}

func TestCorrelationID_GeneratesWhenAbsent(t *testing.T) {
	var seenInContext string
	handler := CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenInContext = render.CorrelationID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	handler.ServeHTTP(rec, req)

	if seenInContext == "" {
		t.Fatal("expected a generated correlation ID in context, got empty string")
	}
	echoed := rec.Header().Get("X-Correlation-ID")
	if echoed == "" {
		t.Fatal("expected a generated correlation ID echoed in response header, got empty string")
	}
	if echoed != seenInContext {
		t.Fatalf("echoed header %q != context value %q", echoed, seenInContext)
	}
	// Generated IDs are UUIDv4 strings: 36 chars, hyphen-separated.
	if len(echoed) != 36 || strings.Count(echoed, "-") != 4 {
		t.Fatalf("generated ID %q is not UUIDv4-shaped", echoed)
	}
}

func TestCorrelationID_BindsLoggerWithID(t *testing.T) {
	handler := CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if LoggerFrom(r.Context()) == nil {
			t.Error("expected a non-nil logger bound to the context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(rec, req)
}

func TestRecovery_PanicBecomesSanitized500(t *testing.T) {
	const secret = "panic exposed db credentials"

	chain := CorrelationID(Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(errors.New(secret))
	})))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	chain.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q, want application/json", got)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("response body leaked panic cause: %q", rec.Body.String())
	}

	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal envelope: %v (body=%q)", err, rec.Body.String())
	}
	if env.Error.Code != string(render.CodeInternal) {
		t.Fatalf("code = %q, want %q", env.Error.Code, render.CodeInternal)
	}
	if env.Error.CorrelationID == "" {
		t.Fatal("expected correlation ID in sanitized 500 envelope")
	}
}

func TestRecovery_RepanicsAbortHandler(t *testing.T) {
	handler := Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	defer func() {
		if rec := recover(); rec != http.ErrAbortHandler {
			t.Fatalf("recovered = %v, want http.ErrAbortHandler re-panicked", rec)
		}
	}()

	handler.ServeHTTP(rec, req)
	t.Fatal("expected Recovery to re-panic http.ErrAbortHandler")
}

func TestRecovery_NoPanicPassesThrough(t *testing.T) {
	handler := Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		render.JSON(w, http.StatusOK, map[string]string{"ok": "true"})
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
