package attendance

import (
	"encoding/json"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
)

type AttendanceHandler struct {
	service *AttendanceService
}

func NewAttendanceHandler(service *AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{
		service: service,
	}
}

func (h *AttendanceHandler) MarkAttendanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	var input MarkAttendanceInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			"invalid request body",
		)
		return
	}

	err := h.service.MarkAttendance(r.Context(), input)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	response.WriteJSON(w, http.StatusCreated, map[string]string{
		"message": "attendance marked successfully",
	})
}

func (h *AttendanceHandler) GetAttendanceByIDHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := r.PathValue("id")

	attendance, err := h.service.GetAttendanceByID(
		r.Context(),
		id,
	)
	if err != nil {
		response.WriteError(
			w,
			http.StatusNotFound,
			"attendance not found",
		)
		return
	}

	response.WriteJSON(w, http.StatusOK, attendance)
}

func (h *AttendanceHandler) GetAttendanceByClassSubjectDateHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	classID := r.URL.Query().Get("class_id")
	subjectID := r.URL.Query().Get("subject_id")
	date := r.URL.Query().Get("date")

	attendances, err := h.service.GetAttendanceByClassSubjectDate(
		r.Context(),
		classID,
		subjectID,
		date,
	)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	response.WriteJSON(w, http.StatusOK, attendances)
}

func (h *AttendanceHandler) UpdateAttendanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := r.PathValue("id")

	var input UpdateAttendanceInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			"invalid request body",
		)
		return
	}

	err := h.service.UpdateAttendance(
		r.Context(),
		id,
		input,
	)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "attendance updated successfully",
	})
}
