package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/portfolio/portfolio-api/internal/auth"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/repository"
)

// AuthHandler handles authentication endpoints: login and token refresh.
type AuthHandler struct {
	users  *repository.UserRepository
	jwt    *auth.JWTService
}

// NewAuthHandler constructs an AuthHandler with the required dependencies.
func NewAuthHandler(users *repository.UserRepository, jwt *auth.JWTService) *AuthHandler {
	return &AuthHandler{
		users: users,
		jwt:   jwt,
	}
}

// loginRequest is the expected JSON body for POST /auth/login.
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// tokenResponse is the JSON body returned on successful authentication.
type tokenResponse struct {
	Token string `json:"token"`
}

// Login handles POST /auth/login. It verifies the admin's email and password,
// returning a signed JWT on success or 401 on failure (Req 2.1, 2.2).
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Error(w, r, render.NewValidationError("invalid request body"))
		return
	}

	if req.Email == "" || req.Password == "" {
		render.Error(w, r, render.NewUnauthorized("invalid credentials"))
		return
	}

	user, err := h.users.FindByEmail(r.Context(), req.Email)
	if err != nil {
		// Whether not found or a DB error, respond with a generic 401 to avoid
		// leaking information about which emails are registered.
		render.Error(w, r, render.NewUnauthorized("invalid credentials"))
		return
	}

	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		render.Error(w, r, render.NewUnauthorized("invalid credentials"))
		return
	}

	token, err := h.jwt.IssueToken(user.ID)
	if err != nil {
		render.Error(w, r, render.NewInternal(err))
		return
	}

	render.JSONWithRequest(w, r, http.StatusOK, tokenResponse{Token: token})
}

// Refresh handles POST /auth/refresh. It extracts the Bearer token from the
// Authorization header, verifies it, and issues a new token with a renewed
// expiry (Req 2.7).
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	tokenString := extractBearerToken(r)
	if tokenString == "" {
		render.Error(w, r, render.NewUnauthorized("missing or malformed authorization header"))
		return
	}

	newToken, err := h.jwt.Refresh(tokenString)
	if err != nil {
		render.Error(w, r, render.NewUnauthorized("invalid or expired token"))
		return
	}

	render.JSONWithRequest(w, r, http.StatusOK, tokenResponse{Token: newToken})
}

// extractBearerToken pulls the token value from an "Authorization: Bearer <token>"
// header. It returns an empty string if the header is missing or malformed.
func extractBearerToken(r *http.Request) string {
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
