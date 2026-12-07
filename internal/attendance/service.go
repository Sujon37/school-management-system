package attendance

import (
	"context"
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
) (*Attendance, error) {

	input.StudentID = strings.TrimSpace(input.StudentID)
	input.ClassID = strings.TrimSpace(input.ClassID)
	input.SubjectID = strings.TrimSpace(input.SubjectID)
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))
	input.AttendanceDate = strings.TrimSpace(input.AttendanceDate)

	if input.StudentID == "" {
		return nil, errors.New("student ID is required")
	}

	if input.ClassID == "" {
		return nil, errors.New("class ID is required")
	}

	if input.SubjectID == "" {
		return nil, errors.New("subject ID is required")
	}

	if _, err := time.Parse("2006-01-02", input.AttendanceDate); err != nil {
		return nil, errors.New("invalid date format; use YYYY-MM-DD")
	}

	if input.Status != "present" && input.Status != "absent" {
		return nil, errors.New("status must be present or absent")
	}

	// Check student
	_, err := s.studentRepo.GetByID(ctx, input.StudentID)
	if err != nil {
		return nil, errors.New("student not found")
	}

	// Check class
	_, err = s.classRepo.GetByID(ctx, input.ClassID)
	if err != nil {
		return nil, errors.New("class not found")
	}

	// Check subject
	_, err = s.subjectRepo.GetByID(ctx, input.SubjectID)
	if err != nil {
		return nil, errors.New("subject not found")
	}

	// Check student belongs to the requested class
	isStudentInClass, err := s.repo.IsStudentInClass(
		ctx,
		input.StudentID,
		input.ClassID,
	)
	if err != nil {
		return nil, err
	}

	if !isStudentInClass {
		return nil, errors.New("student does not belong to this class")
	}

	// Check subject assignment
	isAssigned, err := s.repo.IsSubjectAssignedToClass(
		ctx,
		input.ClassID,
		input.SubjectID,
	)
	if err != nil {
		return nil, err
	}

	if !isAssigned {
		return nil, errors.New("subject is not assigned to this class")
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

	err = s.repo.CreateAttendance(ctx, attendance)
	if(err != nil) {
		return nil, err
	}

	return attendance, nil
}

func (s *AttendanceService) GetAttendanceByID(
	ctx context.Context,
	id string,
) (*Attendance, error) {

	id = strings.TrimSpace(id)

	if id == "" {
		return nil, errors.New("attendance ID is required")
	}

	return s.repo.GetAttendanceByID(ctx, id)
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

	if classID == "" {
		return nil, errors.New("class ID is required")
	}

	if subjectID == "" {
		return nil, errors.New("subject ID is required")
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, errors.New("invalid date format; use YYYY-MM-DD")
	}

	_, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
		return nil, errors.New("class not found")
	}

	_, err = s.subjectRepo.GetByID(ctx, subjectID)
	if err != nil {
		return nil, errors.New("subject not found")
	}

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
		return errors.New("status must be present or absent")
	}

	_, err := s.repo.GetAttendanceByID(ctx, id)
	if err != nil {
		return errors.New("attendance not found")
	}

	return s.repo.UpdateAttendance(ctx, id, input.Status)
}
