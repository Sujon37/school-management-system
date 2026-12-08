package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/auth"
	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/response"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	authService *auth.AuthService
	jwtSecret   string
	validate    *validator.Validate
}

func NewAuthHandler(authService *auth.AuthService, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		jwtSecret:   jwtSecret,
		validate:    validator.New(),
	}
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid email or password format")
		return
	}

	user, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) ||
			errors.Is(err, auth.ErrInactiveAccount) {
			response.WriteError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	token, err := auth.GenerateToken(user, h.jwtSecret)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "could not generate token")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]any{
		"status":     "success",
		"token":      token,
		"token_type": "Bearer",
		"user":       user,
	})
}

func (h *AuthHandler) MeHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	user, err := h.authService.GetUserByID(r.Context(), claims.Subject)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "user not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	response.WriteJSON(w, http.StatusOK, user)
}
