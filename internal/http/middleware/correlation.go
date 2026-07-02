package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"

	"github.com/portfolio/portfolio-api/internal/http/render"
)

// correlationHeader is the request/response header that carries the request
// correlation identifier. An incoming value is honored so the ID can be
// propagated across service hops; otherwise a fresh one is generated (Req 17.4).
const correlationHeader = "X-Correlation-ID"

// loggerContextKey is the context key under which a correlation-bound
// *slog.Logger is stored. It is unexported and typed to avoid collisions with
// keys defined in other packages.
type loggerContextKey struct{}

// defaultLogger is used when no logger has been bound to the request context.
// It writes structured records (with timestamps, included by slog by default)
// to stderr so errors are always observable (Req 17.4).
var defaultLogger = slog.New(slog.NewTextHandler(os.Stderr, nil))

// WithLogger returns a copy of ctx carrying the given *slog.Logger so downstream
// handlers and middleware can log with the request's bound attributes (such as
// the correlation ID).
func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerContextKey{}, logger)
}

// LoggerFrom returns the *slog.Logger bound to ctx, or the package default
// logger if none has been set. It never returns nil.
func LoggerFrom(ctx context.Context) *slog.Logger {
	if ctx != nil {
		if logger, ok := ctx.Value(loggerContextKey{}).(*slog.Logger); ok && logger != nil {
			return logger
		}
	}
	return defaultLogger
}

// CorrelationID is HTTP middleware that establishes a request correlation
// identifier and a correlation-bound structured logger (Req 17.4).
//
// It honors an incoming, non-empty X-Correlation-ID request header; when none
// is present it generates a new UUIDv4. The resolved ID is:
//   - stored on the request context via render.WithCorrelationID so render.Error
//     can attach it to every error envelope,
//   - bound onto a *slog.Logger (as the "correlationId" attribute) stored on the
//     context via WithLogger so errors can be logged with a timestamp + the
//     correlation ID,
//   - echoed back to the client on the X-Correlation-ID response header.
//
// It is a chi-compatible func(http.Handler) http.Handler and should run before
// Recovery so the correlation ID is available for panic logging.
func CorrelationID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(correlationHeader)
		if id == "" {
			id = newUUIDv4()
		}

		// Echo the correlation ID so clients (and downstream services) can
		// correlate the response with their logs.
		w.Header().Set(correlationHeader, id)

		ctx := render.WithCorrelationID(r.Context(), id)
		logger := LoggerFrom(ctx).With(slog.String("correlationId", id))
		ctx = WithLogger(ctx, logger)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// newUUIDv4 returns a random RFC 4122 version-4 UUID string. It is implemented
// with crypto/rand to avoid introducing a third-party UUID dependency. On the
// (practically impossible) event that the system CSPRNG fails, it falls back to
// a non-conforming but still-unique-enough hex string rather than panicking, so
// request handling is never interrupted by ID generation.
func newUUIDv4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000-0000-4000-8000-" + hex.EncodeToString(b[10:])
	}

	// Set the version (4) and variant (RFC 4122) bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	var buf [36]byte
	hex.Encode(buf[0:8], b[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], b[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], b[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], b[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], b[10:16])

	return string(buf[:])
}
