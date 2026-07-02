package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/portfolio/portfolio-api/internal/auth"
	"github.com/portfolio/portfolio-api/internal/http/render"
)

// adminClaimsKey is the context key under which verified JWT claims are stored.
type adminClaimsKey struct{}

// JWTAuth returns chi-compatible middleware that validates the Bearer token in
// the Authorization header using the provided JWTService (Req 2.5, 2.6, 2.8).
//
// On success the verified Claims are stored in the request context (accessible
// via AdminClaimsFrom). On failure the middleware responds with 401 and does
// not call next.
func JWTAuth(jwtService *auth.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractBearer(r)
			if tokenString == "" {
				render.Error(w, r, render.NewUnauthorized("missing or malformed authorization header"))
				return
			}

			claims, err := jwtService.VerifyToken(tokenString)
			if err != nil {
				render.Error(w, r, render.NewUnauthorized("invalid or expired token"))
				return
			}

			ctx := context.WithValue(r.Context(), adminClaimsKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AdminClaimsFrom retrieves the verified JWT claims from the request context.
// It returns nil if no claims are present (i.e., the request did not pass
// through the JWTAuth middleware).
func AdminClaimsFrom(ctx context.Context) *auth.Claims {
	if ctx == nil {
		return nil
	}
	claims, _ := ctx.Value(adminClaimsKey{}).(*auth.Claims)
	return claims
}

// extractBearer pulls the token from an "Authorization: Bearer <token>" header.
func extractBearer(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
