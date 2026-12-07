package marks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Sujon37/school-management-system/internal/class_subject"
	"github.com/Sujon37/school-management-system/internal/exam"
	"github.com/Sujon37/school-management-system/internal/section"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/Sujon37/school-management-system/internal/teacher"
	"github.com/google/uuid"
	"modernc.org/sqlite"
)

const sqliteConstraintUnique = 2067

var (
	ErrForbidden       = errors.New("you are not assigned to this exam's class and subject")
	ErrMarkNotFound    = errors.New("mark not found")
	ErrExamNotFound    = errors.New("exam not found")
	ErrStudentNotFound = errors.New("student not found")
	ErrSectionNotFound = errors.New("student section not found")
	ErrAlreadyExists   = errors.New("mark already exists for this student and exam")
	ErrInvalidInput    = errors.New("invalid input")
)

type MarkService struct {
	repo             *MarkRepository
	examRepo         *exam.ExamRepository
	studentRepo      *student.StudentRepository
	sectionRepo      *section.SectionRepository
	teacherRepo      *teacher.TeacherRepository
	classSubjectRepo *class_subject.ClassSubjectRepository
}

func NewMarkService(
	repo *MarkRepository,
	examRepo *exam.ExamRepository,
	studentRepo *student.StudentRepository,
	sectionRepo *section.SectionRepository,
	teacherRepo *teacher.TeacherRepository,
	classSubjectRepo *class_subject.ClassSubjectRepository,
) *MarkService {
	return &MarkService{
		repo:             repo,
		examRepo:         examRepo,
		studentRepo:      studentRepo,
		sectionRepo:      sectionRepo,
		teacherRepo:      teacherRepo,
		classSubjectRepo: classSubjectRepo,
	}
}

func (s *MarkService) verifyTeacherAccess(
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

func (s *MarkService) validateMark(
	ctx context.Context,
	studentID string,
	examID string,
	marksObtained float64,
) (*exam.Exam, error) {
	if studentID == "" {
		return nil, fmt.Errorf("%w: student ID is required", ErrInvalidInput)
	}

	if examID == "" {
		return nil, fmt.Errorf("%w: exam ID is required", ErrInvalidInput)
	}

	if marksObtained < 0 {
		return nil, fmt.Errorf("%w: marks cannot be negative", ErrInvalidInput)
	}

	studentData, err := s.studentRepo.GetByID(ctx, studentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, err
	}

	if studentData.SectionID == nil || strings.TrimSpace(*studentData.SectionID) == "" {
		return nil, fmt.Errorf("%w: student is not assigned to any section", ErrInvalidInput)
	}

	studentSection, err := s.sectionRepo.GetByID(ctx, *studentData.SectionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSectionNotFound
		}
		return nil, err
	}

	examData, err := s.examRepo.GetExamByID(ctx, examID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, err
	}

	if studentSection.ClassID != examData.ClassID {
		return nil, fmt.Errorf("%w: student does not belong to this exam's class", ErrInvalidInput)
	}

	if marksObtained > examData.TotalMarks {
		return nil, fmt.Errorf("%w: marks cannot exceed total marks (%.2f)", ErrInvalidInput, examData.TotalMarks)
	}

	return examData, nil
}

func (s *MarkService) CreateMark(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	input CreateMarkInput,
) (*Mark, error) {
	studentID := strings.TrimSpace(input.StudentID)
	examID := strings.TrimSpace(input.ExamID)

	examData, err := s.validateMark(ctx, studentID, examID, input.MarksObtained)
	if err != nil {
		return nil, err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, examData.ClassID, examData.SubjectID); err != nil {
		return nil, err
	}

	mark := &Mark{
		ID:            uuid.NewString(),
		StudentID:     studentID,
		ExamID:        examID,
		MarksObtained: input.MarksObtained,
	}

	if err := s.repo.CreateMark(ctx, mark); err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqliteConstraintUnique {
			return nil, ErrAlreadyExists
		}
		return nil, err
	}

	return s.repo.GetMarkByID(ctx, mark.ID)
}

func (s *MarkService) GetMarkByID(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	id string,
) (*Mark, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("%w: mark ID is required", ErrInvalidInput)
	}

	mark, err := s.repo.GetMarkByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMarkNotFound
		}
		return nil, err
	}

	examData, err := s.examRepo.GetExamByID(ctx, mark.ExamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, examData.ClassID, examData.SubjectID); err != nil {
		return nil, err
	}

	return mark, nil
}

func (s *MarkService) GetMarksByExam(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	examID string,
) ([]Mark, error) {
	examID = strings.TrimSpace(examID)
	if examID == "" {
		return nil, fmt.Errorf("%w: exam ID is required", ErrInvalidInput)
	}

	examData, err := s.examRepo.GetExamByID(ctx, examID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, examData.ClassID, examData.SubjectID); err != nil {
		return nil, err
	}

	return s.repo.GetMarksByExam(ctx, examID)
}

func (s *MarkService) UpdateMark(
	ctx context.Context,
	actorUserID string,
	actorRole string,
	id string,
	marksObtained float64,
) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("%w: mark ID is required", ErrInvalidInput)
	}

	existingMark, err := s.repo.GetMarkByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMarkNotFound
		}
		return err
	}

	examData, err := s.validateMark(ctx, existingMark.StudentID, existingMark.ExamID, marksObtained)
	if err != nil {
		return err
	}

	if err := s.verifyTeacherAccess(ctx, actorUserID, actorRole, examData.ClassID, examData.SubjectID); err != nil {
		return err
	}

	if err := s.repo.UpdateMark(ctx, id, marksObtained); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMarkNotFound
		}
		return err
	}

	return nil
}

func (s *MarkService) DeleteMark(
	ctx context.Context,
	id string,
) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("%w: mark ID is required", ErrInvalidInput)
	}

	if err := s.repo.DeleteMark(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMarkNotFound
		}
		return err
	}

	return nil
}
