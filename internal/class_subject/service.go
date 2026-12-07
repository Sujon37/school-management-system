package class_subject

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/subject"
	"github.com/Sujon37/school-management-system/internal/teacher"
	"modernc.org/sqlite"
)

var (
	ErrClassNotFound      = errors.New("class not found")
	ErrSubjectNotFound    = errors.New("subject not found")
	ErrTeacherNotFound    = errors.New("teacher not found")
	ErrAssignmentNotFound = errors.New("subject assignment not found")
	ErrAlreadyAssigned    = errors.New("subject is already assigned to this class")
)

type ClassSubjectService struct {
	repo        *ClassSubjectRepository
	classRepo   *class.ClassRepository
	subjectRepo *subject.SubjectRepository
	teacherRepo *teacher.TeacherRepository
}

func NewClassSubjectService(
	repo *ClassSubjectRepository,
	classRepo *class.ClassRepository,
	subjectRepo *subject.SubjectRepository,
	teacherRepo *teacher.TeacherRepository,
) *ClassSubjectService {
	return &ClassSubjectService{
		repo:        repo,
		classRepo:   classRepo,
		subjectRepo: subjectRepo,
		teacherRepo: teacherRepo,
	}
}

func (s *ClassSubjectService) AssignSubject(
	ctx context.Context,
	input AssignSubjectInput,
) (*ClassSubject, error) {
	classID := strings.TrimSpace(input.ClassID)
	subjectID := strings.TrimSpace(input.SubjectID)

	if classID == "" {
		return nil, errors.New("class ID is required")
	}

	if subjectID == "" {
		return nil, errors.New("subject ID is required")
	}

	if _, err := s.classRepo.GetByID(ctx, classID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	if _, err := s.subjectRepo.GetByID(ctx, subjectID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubjectNotFound
		}
		return nil, err
	}

	var teacherID *string
	if input.TeacherID != nil {
		trimmed := strings.TrimSpace(*input.TeacherID)
		if trimmed != "" {
			if _, err := s.teacherRepo.GetByID(ctx, trimmed); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return nil, ErrTeacherNotFound
				}
				return nil, err
			}
			teacherID = &trimmed
		}
	}

	assignment := &ClassSubject{
		ClassID:   classID,
		SubjectID: subjectID,
		TeacherID: teacherID,
	}

	if err := s.repo.AssignSubject(ctx, assignment); err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && (sqliteErr.Code() == 1555 || sqliteErr.Code() == 2067) {
			return nil, ErrAlreadyAssigned
		}
		return nil, err
	}

	return assignment, nil
}

func (s *ClassSubjectService) AssignTeacher(
	ctx context.Context,
	classID string,
	subjectID string,
	input AssignTeacherInput,
) error {
	classID = strings.TrimSpace(classID)
	subjectID = strings.TrimSpace(subjectID)

	if classID == "" {
		return errors.New("class ID is required")
	}

	if subjectID == "" {
		return errors.New("subject ID is required")
	}

	var teacherID *string
	if input.TeacherID != nil {
		trimmed := strings.TrimSpace(*input.TeacherID)
		if trimmed != "" {
			if _, err := s.teacherRepo.GetByID(ctx, trimmed); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrTeacherNotFound
				}
				return err
			}
			teacherID = &trimmed
		}
	}

	if err := s.repo.UpdateTeacher(ctx, classID, subjectID, teacherID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAssignmentNotFound
		}
		return err
	}

	return nil
}

func (s *ClassSubjectService) GetAllAssignments(ctx context.Context) ([]ClassSubjectDetail, error) {
	return s.repo.GetAll(ctx)
}

func (s *ClassSubjectService) GetSubjectsByClassID(
	ctx context.Context,
	classID string,
) ([]ClassSubjectItem, error) {
	classID = strings.TrimSpace(classID)

	if classID == "" {
		return nil, errors.New("class ID is required")
	}

	if _, err := s.classRepo.GetByID(ctx, classID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	return s.repo.GetSubjectsByClassID(ctx, classID)
}

func (s *ClassSubjectService) GetClassesBySubjectID(
	ctx context.Context,
	subjectID string,
) ([]class.Class, error) {
	subjectID = strings.TrimSpace(subjectID)

	if subjectID == "" {
		return nil, errors.New("subject ID is required")
	}

	if _, err := s.subjectRepo.GetByID(ctx, subjectID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubjectNotFound
		}
		return nil, err
	}

	return s.repo.GetClassesBySubjectID(ctx, subjectID)
}

func (s *ClassSubjectService) RemoveSubject(
	ctx context.Context,
	classID string,
	subjectID string,
) error {
	classID = strings.TrimSpace(classID)
	subjectID = strings.TrimSpace(subjectID)

	if classID == "" {
		return errors.New("class ID is required")
	}

	if subjectID == "" {
		return errors.New("subject ID is required")
	}

	if err := s.repo.RemoveSubject(ctx, classID, subjectID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAssignmentNotFound
		}
		return err
	}

	return nil
}
