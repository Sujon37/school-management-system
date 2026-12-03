package student

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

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

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	student, err := h.service.CreateStudent(r.Context(), input)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	response.WriteJSON(w, http.StatusCreated, student)
}

func (h *StudentHandler) GetStudentByIDHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	student, err := h.service.GetStudentByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(
				w,
				http.StatusNotFound,
				"Student not found",
			)
			return
		}

		response.WriteError(
			w,
			http.StatusInternalServerError,
			"Failed to retrieve student",
		)
		return
	}

	response.WriteJSON(w, http.StatusOK, student)
}

func (h *StudentHandler) GetAllStudentsHandler(w http.ResponseWriter, r *http.Request) {

	students, err := h.service.GetAllStudents(r.Context())
	if err != nil {
		response.WriteError(
			w,
			http.StatusInternalServerError,
			"Failed to retrieve students",
		)
		return
	}

	response.WriteJSON(w, http.StatusOK, students)
}

func (h *StudentHandler) UpdateStudentHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	var input UpdateStudentInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	err = h.service.UpdateStudent(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(
				w,
				http.StatusNotFound,
				"Student not found",
			)
			return
		}

		response.WriteError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "Student updated successfully",
		},
	)
}

func (h *StudentHandler) DeleteStudentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.service.DeleteStudent(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(
				w,
				http.StatusNotFound,
				"Student not found",
			)
			return
		}

		response.WriteError(
			w,
			http.StatusInternalServerError,
			"Failed to delete student",
		)
		return
	}

	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "Student deleted successfully",
		},
	)
}
