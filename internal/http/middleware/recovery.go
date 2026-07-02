package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/portfolio/portfolio-api/internal/http/render"
)

// Recovery is HTTP middleware that protects the server from panics raised by
// downstream handlers (Req 17.2).
//
// When a downstream handler panics, Recovery:
//   - converts the panic into a sanitized INTERNAL (500) response via
//     render.Error(w, r, render.NewInternal(cause)) so the response body never
//     exposes the panic value or stack trace,
//   - logs the panic cause together with the full stack trace (runtime/debug)
//     and the request correlation ID only — the stack is never written to the
//     response.
//
// http.ErrAbortHandler is re-panicked per Go convention so the net/http server
// can abort the connection as intended; it is not treated as an error.
//
// Recovery must run AFTER CorrelationID in the middleware chain so the
// correlation ID (and correlation-bound logger) are available for logging.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}

			// Honor the net/http convention: ErrAbortHandler is not a panic to
			// be recovered, it signals the connection should be aborted.
			if rec == http.ErrAbortHandler {
				panic(rec)
			}

			cause := recoverError(rec)

			// Log the cause + stack with the correlation ID only. The stack is
			// captured here and never leaves the logs (Req 17.2, 17.4).
			logger := LoggerFrom(r.Context())
			logger.Error("recovered from panic",
				slog.String("correlationId", render.CorrelationID(r.Context())),
				slog.String("cause", cause.Error()),
				slog.String("stack", string(debug.Stack())),
			)

			// Emit a sanitized INTERNAL 500; render.Error guarantees the cause
			// is not serialized into the response body.
			render.Error(w, r, render.NewInternal(cause))
		}()

		next.ServeHTTP(w, r)
	})
}

// recoverError normalizes a recovered panic value into an error. Existing error
// values are preserved (so the cause chain stays intact for logging); any other
// value is wrapped with %v formatting.
func recoverError(rec any) error {
	if err, ok := rec.(error); ok {
		return err
	}
	return fmt.Errorf("%v", rec)
}
