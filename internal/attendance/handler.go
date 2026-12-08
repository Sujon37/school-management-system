package attendance

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/middleware"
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
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var input MarkAttendanceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	record, err := h.service.MarkAttendance(r.Context(), claims.Subject, claims.Role, input)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			response.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, ErrAlreadyMarked) {
			response.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, record)
}

func (h *AttendanceHandler) GetAttendanceByIDHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	id := r.PathValue("id")

	record, err := h.service.GetAttendanceByID(r.Context(), claims.Subject, claims.Role, id)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			response.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, ErrNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve attendance")
		return
	}

	response.WriteJSON(w, http.StatusOK, record)
}

func (h *AttendanceHandler) GetAttendanceByClassSubjectDateHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	classID := r.URL.Query().Get("class_id")
	subjectID := r.URL.Query().Get("subject_id")
	date := r.URL.Query().Get("attendance_date")

	attendances, err := h.service.GetAttendanceByClassSubjectDate(
		r.Context(),
		claims.Subject,
		claims.Role,
		classID,
		subjectID,
		date,
	)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			response.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, attendances)
}

func (h *AttendanceHandler) UpdateAttendanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	id := r.PathValue("id")

	var input UpdateAttendanceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.service.UpdateAttendance(r.Context(), claims.Subject, claims.Role, id, input)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			response.WriteError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, ErrNotFound) {
			response.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "attendance updated successfully",
	})
}
