package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/lj-soares-eng/go-api/internal/dto"
	"github.com/lj-soares-eng/go-api/internal/model"
	"github.com/lj-soares-eng/go-api/internal/repository"
)

var ErrValidation = errors.New("validation error")

type UserStore interface {
	List(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id int64) (model.User, error)
	Create(ctx context.Context, user model.User) (model.User, error)
	Update(ctx context.Context, user model.User) (model.User, error)
	Delete(ctx context.Context, id int64) error
}

type UserService struct {
	repo UserStore
}

func NewUserService(repo UserStore) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) List(ctx context.Context) ([]dto.UserResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return dto.ToUserResponses(users), nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (dto.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return dto.ToUserResponse(user), nil
}

func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (dto.UserResponse, error) {
	if err := validateCreate(req); err != nil {
		return dto.UserResponse{}, fmt.Errorf("%w: %s", ErrValidation, err.Error())
	}

	role := model.RoleUser
	if req.Role != "" {
		role = model.Role(strings.ToUpper(req.Role))
		if !role.Valid() {
			return dto.UserResponse{}, fmt.Errorf("%w: role must be USER or ADMIN", ErrValidation)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserResponse{}, fmt.Errorf("hash password: %w", err)
	}

	user := model.User{
		Name:     strings.TrimSpace(req.Name),
		Email:    strings.ToLower(strings.TrimSpace(req.Email)),
		Password: string(hash),
		Role:     role,
	}

	created, err := s.repo.Create(ctx, user)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return dto.ToUserResponse(created), nil
}

func (s *UserService) Update(ctx context.Context, id int64, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return dto.UserResponse{}, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return dto.UserResponse{}, fmt.Errorf("%w: name is required", ErrValidation)
		}
		existing.Name = name
	}
	if req.Email != nil {
		email := strings.ToLower(strings.TrimSpace(*req.Email))
		if err := validateEmail(email); err != nil {
			return dto.UserResponse{}, fmt.Errorf("%w: %s", ErrValidation, err.Error())
		}
		existing.Email = email
	}
	if req.Password != nil {
		password := strings.TrimSpace(*req.Password)
		if len(password) < 8 {
			return dto.UserResponse{}, fmt.Errorf("%w: password must be at least 8 characters", ErrValidation)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return dto.UserResponse{}, fmt.Errorf("hash password: %w", err)
		}
		existing.Password = string(hash)
	}
	if req.Role != nil {
		role := model.Role(strings.ToUpper(*req.Role))
		if !role.Valid() {
			return dto.UserResponse{}, fmt.Errorf("%w: role must be USER or ADMIN", ErrValidation)
		}
		existing.Role = role
	}

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return dto.ToUserResponse(updated), nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func validateCreate(req dto.CreateUserRequest) error {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("name is required")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := validateEmail(email); err != nil {
		return err
	}
	if strings.TrimSpace(req.Password) == "" {
		return errors.New("password is required")
	}
	if len(req.Password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("email must be valid")
	}
	return nil
}

// Ensure repository satisfies UserStore at compile time.
var _ UserStore = (*repository.UserRepository)(nil)
