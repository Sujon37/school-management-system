package exam

import (
	"encoding/json"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
)

type ExamHandler struct {
	service *ExamService
}

func NewExamHandler(service *ExamService) *ExamHandler {
	return &ExamHandler{
		service: service,
	}
}

func (h *ExamHandler) CreateExamHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input CreateExamInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	exam, err := h.service.CreateExam(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, exam)
}

func (h *ExamHandler) GetExamByIDHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	exam, err := h.service.GetExamByID(r.Context(), id)
	if err != nil {
		response.WriteError(w, http.StatusNotFound, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, exam)
}

func (h *ExamHandler) GetExamsByClassHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	classID := r.PathValue("classID")

	exams, err := h.service.GetExamsByClass(r.Context(), classID)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, exams)
}

func (h *ExamHandler) GetAllExamsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	exams, err := h.service.GetAllExams(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve exams")
		return
	}

	response.WriteJSON(w, http.StatusOK, exams)
}

func (h *ExamHandler) UpdateExamHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	var input UpdateExamInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	exam, err := h.service.UpdateExam(r.Context(), id, input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, exam)
}

func (h *ExamHandler) DeleteExamHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	err := h.service.DeleteExam(r.Context(), id)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "exam deleted successfully",
	})
}
