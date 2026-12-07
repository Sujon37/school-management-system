
package attendance

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/subject"
)

type AttendanceService struct {
	repo        *AttendanceRepository
	studentRepo *student.StudentRepository
	classRepo   *class.ClassRepository
	subjectRepo *subject.SubjectRepository
}

func NewAttendanceService(
	repo *AttendanceRepository,
	studentRepo *student.StudentRepository,
	classRepo *class.ClassRepository,
	subjectRepo *subject.SubjectRepository,
) *AttendanceService {
	return &AttendanceService{
		repo:        repo,
		studentRepo: studentRepo,
		classRepo:   classRepo,
		subjectRepo: subjectRepo,
	}
}

func (s *AttendanceService) MarkAttendance(
	ctx context.Context,
	input MarkAttendanceInput,
) error {
	input.StudentID = strings.TrimSpace(input.StudentID)
	input.ClassID = strings.TrimSpace(input.ClassID)
	input.SubjectID = strings.TrimSpace(input.SubjectID)
	input.AttendanceDate = strings.TrimSpace(input.AttendanceDate)
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))

	if input.StudentID == "" ||
		input.ClassID == "" ||
		input.SubjectID == "" ||
		input.AttendanceDate == "" ||
		input.Status == "" {
		return errors.New("all attendance fields are required")
	}

	// Validate attendance date.
	_, err := time.Parse("2006-01-02", input.AttendanceDate)
	if err != nil {
		return errors.New("invalid attendance date, use YYYY-MM-DD")
	}

	// Validate attendance status.
	if input.Status != "present" && input.Status != "absent" {
		return errors.New("attendance status must be present or absent")
	}

	// Check whether student exists.
	_, err = s.studentRepo.GetByID(ctx, input.StudentID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("student not found")
	}
	if err != nil {
		return err
	}

	// Check whether class exists.
	_, err = s.classRepo.GetByID(ctx, input.ClassID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("class not found")
	}
	if err != nil {
		return err
	}

	// Check whether subject exists.
	_, err = s.subjectRepo.GetByID(ctx, input.SubjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("subject not found")
	}
	if err != nil {
		return err
	}

	// Check whether student belongs to the class.
	isStudentInClass, err := s.repo.IsStudentInClass(
		ctx,
		input.StudentID,
		input.ClassID,
	)
	if err != nil {
		return err
	}
	if !isStudentInClass {
		return errors.New("student does not belong to this class")
	}

	// Check whether subject is assigned to the class.
	isSubjectAssigned, err := s.repo.IsSubjectAssignedToClass(
		ctx,
		input.ClassID,
		input.SubjectID,
	)
	if err != nil {
		return err
	}
	if !isSubjectAssigned {
		return errors.New("subject is not assigned to this class")
	}

	attendance := &Attendance{
		ID:             uuid.NewString(),
		StudentID:      input.StudentID,
		ClassID:        input.ClassID,
		SubjectID:      input.SubjectID,
		AttendanceDate: input.AttendanceDate,
		Status:         input.Status,
		MarkedBy:       input.MarkedBy,
	}

	return s.repo.CreateAttendance(ctx, attendance)
}

func (s *AttendanceService) GetAttendanceByID(
	ctx context.Context,
	id string,
) (*Attendance, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return nil, errors.New("attendance ID is required")
	}

	attendance, err := s.repo.GetAttendanceByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("attendance not found")
	}
	if err != nil {
		return nil, err
	}

	return attendance, nil
}

func (s *AttendanceService) GetAttendanceByClassSubjectDate(
	ctx context.Context,
	classID string,
	subjectID string,
	date string,
) ([]Attendance, error) {
	classID = strings.TrimSpace(classID)
	subjectID = strings.TrimSpace(subjectID)
	date = strings.TrimSpace(date)

	if classID == "" || subjectID == "" || date == "" {
		return nil, errors.New("class ID, subject ID and date are required")
	}

	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, errors.New("invalid date, use YYYY-MM-DD")
	}

	// Check whether class exists.
	_, err = s.classRepo.GetByID(ctx, classID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("class not found")
	}
	if err != nil {
		return nil, err
	}

	// Check whether subject exists.
	_, err = s.subjectRepo.GetByID(ctx, subjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("subject not found")
	}
	if err != nil {
		return nil, err
	}

	// Check whether subject is assigned to the class.
	isAssigned, err := s.repo.IsSubjectAssignedToClass(
		ctx,
		classID,
		subjectID,
	)
	if err != nil {
		return nil, err
	}
	if !isAssigned {
		return nil, errors.New("subject is not assigned to this class")
	}

	return s.repo.GetAttendanceByClassSubjectDate(
		ctx,
		classID,
		subjectID,
		date,
	)
}

func (s *AttendanceService) UpdateAttendance(
	ctx context.Context,
	id string,
	input UpdateAttendanceInput,
) error {
	id = strings.TrimSpace(id)
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))

	if id == "" {
		return errors.New("attendance ID is required")
	}

	if input.Status != "present" && input.Status != "absent" {
		return errors.New("attendance status must be present or absent")
	}

	// Check whether attendance exists.
	_, err := s.repo.GetAttendanceByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("attendance not found")
	}
	if err != nil {
		return err
	}

	return s.repo.UpdateAttendance(ctx, id, input.Status)
}
