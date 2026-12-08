package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
	"github.com/Sujon37/school-management-system/internal/user"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	userService *user.UserService
	validate    *validator.Validate
}

func NewUserHandler(userService *user.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validate:    validator.New(),
	}
}

type createUserRequest struct {
	Name     string `json:"name" validate:"required,min=2"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role" validate:"required,oneof=teacher student"`
}

type updateUserStatusRequest struct {
	IsActive *bool `json:"is_active"`
}

func (h *UserHandler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request fields")
		return
	}

	input := user.CreateUserInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	}

	createdUser, err := h.userService.CreateUser(r.Context(), input)
	if err != nil {
		if errors.Is(err, user.ErrEmailExists) {
			response.WriteError(w, http.StatusConflict, err.Error())
			return
		}

		if errors.Is(err, user.ErrInvalidRole) || errors.Is(err, user.ErrInvalidInput) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	response.WriteJSON(w, http.StatusCreated, createdUser)
}

func (h *UserHandler) GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAllUsers(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve users")
		return
	}

	response.WriteJSON(w, http.StatusOK, users)
}

func (h *UserHandler) GetUserByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	foundUser, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "user not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	response.WriteJSON(w, http.StatusOK, foundUser)
}

func (h *UserHandler) UpdateUserStatusHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateUserStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.IsActive == nil {
		response.WriteError(w, http.StatusBadRequest, "is_active is required")
		return
	}

	err := h.userService.UpdateUserStatus(r.Context(), id, *req.IsActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "user not found")
			return
		}
		if errors.Is(err, user.ErrCannotDeactivateAdmin) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "failed to update user status")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "user status updated successfully",
	})
}
