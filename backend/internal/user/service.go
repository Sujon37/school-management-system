package user

import (
	"context"
	"errors"
	"strings"

	"github.com/Sujon37/school-management-system/internal/auth"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"
)

var (
	ErrInvalidRole            = errors.New("invalid user role")
	ErrInvalidInput           = errors.New("name, email, and password are required")
	ErrEmailExists            = errors.New("email already exists")
	ErrCannotDeactivateAdmin  = errors.New("cannot deactivate admin account")
)

type CreateUserInput struct {
	Name     string
	Email    string
	Password string
	Role     string
}

type UserService struct {
	userRepo *auth.UserRepository
}

func NewUserService(userRepo *auth.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) CreateUser(ctx context.Context, input CreateUserInput) (*auth.User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if input.Name == "" || input.Email == "" || input.Password == "" {
		return nil, ErrInvalidInput
	}

	if input.Role != "teacher" && input.Role != "student" {
		return nil, ErrInvalidRole
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	newUser := &auth.User{
		ID:           uuid.NewString(),
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: string(hashPassword),
		Role:         input.Role,
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, newUser); err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == 2067 {
			return nil, ErrEmailExists
		}
		return nil, err
	}

	return newUser, nil
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]auth.User, error) {
	return s.userRepo.GetAll(ctx)
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*auth.User, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	return s.userRepo.GetByID(ctx, id)
}

func (s *UserService) UpdateUserStatus(ctx context.Context, id string, isActive bool) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("user ID is required")
	}

	existingUser, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existingUser.Role == "admin" && !isActive {
		return ErrCannotDeactivateAdmin
	}

	return s.userRepo.UpdateStatus(ctx, id, isActive)
}