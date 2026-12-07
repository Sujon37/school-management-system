package marks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Sujon37/school-management-system/internal/exam"
	"github.com/Sujon37/school-management-system/internal/section"
	"github.com/Sujon37/school-management-system/internal/student"
	"github.com/google/uuid"
)

type MarkService struct {
	repo        *MarkRepository
	examRepo    *exam.ExamRepository
	studentRepo *student.StudentRepository
	sectionRepo *section.SectionRepository
}

func NewMarkService(
	repo *MarkRepository,
	examRepo *exam.ExamRepository,
	studentRepo *student.StudentRepository,
	sectionRepo *section.SectionRepository,
) *MarkService {
	return &MarkService{
		repo:        repo,
		examRepo:    examRepo,
		studentRepo: studentRepo,
		sectionRepo: sectionRepo,
	}
}

func (s *MarkService) validateMark(
	ctx context.Context,
	studentID string,
	examID string,
	marksObtained float64,
) (*exam.Exam, error) {

	studentID = strings.TrimSpace(studentID)
	examID = strings.TrimSpace(examID)

	if studentID == "" {
		return nil, errors.New("student ID is required")
	}

	if examID == "" {
		return nil, errors.New("exam ID is required")
	}

	if marksObtained < 0 {
		return nil, errors.New("marks cannot be negative")
	}

	studentData, err := s.studentRepo.GetByID(ctx, studentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	if studentData.SectionID == nil || strings.TrimSpace(*studentData.SectionID) == "" {
		return nil, errors.New("student is not assigned to any section")
	}

	studentSection, err := s.sectionRepo.GetByID(
		ctx,
		*studentData.SectionID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("student section not found")
		}
		return nil, err
	}

	examData, err := s.examRepo.GetExamByID(ctx, examID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("exam not found")
		}
		return nil, err
	}

	if studentSection.ClassID != examData.ClassID {
		return nil, errors.New("student does not belong to this exam's class")
	}

	if marksObtained > examData.TotalMarks {
		return nil, fmt.Errorf(
			"marks cannot exceed total marks (%.2f)",
			examData.TotalMarks,
		)
	}

	return examData, nil
}

func (s *MarkService) CreateMark(
	ctx context.Context,
	input CreateMarkInput,
) (*Mark, error) {

	_, err := s.validateMark(
		ctx,
		input.StudentID,
		input.ExamID,
		input.MarksObtained,
	)
	if err != nil {
		return nil, err
	}

	mark := &Mark{
		ID:            uuid.NewString(),
		StudentID:     input.StudentID,
		ExamID:        input.ExamID,
		MarksObtained: input.MarksObtained,
	}

	if err := s.repo.CreateMark(ctx, mark); err != nil {
		return nil, err
	}

	return mark, nil
}

func (s *MarkService) GetMarkByID(
	ctx context.Context,
	id string,
) (*Mark, error) {

	id = strings.TrimSpace(id)

	if id == "" {
		return nil, errors.New("mark ID is required")
	}

	mark, err := s.repo.GetMarkByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("mark not found")
		}
		return nil, err
	}

	return mark, nil
}

func (s *MarkService) GetMarksByExam(
	ctx context.Context,
	examID string,
) ([]Mark, error) {

	examID = strings.TrimSpace(examID)

	if examID == "" {
		return nil, errors.New("exam ID is required")
	}

	_, err := s.examRepo.GetExamByID(ctx, examID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("exam not found")
		}
		return nil, err
	}

	return s.repo.GetMarksByExam(ctx, examID)
}

func (s *MarkService) UpdateMark(
	ctx context.Context,
	id string,
	marksObtained float64,
) error {

	id = strings.TrimSpace(id)

	if id == "" {
		return errors.New("mark ID is required")
	}

	existingMark, err := s.repo.GetMarkByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("mark not found")
		}
		return err
	}

	_, err = s.validateMark(
		ctx,
		existingMark.StudentID,
		existingMark.ExamID,
		marksObtained,
	)
	if err != nil {
		return err
	}

	return s.repo.UpdateMark(ctx, id, marksObtained)
}

func (s *MarkService) DeleteMark(
	ctx context.Context,
	id string,
) error {

	id = strings.TrimSpace(id)

	if id == "" {
		return errors.New("mark ID is required")
	}

	_, err := s.repo.GetMarkByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("mark not found")
		}
		return err
	}

	return s.repo.DeleteMark(ctx, id)
}
