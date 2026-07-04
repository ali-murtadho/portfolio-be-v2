package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/portfolio/portfolio-api/internal/auth"
    "github.com/portfolio/portfolio-api/internal/domain"
    "github.com/portfolio/portfolio-api/internal/http/render"
    "github.com/portfolio/portfolio-api/internal/repository"
)

// UserHandler handles user management endpoints.
type UserHandler struct {
    users *repository.UserRepository
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(users *repository.UserRepository) *UserHandler {
    return &UserHandler{users: users}
}

type createUserRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Create handles POST /users. It hashes the supplied password and inserts a
// new user row. Returns 201 on success.
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var input createUserRequest
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        render.Error(w, r, render.NewValidationError("invalid request body"))
        return
    }
    if input.Email == "" || input.Password == "" {
        render.Error(w, r, render.NewValidationError("email and password are required"))
        return
    }

    hash, err := auth.HashPassword(input.Password)
    if err != nil {
        render.Error(w, r, render.NewInternal(err))
        return
    }

    user := &domain.User{
        Email:        input.Email,
        PasswordHash: hash,
    }

    if err := h.users.Create(r.Context(), user); err != nil {
        render.Error(w, r, err)
        return
    }

    // Return the created user's ID and email (do not expose password hash).
    render.JSONWithRequest(w, r, http.StatusCreated, map[string]any{"id": user.ID, "email": user.Email})
}
