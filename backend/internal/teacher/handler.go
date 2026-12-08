package teacher

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/response"
)

type TeacherHandler struct {
	service *TeacherService
}

func NewTeacherHandler(service *TeacherService) *TeacherHandler {
	return &TeacherHandler{
		service: service,
	}
}

func (h *TeacherHandler) CreateTeacherHandler(w http.ResponseWriter, r *http.Request) {
	var input CreateTeacherInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	teacher, err := h.service.CreateTeacher(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, teacher)
}

func (h *TeacherHandler) GetMyProfileHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	teacher, err := h.service.GetTeacherByUserID(r.Context(), claims.Subject)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Teacher profile not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve teacher profile")
		return
	}

	response.WriteJSON(w, http.StatusOK, teacher)
}

func (h *TeacherHandler) GetTeacherByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	teacher, err := h.service.GetTeacherByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Teacher not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve teacher")
		return
	}

	response.WriteJSON(w, http.StatusOK, teacher)
}

func (h *TeacherHandler) GetAllTeachersHandler(w http.ResponseWriter, r *http.Request) {
	teachers, err := h.service.GetAllTeachers(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve teachers")
		return
	}

	response.WriteJSON(w, http.StatusOK, teachers)
}

func (h *TeacherHandler) UpdateTeacherHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var input UpdateTeacherInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateTeacher(r.Context(), id, input); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Teacher not found")
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Teacher updated successfully",
	})
}

func (h *TeacherHandler) DeleteTeacherHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.DeleteTeacher(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Teacher not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to delete teacher")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Teacher deleted successfully",
	})
}
