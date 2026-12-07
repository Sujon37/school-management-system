package student

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Sujon37/school-management-system/internal/auth"
	"github.com/google/uuid"
)

type StudentService struct {
	repo     *StudentRepository
	userRepo *auth.UserRepository
}

func NewStudentService(repo *StudentRepository, userRepo *auth.UserRepository) *StudentService {
	return &StudentService{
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

func (s *StudentService) CreateStudent(ctx context.Context, input CreateStudentInput) (*Student, error) {
	input.UserID = strings.TrimSpace(input.UserID)
	input.AdmissionNumber = strings.TrimSpace(input.AdmissionNumber)
	input.AdmissionDate = strings.TrimSpace(input.AdmissionDate)

	if input.UserID == "" {
		return nil, errors.New("user_id is required")
	}

	if input.AdmissionNumber == "" {
		return nil, errors.New("admission number is required")
	}

	if input.AdmissionDate == "" {
		return nil, errors.New("admission date is required")
	}

	userData, err := s.userRepo.GetByID(ctx, input.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if userData.Role != "student" {
		return nil, errors.New("user does not have student role")
	}

	student := &Student{
		ID:                   uuid.NewString(),
		UserID:               input.UserID,
		AdmissionNumber:      input.AdmissionNumber,
		SectionID:            normalizeOptionalString(input.SectionID),
		DateOfBirth:          normalizeOptionalString(input.DateOfBirth),
		Gender:               normalizeOptionalString(input.Gender),
		Address:              normalizeOptionalString(input.Address),
		AdmissionDate:        input.AdmissionDate,
		FatherName:           normalizeOptionalString(input.FatherName),
		MotherName:           normalizeOptionalString(input.MotherName),
		GuardianName:         normalizeOptionalString(input.GuardianName),
		GuardianPhone:        normalizeOptionalString(input.GuardianPhone),
		GuardianRelationship: normalizeOptionalString(input.GuardianRelationship),
	}

	if err := s.repo.Create(ctx, student); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, student.ID)
}

func (s *StudentService) GetStudentByID(ctx context.Context, id string) (*Student, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("student ID is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *StudentService) GetStudentByUserID(ctx context.Context, userID string) (*Student, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user ID is required")
	}

	return s.repo.GetByUserID(ctx, userID)
}

func (s *StudentService) GetAllStudents(ctx context.Context) ([]Student, error) {
	return s.repo.GetAll(ctx)
}

func (s *StudentService) UpdateStudent(ctx context.Context, id string, input UpdateStudentInput) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("student ID is required")
	}

	student, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if strings.TrimSpace(input.AdmissionDate) != "" {
		student.AdmissionDate = strings.TrimSpace(input.AdmissionDate)
	}

	student.DateOfBirth = normalizeOptionalString(input.DateOfBirth)
	student.Gender = normalizeOptionalString(input.Gender)
	student.Address = normalizeOptionalString(input.Address)
	student.SectionID = normalizeOptionalString(input.SectionID)
	student.FatherName = normalizeOptionalString(input.FatherName)
	student.MotherName = normalizeOptionalString(input.MotherName)
	student.GuardianName = normalizeOptionalString(input.GuardianName)
	student.GuardianPhone = normalizeOptionalString(input.GuardianPhone)
	student.GuardianRelationship = normalizeOptionalString(input.GuardianRelationship)

	return s.repo.Update(ctx, student)
}

func (s *StudentService) DeleteStudent(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("student ID is required")
	}

	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}
