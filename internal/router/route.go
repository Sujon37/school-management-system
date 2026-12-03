package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/handler"
	"github.com/Sujon37/school-management-system/internal/middleware"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/teacher"
)

func NewRouter(
	jwtSecret string,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	studentHandler *student.StudentHandler,
	teacherHandler *teacher.TeacherHandler,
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
