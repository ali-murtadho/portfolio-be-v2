package middleware

import (
	"net/http"
	"strings"
)

// corsAllowMethods is the set of HTTP methods advertised to permitted origins
// via Access-Control-Allow-Methods. It covers the full CRUD surface exposed by
// the Backend_API under /api/v1 plus the OPTIONS preflight method.
const corsAllowMethods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"

// corsAllowHeaders is the set of request headers a permitted origin is allowed
// to send, advertised via Access-Control-Allow-Headers. It includes the JWT
// bearer header (Authorization), the JSON content type, and the correlation-ID
// header propagated by the Frontend_App.
const corsAllowHeaders = "Authorization, Content-Type, X-Correlation-ID"

// CORS returns HTTP middleware that enforces an origin allow-list for
// cross-origin requests from the Frontend_App (Req 1.3, 1.4).
//
// The allow-list is supplied at construction time from runtime configuration
// (cfg.CORSAllowedOrigins, parsed from the CORS_ALLOWED_ORIGINS env var) rather
// than read from a global, so the middleware stays testable and free of
// process-wide state.
//
// Behavior:
//   - When the incoming Origin header exactly matches a configured allowed
//     origin, the response carries the CORS access headers permitting that
//     origin: Access-Control-Allow-Origin (echoing the request origin),
//     Access-Control-Allow-Methods, Access-Control-Allow-Headers,
//     Access-Control-Allow-Credentials, and Vary: Origin (Req 1.3). A Vary:
//     Origin header is always emitted for permitted origins so shared caches do
//     not serve an origin-specific response to a different origin.
//   - An OPTIONS preflight from a permitted origin is answered directly with
//     204 No Content (after the access headers are set) and the downstream
//     handler is not invoked.
//   - When the Origin header is absent or names an origin that is not in the
//     allow-list, NO Access-Control-* headers are emitted and the request simply
//     passes through to the next handler — including OPTIONS requests, which are
//     not short-circuited (Req 1.4).
//
// It is a chi-compatible func(http.Handler) http.Handler. Per the documented
// middleware order (Correlation-ID -> CORS -> Recovery -> Rate-limit -> Auth),
// it runs after CorrelationID and before Recovery.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	// Snapshot the allow-list into a set for O(1) exact-match lookups. Copying
	// here means later mutations of the caller's slice cannot change behavior.
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed[origin] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			// Absent or non-allow-listed origin: emit no CORS headers and pass
			// through untouched, OPTIONS included (Req 1.4).
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			if _, ok := allowed[origin]; !ok {
				next.ServeHTTP(w, r)
				return
			}

			// Permitted origin: emit the CORS access headers (Req 1.3).
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", corsAllowMethods)
			h.Set("Access-Control-Allow-Headers", corsAllowHeaders)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Add("Vary", "Origin")

			// Short-circuit preflight requests from permitted origins: the
			// access headers above are the entire response and there is no body
			// to produce from a downstream handler.
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
