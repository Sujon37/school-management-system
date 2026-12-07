package portal

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/Sujon37/school-management-system/internal/attendance"
	"github.com/Sujon37/school-management-system/internal/class_subject"
	"github.com/Sujon37/school-management-system/internal/marks"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/teacher"
)

var (
	ErrProfileNotFound = errors.New("profile not found")
	ErrForbidden       = errors.New("you are not assigned to this class")
)

type PortalService struct {
	repo             *PortalRepository
	studentRepo      *student.StudentRepository
	teacherRepo      *teacher.TeacherRepository
	classSubjectRepo *class_subject.ClassSubjectRepository
	attendanceRepo   *attendance.AttendanceRepository
	markRepo         *marks.MarkRepository
}

func NewPortalService(
	repo *PortalRepository,
	studentRepo *student.StudentRepository,
	teacherRepo *teacher.TeacherRepository,
	classSubjectRepo *class_subject.ClassSubjectRepository,
	attendanceRepo *attendance.AttendanceRepository,
	markRepo *marks.MarkRepository,
) *PortalService {
	return &PortalService{
		repo:             repo,
		studentRepo:      studentRepo,
		teacherRepo:      teacherRepo,
		classSubjectRepo: classSubjectRepo,
		attendanceRepo:   attendanceRepo,
		markRepo:         markRepo,
	}
}

func roundTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

func buildAttendanceSummary(records []attendance.StudentAttendanceRecord) AttendanceSummary {
	summary := AttendanceSummary{
		TotalClasses: len(records),
	}
	for _, rec := range records {
		if rec.Status == "present" {
			summary.Present++
		} else {
			summary.Absent++
		}
	}
	if summary.TotalClasses > 0 {
		summary.Percentage = roundTwoDecimals(float64(summary.Present) * 100 / float64(summary.TotalClasses))
	}
	return summary
}

func buildMarksSummary(records []marks.StudentMarkRecord) MarksSummary {
	summary := MarksSummary{
		TotalExams: len(records),
	}
	for _, rec := range records {
		summary.TotalMarks += rec.TotalMarks
		summary.ObtainedMarks += rec.MarksObtained
	}
	if summary.TotalMarks > 0 {
		summary.Percentage = roundTwoDecimals(summary.ObtainedMarks * 100 / summary.TotalMarks)
	}
	summary.TotalMarks = roundTwoDecimals(summary.TotalMarks)
	summary.ObtainedMarks = roundTwoDecimals(summary.ObtainedMarks)
	return summary
}

// --- Student Portal ---

func (s *PortalService) GetStudentSubjects(ctx context.Context, userID string) ([]class_subject.ClassSubjectItem, error) {
	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	if profile.ClassID == nil || *profile.ClassID == "" {
		return make([]class_subject.ClassSubjectItem, 0), nil
	}

	return s.classSubjectRepo.GetSubjectsByClassID(ctx, *profile.ClassID)
}

func (s *PortalService) GetStudentAttendance(ctx context.Context, userID string) (*StudentAttendanceResponse, error) {
	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	records, err := s.attendanceRepo.GetByStudentID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	return &StudentAttendanceResponse{
		Summary: buildAttendanceSummary(records),
		Records: records,
	}, nil
}

func (s *PortalService) GetStudentExams(ctx context.Context, userID string) ([]ExamDetail, error) {
	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	if profile.ClassID == nil || *profile.ClassID == "" {
		return make([]ExamDetail, 0), nil
	}

	return s.repo.GetExamsByClassID(ctx, *profile.ClassID)
}

func (s *PortalService) GetStudentMarks(ctx context.Context, userID string) (*StudentMarksResponse, error) {
	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	records, err := s.markRepo.GetMarksByStudentID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	return &StudentMarksResponse{
		Summary: buildMarksSummary(records),
		Records: records,
	}, nil
}

// --- Teacher Portal ---

func (s *PortalService) GetTeacherAssignments(ctx context.Context, userID string) ([]class_subject.TeacherAssignment, error) {
	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	return s.classSubjectRepo.GetAssignmentsByTeacherID(ctx, profile.ID)
}

func (s *PortalService) GetTeacherClassStudents(ctx context.Context, userID, classID string) ([]student.Student, error) {
	classID = strings.TrimSpace(classID)
	if classID == "" {
		return nil, errors.New("class ID is required")
	}

	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	assigned, err := s.repo.IsTeacherAssignedToClass(ctx, profile.ID, classID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, ErrForbidden
	}

	return s.studentRepo.GetByClassID(ctx, classID)
}

func (s *PortalService) GetTeacherExams(ctx context.Context, userID string) ([]ExamDetail, error) {
	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	return s.repo.GetExamsByTeacherID(ctx, profile.ID)
}

// --- Dashboards ---

func (s *PortalService) GetAdminDashboard(ctx context.Context) (*AdminDashboard, error) {
	today := time.Now().Format("2006-01-02")
	return s.repo.GetAdminDashboard(ctx, today)
}

func (s *PortalService) GetTeacherDashboard(ctx context.Context, userID string) (*TeacherDashboard, error) {
	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	today := time.Now().Format("2006-01-02")
	classes, subjects, students, upcomingExams, err := s.repo.GetTeacherDashboardStats(ctx, profile.ID, today)
	if err != nil {
		return nil, err
	}

	return &TeacherDashboard{
		TeacherID:        profile.ID,
		TeacherName:      profile.Name,
		AssignedClasses:  classes,
		AssignedSubjects: subjects,
		TotalStudents:    students,
		UpcomingExams:    upcomingExams,
	}, nil
}

func (s *PortalService) GetStudentDashboard(ctx context.Context, userID string) (*StudentDashboard, error) {
	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	attendanceRecords, err := s.attendanceRepo.GetByStudentID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	markRecords, err := s.markRepo.GetMarksByStudentID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	totalSubjects := 0
	upcomingExams := 0

	if profile.ClassID != nil && *profile.ClassID != "" {
		subjects, err := s.classSubjectRepo.GetSubjectsByClassID(ctx, *profile.ClassID)
		if err != nil {
			return nil, err
		}
		totalSubjects = len(subjects)

		today := time.Now().Format("2006-01-02")
		upcomingExams, err = s.repo.CountUpcomingExamsByClass(ctx, *profile.ClassID, today)
		if err != nil {
			return nil, err
		}
	}

	return &StudentDashboard{
		StudentID:     profile.ID,
		StudentName:   profile.Name,
		ClassID:       profile.ClassID,
		ClassName:     profile.ClassName,
		SectionID:     profile.SectionID,
		SectionName:   profile.SectionName,
		TotalSubjects: totalSubjects,
		UpcomingExams: upcomingExams,
		Attendance:    buildAttendanceSummary(attendanceRecords),
		Marks:         buildMarksSummary(markRecords),
	}, nil
}
