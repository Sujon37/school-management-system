package attendance

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"modernc.org/sqlite"

	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/class_subject"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/subject"
	"github.com/Sujon37/school-management-system/internal/teacher"
)

const sqliteConstraintUnique = 2067

var (
	ErrForbidden     = errors.New("you are not assigned to this class and subject")
	ErrNotFound      = errors.New("attendance not found")
	ErrAlreadyMarked = errors.New("attendance already marked for this student on this date")
)

type AttendanceService struct {
	repo             *AttendanceRepository
	studentRepo      *student.StudentRepository
	classRepo        *class.ClassRepository
	subjectRepo      *subject.SubjectRepository
	teacherRepo      *teacher.TeacherRepository
	classSubjectRepo *class_subject.ClassSubjectRepository
}

func NewAttendanceService(
	repo *AttendanceRepository,
	studentRepo *student.StudentRepository,
	classRepo *class.ClassRepository,
	subjectRepo *subject.SubjectRepository,
	teacherRepo *teacher.TeacherRepository,
	classSubjectRepo *class_subject.ClassSubjectRepository,
) *AttendanceService {
	return &AttendanceService{
		repo:             repo,
		studentRepo:      studentRepo,
		classRepo:        classRepo,
		subjectRepo:      subjectRepo,
		teacherRepo:      teacherRepo,
		classSubjectRepo: classSubjectRepo,
	}
}

func (s *AttendanceService) verifyTeacherAccess(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	classID string,
	subjectID string,
) error {
	if actorRole == "admin" {
		return nil
	}

	if actorRole != "teacher" {
		return ErrForbidden
	}

	teacherProfile, err := s.teacherRepo.GetByUserID(ctx, actorUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrForbidden
		}
		return err
	}

	assigned, err := s.classSubjectRepo.IsTeacherAssigned(ctx, teacherProfile.ID, classID, subjectID)
	if err != nil {
		return err
	}

	if !assigned {
		return ErrForbidden
	}

	return nil
}

func (s *AttendanceService) validateClassAndSubject(
	ctx context.Context,
	classID string,
	subjectID string,
) error {
	if _, err := s.classRepo.GetByID(ctx, classID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("class not found")
		}
		return err
	}

	if _, err := s.subjectRepo.GetByID(ctx, subjectID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("subject not found")
		}
		return err
	}

	isAssigned, err := s.repo.IsSubjectAssignedToClass(ctx, classID, subjectID)
	if err != nil {
		return err
	}

	if !isAssigned {
		return errors.New("subject is not assigned to this class")
	}

	return nil
}

func validateStatus(status string) error {
	if status != "present" && status != "absent" {
		return errors.New("status must be present or absent")
	}
	return nil
}

func validateDate(date string) error {
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return errors.New("invalid date format; use YYYY-MM-DD")
	}
	return nil
}

func (s *AttendanceService) MarkAttendance(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	input MarkAttendanceInput,
) (*Attendance, error) {
	input.StudentID = strings.TrimSpace(input.StudentID)
	input.ClassID = strings.TrimSpace(input.ClassID)
	input.SubjectID = strings.TrimSpace(input.SubjectID)
	input.AttendanceDate = strings.TrimSpace(input.AttendanceDate)
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))

	if input.StudentID == "" {
		return nil, errors.New("student ID is required")
	}
	if input.ClassID == "" {
		return nil, errors.New("class ID is required")
	}
	if input.SubjectID == "" {
		return nil, errors.New("subject ID is required")
	}
	if err := validateDate(input.AttendanceDate); err != nil {
		return nil, err
	}
	if err := validateStatus(input.Status); err != nil {
		return nil, err
	}

	if _, err := s.studentRepo.GetByID(ctx, input.StudentID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	if err := s.validateClassAndSubject(ctx, input.ClassID, input.SubjectID); err != nil {
		return nil, err
	}

	isStudentInClass, err := s.repo.IsStudentInClass(ctx, input.StudentID, input.ClassID)
	if err != nil {
		return nil, err
	}
	if !isStudentInClass {
		return nil, errors.New("student does not belong to this class")
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, input.ClassID, input.SubjectID); err != nil {
		return nil, err
	}

	record := &Attendance{
		ID:             uuid.NewString(),
		StudentID:      input.StudentID,
		ClassID:        input.ClassID,
		SubjectID:      input.SubjectID,
		AttendanceDate: input.AttendanceDate,
		Status:         input.Status,
		MarkedBy:       actorUserID,
	}

	if err := s.repo.CreateAttendance(ctx, record); err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqliteConstraintUnique {
			return nil, ErrAlreadyMarked
		}
		return nil, err
	}

	return s.repo.GetAttendanceByID(ctx, record.ID)
}

func (s *AttendanceService) GetAttendanceByID(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	id string,
) (*Attendance, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("attendance ID is required")
	}

	record, err := s.repo.GetAttendanceByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, record.ClassID, record.SubjectID); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *AttendanceService) GetAttendanceByClassSubjectDate(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	classID string,
	subjectID string,
	date string,
) ([]Attendance, error) {
	classID = strings.TrimSpace(classID)
	subjectID = strings.TrimSpace(subjectID)
	date = strings.TrimSpace(date)

	if classID == "" {
		return nil, errors.New("class ID is required")
	}
	if subjectID == "" {
		return nil, errors.New("subject ID is required")
	}
	if err := validateDate(date); err != nil {
		return nil, err
	}

	if err := s.validateClassAndSubject(ctx, classID, subjectID); err != nil {
		return nil, err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, classID, subjectID); err != nil {
		return nil, err
	}

	return s.repo.GetAttendanceByClassSubjectDate(ctx, classID, subjectID, date)
}

func (s *AttendanceService) UpdateAttendance(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	id string,
	input UpdateAttendanceInput,
) error {
	id = strings.TrimSpace(id)
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))

	if id == "" {
		return errors.New("attendance ID is required")
	}
	if err := validateStatus(input.Status); err != nil {
		return err
	}

	existing, err := s.repo.GetAttendanceByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, existing.ClassID, existing.SubjectID); err != nil {
		return err
	}

	return s.repo.UpdateAttendance(ctx, id, input.Status)
}
