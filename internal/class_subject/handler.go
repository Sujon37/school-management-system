package class_subject

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
)

type ClassSubjectHandler struct {
	service *ClassSubjectService
}

func NewClassSubjectHandler(service *ClassSubjectService) *ClassSubjectHandler {
	return &ClassSubjectHandler{
		service: service,
	}
}

func (h *ClassSubjectHandler) AssignSubjectHandler(w http.ResponseWriter, r *http.Request) {
	var input AssignSubjectInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	assignment, err := h.service.AssignSubject(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Class or subject not found")
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, assignment)
}

func (h *ClassSubjectHandler) GetSubjectsByClassIDHandler(w http.ResponseWriter, r *http.Request) {
	classID := r.PathValue("id")

	subjects, err := h.service.GetSubjectsByClassID(r.Context(), classID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Class not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve subjects")
		return
	}

	response.WriteJSON(w, http.StatusOK, subjects)
}

func (h *ClassSubjectHandler) GetClassesBySubjectIDHandler(w http.ResponseWriter, r *http.Request) {
	subjectID := r.PathValue("id")

	classes, err := h.service.GetClassesBySubjectID(r.Context(), subjectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Subject not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve classes")
		return
	}

	response.WriteJSON(w, http.StatusOK, classes)
}

func (h *ClassSubjectHandler) RemoveSubjectHandler(w http.ResponseWriter, r *http.Request) {
	classID := r.PathValue("classID")
	subjectID := r.PathValue("subjectID")

	err := h.service.RemoveSubject(r.Context(), classID, subjectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Subject assignment not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to remove subject")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Subject removed from class successfully",
	})
}
