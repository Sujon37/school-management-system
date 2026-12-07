package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/attendance"
	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/class_subject"
	"github.com/Sujon37/school-management-system/internal/exam"
	"github.com/Sujon37/school-management-system/internal/handler"
	"github.com/Sujon37/school-management-system/internal/marks"
	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/section"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/subject"
	"github.com/Sujon37/school-management-system/internal/teacher"
)

func NewRouter(
	jwtSecret string,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	studentHandler *student.StudentHandler,
	teacherHandler *teacher.TeacherHandler,
	classHandler *class.ClassHandler,
	sectionHandler *section.SectionHandler,
	subjectHandler *subject.SubjectHandler,
	classSubjectHandler *class_subject.ClassSubjectHandler,
	attendanceHandler *attendance.AttendanceHandler,
	examHandler *exam.ExamHandler,
	markHandler *marks.MarkHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", healthCheck)
	mux.HandleFunc("POST /api/auth/login", authHandler.LoginHandler)

	mux.Handle(
		"POST /api/users",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(userHandler.CreateUserHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/students",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(studentHandler.CreateStudentHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/students",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(studentHandler.GetAllStudentsHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/students/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(studentHandler.GetStudentByIDHandler),
			),
		),
	)

	mux.Handle(
		"PUT /api/students/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(studentHandler.UpdateStudentHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/students/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(studentHandler.DeleteStudentHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/teachers",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(teacherHandler.CreateTeacherHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/teachers",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(teacherHandler.GetAllTeachersHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/teachers/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(teacherHandler.GetTeacherByIDHandler),
			),
		),
	)

	mux.Handle(
		"PUT /api/teachers/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(teacherHandler.UpdateTeacherHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/teachers/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(teacherHandler.DeleteTeacherHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/classes",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classHandler.CreateClassHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/classes",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classHandler.GetAllClassesHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/classes/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classHandler.GetClassByIDHandler),
			),
		),
	)

	mux.Handle(
		"PUT /api/classes/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classHandler.UpdateClassHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/classes/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classHandler.DeleteClassHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/sections",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(sectionHandler.CreateSectionHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/sections",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(sectionHandler.GetAllSectionsHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/sections/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(sectionHandler.GetSectionByIDHandler),
			),
		),
	)

	mux.Handle(
		"PUT /api/sections/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(sectionHandler.UpdateSectionHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/sections/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(sectionHandler.DeleteSectionHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/subjects",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(subjectHandler.Create),
			),
		),
	)

	mux.Handle(
		"GET /api/subjects",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(subjectHandler.GetAll),
			),
		),
	)

	mux.Handle(
		"GET /api/subjects/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(subjectHandler.GetByID),
			),
		),
	)

	mux.Handle(
		"PUT /api/subjects/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(subjectHandler.Update),
			),
		),
	)

	mux.Handle(
		"DELETE /api/subjects/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(subjectHandler.Delete),
			),
		),
	)

	mux.Handle(
		"POST /api/class-subjects",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classSubjectHandler.AssignSubjectHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/classes/{id}/subjects",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classSubjectHandler.GetSubjectsByClassIDHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/subjects/{id}/classes",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classSubjectHandler.GetClassesBySubjectIDHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/classes/{classID}/subjects/{subjectID}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(classSubjectHandler.RemoveSubjectHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/attendance",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.MarkAttendanceHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/attendance/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.GetAttendanceByIDHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/attendance",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.GetAttendanceByClassSubjectDateHandler),
			),
		),
	)

	mux.Handle(
		"PATCH /api/attendance/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(attendanceHandler.UpdateAttendanceHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/exams",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(examHandler.CreateExamHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/exams/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(examHandler.GetExamByIDHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/classes/{classID}/exams",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(examHandler.GetExamsByClassHandler),
			),
		),
	)

	mux.Handle(
		"PUT /api/exams/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(examHandler.UpdateExamHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/exams/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(examHandler.DeleteExamHandler),
			),
		),
	)

	mux.Handle(
		"POST /api/marks",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(markHandler.CreateMarkHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/marks/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(markHandler.GetMarkByIDHandler),
			),
		),
	)

	mux.Handle(
		"GET /api/exams/{examID}/marks",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(markHandler.GetMarksByExamHandler),
			),
		),
	)

	mux.Handle(
		"PUT /api/marks/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(markHandler.UpdateMarkHandler),
			),
		),
	)

	mux.Handle(
		"DELETE /api/marks/{id}",
		middleware.Auth(jwtSecret)(
			middleware.RequireRole("admin")(
				http.HandlerFunc(markHandler.DeleteMarkHandler),
			),
		),
	)

	return mux
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"status":  "OK",
		"message": "School Management System is running",
	}

	json.NewEncoder(w).Encode(response)
}
