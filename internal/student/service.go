package student

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type StudentService struct {
	repo *StudentRepository
}

func NewStudentService(repo *StudentRepository) *StudentService {
	return &StudentService{
		repo: repo,
	}
}

func (s *StudentService) CreateStudent(ctx context.Context, input CreateStudentInput) (*Student, error) {

	if input.UserID == "" {
		return nil, errors.New("admission number is required")
	}

	if input.AdmissionNumber == "" {
		return nil, errors.New("admission number is required")
	}

	if input.AdmissionDate == "" {
		return nil, errors.New("admission date is required")
	}

	student := &Student{
		ID:                   uuid.NewString(),
		UserID:               input.UserID,
		AdmissionNumber:      input.AdmissionNumber,
		SectionID:            input.SectionID,
		DateOfBirth:          input.DateOfBirth,
		Gender:               input.Gender,
		Address:              input.Address,
		AdmissionDate:        input.AdmissionDate,
		FatherName:           input.FatherName,
		MotherName:           input.MotherName,
		GuardianName:         input.GuardianName,
		GuardianPhone:        input.GuardianPhone,
		GuardianRelationship: input.GuardianRelationship,
	}

	err := s.repo.Create(ctx, student)
	if err != nil {
		return nil, err
	}

	return student, nil
}

func (s *StudentService) GetStudentByID(ctx context.Context, id string) (*Student, error) {
	if id == "" {
		return nil, errors.New("student ID is required")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *StudentService) GetAllStudents(ctx context.Context) ([]Student, error) {

	return s.repo.GetAll(ctx)
}

func (s *StudentService) UpdateStudent(ctx context.Context, id string, input UpdateStudentInput) error {

	if id == "" {
		return errors.New("student ID is required")
	}

	student, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	student.DateOfBirth = input.DateOfBirth
	student.Gender = input.Gender
	student.Address = input.Address
	student.AdmissionDate = input.AdmissionDate
	student.SectionID = input.SectionID
	student.FatherName = input.FatherName
	student.MotherName = input.MotherName
	student.GuardianName = input.GuardianName
	student.GuardianPhone = input.GuardianPhone
	student.GuardianRelationship = input.GuardianRelationship

	return s.repo.Update(ctx, student)
}

func (s *StudentService) DeleteStudent(ctx context.Context, id string) error {

	if id == "" {
		return errors.New("student ID is required")
	}

	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}
