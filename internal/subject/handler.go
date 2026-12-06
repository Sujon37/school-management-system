
package subject

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
)

type SubjectHandler struct {
	service *SubjectService
}

func NewSubjectHandler(service *SubjectService) *SubjectHandler {
	return &SubjectHandler{
		service: service,
	}
}

func (h *SubjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input CreateSubjectInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	subject, err := h.service.CreateSubject(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, subject)
}

func (h *SubjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	subject, err := h.service.GetSubjectByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "subject not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "failed to get subject")
		return
	}

	response.WriteJSON(w, http.StatusOK, subject)
}

func (h *SubjectHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	subjects, err := h.service.GetAllSubjects(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "failed to get subjects")
		return
	}

	response.WriteJSON(w, http.StatusOK, subjects)
}

func (h *SubjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var input UpdateSubjectInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	subject, err := h.service.UpdateSubject(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "subject not found")
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, subject)
}

func (h *SubjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.service.DeleteSubject(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "subject not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "failed to delete subject")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "subject deleted successfully",
	})
}
