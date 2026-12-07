package marks

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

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

func (h *MarkHandler) CreateMarkHandler(w http.ResponseWriter, r *http.Request) {
	var input CreateMarkInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	mark, err := h.service.CreateMark(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, mark)
}

func (h *MarkHandler) GetMarkByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))

	mark, err := h.service.GetMarkByID(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, mark)
}

func (h *MarkHandler) GetMarksByExamHandler(w http.ResponseWriter, r *http.Request) {
	examID := strings.TrimSpace(r.PathValue("examID"))

	marks, err := h.service.GetMarksByExam(r.Context(), examID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, marks)
}

func (h *MarkHandler) UpdateMarkHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))

	var input UpdateMarkInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.service.UpdateMark(r.Context(), id, input.MarksObtained)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "mark updated successfully",
	})
}

func (h *MarkHandler) DeleteMarkHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))

	err := h.service.DeleteMark(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "mark deleted successfully",
	})
}

var _ = errors.Is
