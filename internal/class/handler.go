package class

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
)

type ClassHandler struct {
	service *ClassService
}

func NewClassHandler(service *ClassService) *ClassHandler {
	return &ClassHandler{
		service: service,
	}
}

func (h *ClassHandler) CreateClassHandler(w http.ResponseWriter, r *http.Request) {

	var input CreateClassInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	class, err := h.service.CreateClass(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, class)
}

func (h *ClassHandler) GetClassByIDHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	class, err := h.service.GetClassByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Class not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve class")
		return
	}

	response.WriteJSON(w, http.StatusOK, class)
}

func (h *ClassHandler) GetAllClassesHandler(w http.ResponseWriter, r *http.Request) {

	classes, err := h.service.GetAllClasses(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve classes")
		return
	}

	response.WriteJSON(w, http.StatusOK, classes)
}

func (h *ClassHandler) UpdateClassHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	var input UpdateClassInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	class, err := h.service.UpdateClass(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Class not found")
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, class)
}

func (h *ClassHandler) DeleteClassHandler(w http.ResponseWriter, r *http.Request) {
	
	id := r.PathValue("id")

	err := h.service.DeleteClass(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Class not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to delete class")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Class deleted successfully",
	})
}
