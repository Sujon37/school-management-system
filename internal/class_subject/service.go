package class_subject

import (
	"context"
	"errors"
	"strings"

	"github.com/Sujon37/school-management-system/internal/class"
	"github.com/Sujon37/school-management-system/internal/subject"
)

type ClassSubjectService struct {
	repo        *ClassSubjectRepository
	classRepo   *class.ClassRepository
	subjectRepo *subject.SubjectRepository
}

func NewClassSubjectService(
	repo *ClassSubjectRepository,
	classRepo *class.ClassRepository,
	subjectRepo *subject.SubjectRepository,
) *ClassSubjectService {
	return &ClassSubjectService{
		repo:        repo,
		classRepo:   classRepo,
		subjectRepo: subjectRepo,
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

	_, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
		return nil, err
	}

	_, err = s.subjectRepo.GetByID(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	assignment := &ClassSubject{
		ClassID:   classID,
		SubjectID: subjectID,
	}

	if err := s.repo.AssignSubject(ctx, assignment); err != nil {
		return nil, err
	}

	return assignment, nil
}

func (s *ClassSubjectService) GetSubjectsByClassID(
	ctx context.Context,
	classID string,
) ([]subject.Subject, error) {

	classID = strings.TrimSpace(classID)

	if classID == "" {
		return nil, errors.New("class ID is required")
	}

	_, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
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

	_, err := s.subjectRepo.GetByID(ctx, subjectID)
	if err != nil {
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

	return s.repo.RemoveSubject(ctx, classID, subjectID)
}
