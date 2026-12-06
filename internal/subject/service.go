
package subject

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type SubjectService struct {
	repo *SubjectRepository
}

func NewSubjectService(repo *SubjectRepository) *SubjectService {
	return &SubjectService{
		repo: repo,
	}
}

func (s *SubjectService) CreateSubject(ctx context.Context, input CreateSubjectInput) (*Subject, error) {
	name := strings.TrimSpace(input.Name)
	code := strings.TrimSpace(input.Code)

	if name == "" {
		return nil, errors.New("subject name is required")
	}

	if code == "" {
		return nil, errors.New("subject code is required")
	}

	subject := &Subject{
		ID:   uuid.NewString(),
		Name: name,
		Code: code,
	}

	if err := s.repo.Create(ctx, subject); err != nil {
		return nil, err
	}

	return subject, nil
}

func (s *SubjectService) GetSubjectByID(ctx context.Context, id string) (*Subject, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("subject ID is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *SubjectService) GetAllSubjects(ctx context.Context) ([]Subject, error) {
	return s.repo.GetAll(ctx)
}

func (s *SubjectService) UpdateSubject(ctx context.Context, id string, input UpdateSubjectInput) (*Subject, error) {
	id = strings.TrimSpace(id)
	name := strings.TrimSpace(input.Name)
	code := strings.TrimSpace(input.Code)

	if id == "" {
		return nil, errors.New("subject ID is required")
	}

	if name == "" {
		return nil, errors.New("subject name is required")
	}

	if code == "" {
		return nil, errors.New("subject code is required")
	}

	subject, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	subject.Name = name
	subject.Code = code

	if err := s.repo.Update(ctx, subject); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

func (s *SubjectService) DeleteSubject(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)

	if id == "" {
		return errors.New("subject ID is required")
	}

	return s.repo.Delete(ctx, id)
}
