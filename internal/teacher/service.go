
package teacher

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type TeacherService struct {
	repo *TeacherRepository
}

func NewTeacherService(repo *TeacherRepository) *TeacherService {
	return &TeacherService{
		repo: repo,
	}
}

func (s *TeacherService) CreateTeacher(ctx context.Context, input CreateTeacherInput) (*Teacher, error) {
	if input.UserID == "" {
		return nil, errors.New("user_id is required")
	}

	if input.EmployeeNumber == "" {
		return nil, errors.New("employee_number is required")
	}

	if input.HireDate == "" {
		return nil, errors.New("hire_date is required")
	}

	teacher := &Teacher{
		ID:             uuid.NewString(),
		UserID:         input.UserID,
		EmployeeNumber: input.EmployeeNumber,
		DateOfBirth:    input.DateOfBirth,
		Gender:         input.Gender,
		Address:        input.Address,
		HireDate:       input.HireDate,
	}

	if err := s.repo.Create(ctx, teacher); err != nil {
		return nil, err
	}

	return teacher, nil
}

func (s *TeacherService) GetTeacherByID(ctx context.Context, id string) (*Teacher, error) {
	if id == "" {
		return nil, errors.New("teacher id is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *TeacherService) GetAllTeachers(ctx context.Context) ([]Teacher, error) {
	return s.repo.GetAll(ctx)
}

func (s *TeacherService) UpdateTeacher(ctx context.Context, id string, input UpdateTeacherInput) error {
	if id == "" {
		return errors.New("teacher id is required")
	}

	teacher, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	teacher.DateOfBirth = input.DateOfBirth
	teacher.Gender = input.Gender
	teacher.Address = input.Address
	teacher.HireDate = input.HireDate

	return s.repo.Update(ctx, teacher)
}

func (s *TeacherService) DeleteTeacher(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("teacher id is required")
	}

	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}
