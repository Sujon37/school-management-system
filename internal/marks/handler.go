package marks

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/response"
)

type MarkHandler struct {
	service *MarkService
}

func NewMarkHandler(service *MarkService) *MarkHandler {
	return &MarkHandler{
		service: service,
	}
}

func writeServiceError(w http.ResponseWriter, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrForbidden):
		response.WriteError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrMarkNotFound),
		errors.Is(err, ErrExamNotFound),
		errors.Is(err, ErrStudentNotFound),
		errors.Is(err, ErrSectionNotFound):
		response.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrAlreadyExists):
		response.WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrInvalidInput):
		response.WriteError(w, http.StatusBadRequest, err.Error())
	default:
		response.WriteError(w, http.StatusInternalServerError, fallbackMessage)
	}
}

func (h *MarkHandler) CreateMarkHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var input CreateMarkInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	mark, err := h.service.CreateMark(r.Context(), claims.Subject, claims.Role, input)
	if err != nil {
		writeServiceError(w, err, "failed to create mark")
		return
	}

	response.WriteJSON(w, http.StatusCreated, mark)
}

func (h *MarkHandler) GetMarkByIDHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))

	mark, err := h.service.GetMarkByID(r.Context(), claims.Subject, claims.Role, id)
	if err != nil {
		writeServiceError(w, err, "failed to retrieve mark")
		return
	}

	response.WriteJSON(w, http.StatusOK, mark)
}

func (h *MarkHandler) GetMarksByExamHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	examID := strings.TrimSpace(r.PathValue("examID"))

	marks, err := h.service.GetMarksByExam(r.Context(), claims.Subject, claims.Role, examID)
	if err != nil {
		writeServiceError(w, err, "failed to retrieve marks")
		return
	}

	response.WriteJSON(w, http.StatusOK, marks)
}

func (h *MarkHandler) UpdateMarkHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))

	var input UpdateMarkInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.service.UpdateMark(r.Context(), claims.Subject, claims.Role, id, input.MarksObtained); err != nil {
		writeServiceError(w, err, "failed to update mark")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "mark updated successfully",
	})
}

func (h *MarkHandler) DeleteMarkHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))

	if err := h.service.DeleteMark(r.Context(), id); err != nil {
		writeServiceError(w, err, "failed to delete mark")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "mark deleted successfully",
	})
}