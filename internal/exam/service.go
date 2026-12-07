package exam

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/subject"
	"github.com/google/uuid"
)

type ExamService struct {
	repo        *ExamRepository
	classRepo   *class.ClassRepository
	subjectRepo *subject.SubjectRepository
}

func NewExamService(
	repo *ExamRepository,
	classRepo *class.ClassRepository,
	subjectRepo *subject.SubjectRepository,
) *ExamService {
	return &ExamService{
		repo:        repo,
		classRepo:   classRepo,
		subjectRepo: subjectRepo,
	}
}

func (s *ExamService) validateExam(
	ctx context.Context,
	classID string,
	subjectID string,
	name string,
	examDate string,
	totalMarks float64,
) error {
	if strings.TrimSpace(classID) == "" {
		return errors.New("class ID is required")
	}

	if strings.TrimSpace(subjectID) == "" {
		return errors.New("subject ID is required")
	}

	if strings.TrimSpace(name) == "" {
		return errors.New("exam name is required")
	}

	if totalMarks <= 0 {
		return errors.New("total marks must be greater than zero")
	}

	_, err := time.Parse("2006-01-02", examDate)
	if err != nil {
		return errors.New("exam date must be in YYYY-MM-DD format")
	}

	_, err = s.classRepo.GetByID(ctx, classID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("class not found")
	}
	if err != nil {
		return err
	}

	_, err = s.subjectRepo.GetByID(ctx, subjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("subject not found")
	}
	if err != nil {
		return err
	}

	assigned, err := s.repo.IsSubjectAssignedToClass(
		ctx,
		classID,
		subjectID,
	)
	if err != nil {
		return err
	}

	if !assigned {
		return errors.New("subject is not assigned to this class")
	}

	return nil
}

func (s *ExamService) CreateExam(
	ctx context.Context,
	input CreateExamInput,
) (*Exam, error) {
	err := s.validateExam(
		ctx,
		input.ClassID,
		input.SubjectID,
		input.Name,
		input.ExamDate,
		input.TotalMarks,
	)
	if err != nil {
		return nil, err
	}

	exam := &Exam{
		ID:         uuid.NewString(),
		ClassID:    input.ClassID,
		SubjectID:  input.SubjectID,
		Name:       strings.TrimSpace(input.Name),
		ExamDate:   input.ExamDate,
		TotalMarks: input.TotalMarks,
	}

	err = s.repo.CreateExam(ctx, exam)
	if err != nil {
		return nil, err
	}

	return exam, nil
}

func (s *ExamService) GetExamByID(
	ctx context.Context,
	id string,
) (*Exam, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("exam ID is required")
	}

	return s.repo.GetExamByID(ctx, id)
}

func (s *ExamService) GetExamsByClass(
	ctx context.Context,
	classID string,
) ([]Exam, error) {
	if strings.TrimSpace(classID) == "" {
		return nil, errors.New("class ID is required")
	}

	_, err := s.classRepo.GetByID(ctx, classID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("class not found")
	}
	if err != nil {
		return nil, err
	}

	return s.repo.GetExamsByClass(ctx, classID)
}

func (s *ExamService) GetAllExams(ctx context.Context) ([]Exam, error) {
	return s.repo.GetAllExams(ctx)
}

func (s *ExamService) UpdateExam(
	ctx context.Context,
	id string,
	input UpdateExamInput,
) (*Exam, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("exam ID is required")
	}

	_, err := s.repo.GetExamByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("exam not found")
	}
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(input.Name) == "" {
		return nil, errors.New("exam name is required")
	}

	if input.TotalMarks <= 0 {
		return nil, errors.New("total marks must be greater than zero")
	}

	_, err = time.Parse("2006-01-02", input.ExamDate)
	if err != nil {
		return nil, errors.New("exam date must be in YYYY-MM-DD format")
	}

	err = s.repo.UpdateExam(ctx, id, UpdateExamInput{
		Name:       strings.TrimSpace(input.Name),
		ExamDate:   input.ExamDate,
		TotalMarks: input.TotalMarks,
	})
	if err != nil {
		return nil, err
	}

	return s.repo.GetExamByID(ctx, id)
}

func (s *ExamService) DeleteExam(
	ctx context.Context,
	id string,
) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("exam ID is required")
	}

	_, err := s.repo.GetExamByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("exam not found")
	}
	if err != nil {
		return err
	}

	return s.repo.DeleteExam(ctx, id)
}
