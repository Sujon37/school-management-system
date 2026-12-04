package class

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type ClassService struct {
	repo *ClassRepository
}

func NewClassService(repo *ClassRepository) *ClassService {
	return &ClassService{
		repo: repo,
	}
}

func (s *ClassService) CreateClass(ctx context.Context, input CreateClassInput) (*Class, error) {

	if strings.TrimSpace(input.Name) == "" {
		return nil, errors.New("class name is required")
	}

	if input.NumericLevel <= 0 {
		return nil, errors.New("numeric level must be greater than zero")
	}

	class := &Class{
		ID:           uuid.NewString(),
		Name:         input.Name,
		NumericLevel: input.NumericLevel,
	}

	if err := s.repo.Create(ctx, class); err != nil {
		return nil, err
	}

	return class, nil
}

func (s *ClassService) GetClassByID(ctx context.Context, id string) (*Class, error) {

	if strings.TrimSpace(id) == "" {
		return nil, errors.New("class ID is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *ClassService) GetAllClasses(ctx context.Context) ([]Class, error) {

	return s.repo.GetAll(ctx)
}

func (s *ClassService) UpdateClass(ctx context.Context, id string, input UpdateClassInput) (*Class, error) {

	if strings.TrimSpace(id) == "" {
		return nil, errors.New("class ID is required")
	}

	if strings.TrimSpace(input.Name) == "" {
		return nil, errors.New("class name is required")
	}

	if input.NumericLevel <= 0 {
		return nil, errors.New("numeric level must be greater than zero")
	}

	class, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	class.Name = input.Name
	class.NumericLevel = input.NumericLevel

	if err := s.repo.Update(ctx, class); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

func (s *ClassService) DeleteClass(ctx context.Context, id string) error {

	if strings.TrimSpace(id) == "" {
		return errors.New("class ID is required")
	}

	return s.repo.Delete(ctx, id)
}
