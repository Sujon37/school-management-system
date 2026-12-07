package teacher

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Sujon37/school-management-system/internal/auth"
	"github.com/google/uuid"
)

type TeacherService struct {
	repo     *TeacherRepository
	userRepo *auth.UserRepository
}

func NewTeacherService(repo *TeacherRepository, userRepo *auth.UserRepository) *TeacherService {
	return &TeacherService{
		repo:     repo,
		userRepo: userRepo,
	}
}

func normalizeOptionalString(val *string) *string {
	if val == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*val)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (s *TeacherService) CreateTeacher(ctx context.Context, input CreateTeacherInput) (*Teacher, error) {
	input.UserID = strings.TrimSpace(input.UserID)
	input.EmployeeNumber = strings.TrimSpace(input.EmployeeNumber)
	input.HireDate = strings.TrimSpace(input.HireDate)

	if input.UserID == "" {
		return nil, errors.New("user_id is required")
	}

	if input.EmployeeNumber == "" {
		return nil, errors.New("employee_number is required")
	}

	if input.HireDate == "" {
		return nil, errors.New("hire_date is required")
	}

	userData, err := s.userRepo.GetByID(ctx, input.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if userData.Role != "teacher" {
		return nil, errors.New("user does not have teacher role")
	}

	teacher := &Teacher{
		ID:             uuid.NewString(),
		UserID:         input.UserID,
		EmployeeNumber: input.EmployeeNumber,
		DateOfBirth:    normalizeOptionalString(input.DateOfBirth),
		Gender:         normalizeOptionalString(input.Gender),
		Address:        normalizeOptionalString(input.Address),
		HireDate:       input.HireDate,
	}

	if err := s.repo.Create(ctx, teacher); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, teacher.ID)
}

func (s *TeacherService) GetTeacherByID(ctx context.Context, id string) (*Teacher, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("teacher id is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *TeacherService) GetTeacherByUserID(ctx context.Context, userID string) (*Teacher, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user id is required")
	}

	return s.repo.GetByUserID(ctx, userID)
}

func (s *TeacherService) GetAllTeachers(ctx context.Context) ([]Teacher, error) {
	return s.repo.GetAll(ctx)
}

func (s *TeacherService) UpdateTeacher(ctx context.Context, id string, input UpdateTeacherInput) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("teacher id is required")
	}

	teacher, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if strings.TrimSpace(input.HireDate) != "" {
		teacher.HireDate = strings.TrimSpace(input.HireDate)
	}

	teacher.DateOfBirth = normalizeOptionalString(input.DateOfBirth)
	teacher.Gender = normalizeOptionalString(input.Gender)
	teacher.Address = normalizeOptionalString(input.Address)

	return s.repo.Update(ctx, teacher)
}

func (s *TeacherService) DeleteTeacher(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("teacher id is required")
	}

	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}
