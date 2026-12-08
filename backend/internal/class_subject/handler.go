package class_subject

import (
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
		if errors.Is(err, ErrClassNotFound) ||
			errors.Is(err, ErrSubjectNotFound) ||
			errors.Is(err, ErrTeacherNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, ErrAlreadyAssigned) {
			response.WriteError(w, http.StatusConflict, err.Error())
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, assignment)
}

func (h *ClassSubjectHandler) GetAllAssignmentsHandler(w http.ResponseWriter, r *http.Request) {
	assignments, err := h.service.GetAllAssignments(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve class-subject assignments")
		return
	}

	response.WriteJSON(w, http.StatusOK, assignments)
}

func (h *ClassSubjectHandler) AssignTeacherHandler(w http.ResponseWriter, r *http.Request) {
	classID := r.PathValue("classID")
	subjectID := r.PathValue("subjectID")

	var input AssignTeacherInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err := h.service.AssignTeacher(r.Context(), classID, subjectID, input)
	if err != nil {
		if errors.Is(err, ErrTeacherNotFound) || errors.Is(err, ErrAssignmentNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Teacher assignment updated successfully",
	})
}

func (h *ClassSubjectHandler) GetSubjectsByClassIDHandler(w http.ResponseWriter, r *http.Request) {
	classID := r.PathValue("id")

	subjects, err := h.service.GetSubjectsByClassID(r.Context(), classID)
	if err != nil {
		if errors.Is(err, ErrClassNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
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
		if errors.Is(err, ErrSubjectNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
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
		if errors.Is(err, ErrAssignmentNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to remove subject")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Subject removed from class successfully",
	})
}
