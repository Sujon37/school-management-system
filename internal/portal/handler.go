package portal

import (
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/response"
)

type PortalHandler struct {
	service *PortalService
}

func NewPortalHandler(service *PortalService) *PortalHandler {
	return &PortalHandler{
		service: service,
	}
}

func writePortalError(w http.ResponseWriter, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrProfileNotFound):
		response.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrForbidden):
		response.WriteError(w, http.StatusForbidden, err.Error())
	default:
		response.WriteError(w, http.StatusInternalServerError, fallbackMessage)
	}
}

// --- Student Portal ---

func (h *PortalHandler) GetStudentSubjectsHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	subjects, err := h.service.GetStudentSubjects(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve student subjects")
		return
	}

	response.WriteJSON(w, http.StatusOK, subjects)
}

func (h *PortalHandler) GetStudentAttendanceHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	data, err := h.service.GetStudentAttendance(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve student attendance")
		return
	}

	response.WriteJSON(w, http.StatusOK, data)
}

func (h *PortalHandler) GetStudentExamsHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	exams, err := h.service.GetStudentExams(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve student exams")
		return
	}

	response.WriteJSON(w, http.StatusOK, exams)
}

func (h *PortalHandler) GetStudentMarksHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	data, err := h.service.GetStudentMarks(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve student marks")
		return
	}

	response.WriteJSON(w, http.StatusOK, data)
}

// --- Teacher Portal ---

func (h *PortalHandler) GetTeacherAssignmentsHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	assignments, err := h.service.GetTeacherAssignments(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve teacher assignments")
		return
	}

	response.WriteJSON(w, http.StatusOK, assignments)
}

func (h *PortalHandler) GetTeacherClassStudentsHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	classID := r.PathValue("classID")

	students, err := h.service.GetTeacherClassStudents(r.Context(), claims.Subject, classID)
	if err != nil {
		writePortalError(w, err, "failed to retrieve class students")
		return
	}

	response.WriteJSON(w, http.StatusOK, students)
}

func (h *PortalHandler) GetTeacherExamsHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	exams, err := h.service.GetTeacherExams(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve teacher exams")
		return
	}

	response.WriteJSON(w, http.StatusOK, exams)
}

// --- Dashboards ---

func (h *PortalHandler) GetAdminDashboardHandler(w http.ResponseWriter, r *http.Request) {
	dashboard, err := h.service.GetAdminDashboard(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve admin dashboard")
		return
	}

	response.WriteJSON(w, http.StatusOK, dashboard)
}

func (h *PortalHandler) GetTeacherDashboardHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	dashboard, err := h.service.GetTeacherDashboard(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve teacher dashboard")
		return
	}

	response.WriteJSON(w, http.StatusOK, dashboard)
}

func (h *PortalHandler) GetStudentDashboardHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetClaims(r.Context())
	if !ok {
		response.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	dashboard, err := h.service.GetStudentDashboard(r.Context(), claims.Subject)
	if err != nil {
		writePortalError(w, err, "failed to retrieve student dashboard")
		return
	}

	response.WriteJSON(w, http.StatusOK, dashboard)
}
