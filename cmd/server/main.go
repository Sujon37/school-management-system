package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Sujon37/school-management-system/cmd/seed"
	"github.com/Sujon37/school-management-system/db"
	"github.com/Sujon37/school-management-system/internal/attendance"
	"github.com/Sujon37/school-management-system/internal/auth"
	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/class_subject"
	"github.com/Sujon37/school-management-system/internal/config"
	"github.com/Sujon37/school-management-system/internal/database"
	"github.com/Sujon37/school-management-system/internal/exam"
	"github.com/Sujon37/school-management-system/internal/handler"
	"github.com/Sujon37/school-management-system/internal/marks"
	"github.com/Sujon37/school-management-system/internal/portal"
	httpx "github.com/Sujon37/school-management-system/internal/router"
	"github.com/Sujon37/school-management-system/internal/section"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/subject"
	"github.com/Sujon37/school-management-system/internal/teacher"
	"github.com/Sujon37/school-management-system/internal/user"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.MustLoad()
	ctx := context.Background()

	sqlDB, err := database.NewDB(ctx, cfg.StoragePath)
	if err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}
	defer sqlDB.Close()

	log.Println("Database connected successfully!")

	if err := database.MigrateUp(ctx, sqlDB, db.Migrations); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("Database migrations completed successfully!")

	userRepo := auth.NewUserRepository(sqlDB)

	if err := seed.SeedAdmin(ctx, userRepo, cfg.Admin.Email, cfg.Admin.Password); err != nil {
		return fmt.Errorf("failed to seed admin: %w", err)
	}

	authService := auth.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService, cfg.JWTSecret)

	userService := user.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	studentRepo := student.NewStudentRepository(sqlDB)
	studentService := student.NewStudentService(studentRepo, userRepo)
	studentHandler := student.NewStudentHandler(studentService)

	teacherRepo := teacher.NewTeacherRepository(sqlDB)
	teacherService := teacher.NewTeacherService(teacherRepo, userRepo)
	teacherHandler := teacher.NewTeacherHandler(teacherService)

	classRepo := class.NewClassRepository(sqlDB)
	classService := class.NewClassService(classRepo)
	classHandler := class.NewClassHandler(classService)

	sectionRepo := section.NewSectionRepository(sqlDB)
	sectionService := section.NewSectionService(sectionRepo, classRepo)
	sectionHandler := section.NewSectionHandler(sectionService)

	subjectRepo := subject.NewSubjectRepository(sqlDB)
	subjectService := subject.NewSubjectService(subjectRepo)
	subjectHandler := subject.NewSubjectHandler(subjectService)

	classSubjectRepo := class_subject.NewClassSubjectRepository(sqlDB)
	classSubjectService := class_subject.NewClassSubjectService(
		classSubjectRepo,
		classRepo,
		subjectRepo,
		teacherRepo,
	)
	classSubjectHandler := class_subject.NewClassSubjectHandler(classSubjectService)

	attendanceRepo := attendance.NewAttendanceRepository(sqlDB)
	attendanceService := attendance.NewAttendanceService(
		attendanceRepo,
		studentRepo,
		classRepo,
		subjectRepo,
		teacherRepo,
		classSubjectRepo,
	)
	attendanceHandler := attendance.NewAttendanceHandler(attendanceService)

	examRepo := exam.NewExamRepository(sqlDB)
	examService := exam.NewExamService(examRepo, classRepo, subjectRepo)
	examHandler := exam.NewExamHandler(examService)

	markRepo := marks.NewMarkRepository(sqlDB)
	markService := marks.NewMarkService(
		markRepo,
		examRepo,
		studentRepo,
		sectionRepo,
		teacherRepo,
		classSubjectRepo,
	)
	markHandler := marks.NewMarkHandler(markService)

	portalRepo := portal.NewPortalRepository(sqlDB)
	portalService := portal.NewPortalService(
		portalRepo,
		studentRepo,
		teacherRepo,
		classSubjectRepo,
		attendanceRepo,
		markRepo,
	)
	portalHandler := portal.NewPortalHandler(portalService)

	router := httpx.NewRouter(
		cfg.JWTSecret,
		authHandler,
		userHandler,
		studentHandler,
		teacherHandler,
		classHandler,
		sectionHandler,
		subjectHandler,
		classSubjectHandler,
		attendanceHandler,
		examHandler,
		markHandler,
		portalHandler,
	)


	server := &http.Server{
		Addr:         cfg.HTTPServer.Addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("HTTP server listening on %s", server.Addr)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	return nil
}
