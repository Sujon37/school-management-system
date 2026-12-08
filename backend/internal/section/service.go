
package section

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/Sujon37/school-management-system/internal/class"
)

type SectionService struct {
	repo      *SectionRepository
	classRepo *class.ClassRepository
}

func NewSectionService(repo *SectionRepository, classRepo *class.ClassRepository) *SectionService {
	return &SectionService{
		repo:      repo,
		classRepo: classRepo,
	}
}

func (s *SectionService) CreateSection(ctx context.Context, input CreateSectionInput) (*Section, error) {

	input.Name = strings.TrimSpace(input.Name)

	if strings.TrimSpace(input.ClassID) == "" {
		return nil, errors.New("class ID is required")
	}

	if input.Name == "" {
		return nil, errors.New("section name is required")
	}

	if input.Capacity <= 0 {
		return nil, errors.New("section capacity must be greater than zero")
	}

	_, err := s.classRepo.GetByID(ctx, input.ClassID)
	if err != nil {
		return nil, err
	}

	section := &Section{
		ID:       uuid.NewString(),
		ClassID:  input.ClassID,
		Name:     input.Name,
		Capacity: input.Capacity,
	}

	if err := s.repo.Create(ctx, section); err != nil {
		return nil, err
	}

	return section, nil
}

func (s *SectionService) GetSectionByID(ctx context.Context, id string) (*Section, error) {

	if strings.TrimSpace(id) == "" {
		return nil, errors.New("section ID is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *SectionService) GetAllSections(ctx context.Context) ([]Section, error) {

	return s.repo.GetAll(ctx)
}

func (s *SectionService) UpdateSection(ctx context.Context, id string, input UpdateSectionInput) (*Section, error) {

	input.Name = strings.TrimSpace(input.Name)

	if strings.TrimSpace(id) == "" {
		return nil, errors.New("section ID is required")
	}

	if strings.TrimSpace(input.ClassID) == "" {
		return nil, errors.New("class ID is required")
	}

	if input.Name == "" {
		return nil, errors.New("section name is required")
	}

	if input.Capacity <= 0 {
		return nil, errors.New("section capacity must be greater than zero")
	}

	section, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	_, err = s.classRepo.GetByID(ctx, input.ClassID)
	if err != nil {
		return nil, err
	}

	section.ClassID = input.ClassID
	section.Name = input.Name
	section.Capacity = input.Capacity

	if err := s.repo.Update(ctx, section); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

func (s *SectionService) DeleteSection(ctx context.Context, id string) error {

	if strings.TrimSpace(id) == "" {
		return errors.New("section ID is required")
	}

	return s.repo.Delete(ctx, id)
}
