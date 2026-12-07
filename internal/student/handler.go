package student

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/response"
)

type StudentHandler struct {
	service *StudentService
}

func NewStudentHandler(service *StudentService) *StudentHandler {
	return &StudentHandler{
		service: service,
	}
}

func (h *StudentHandler) CreateStudentHandler(w http.ResponseWriter, r *http.Request) {
	var input CreateStudentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	student, err := h.service.CreateStudent(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, student)
}

func (h *StudentHandler) GetMyProfileHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	student, err := h.service.GetStudentByUserID(r.Context(), claims.Subject)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Student profile not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve student profile")
		return
	}

	response.WriteJSON(w, http.StatusOK, student)
}

func (h *StudentHandler) GetStudentByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	student, err := h.service.GetStudentByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Student not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve student")
		return
	}

	response.WriteJSON(w, http.StatusOK, student)
}

func (h *StudentHandler) GetAllStudentsHandler(w http.ResponseWriter, r *http.Request) {
	students, err := h.service.GetAllStudents(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve students")
		return
	}

	response.WriteJSON(w, http.StatusOK, students)
}

func (h *StudentHandler) UpdateStudentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var input UpdateStudentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateStudent(r.Context(), id, input); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Student not found")
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Student updated successfully",
	})
}

func (h *StudentHandler) DeleteStudentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.DeleteStudent(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Student not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to delete student")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Student deleted successfully",
	})
}
