package service

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo     domain.UserRepository
	authRepo     domain.AuthRepository
	divisionRepo domain.DivisionRepository
}

func NewUserService(userRepo domain.UserRepository, authRepo domain.AuthRepository, divisionRepo domain.DivisionRepository) domain.UserService {
	return &userService{
		userRepo:     userRepo,
		authRepo:     authRepo,
		divisionRepo: divisionRepo,
	}
}

func (s *userService) GetAllUsers(filter domain.UserFilter) ([]domain.UserWithDivision, error) {
	users, err := s.userRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}
	return users, nil
}

func (s *userService) GetUserByID(id uuid.UUID) (*domain.UserWithDivision, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return user, nil
}

func (s *userService) CreateUser(req *domain.CreateUserRequest) (*domain.User, error) {
	// Validate: check if email already exists
	existingEmail, _ := s.userRepo.GetByEmail(req.Email)
	if existingEmail != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Validate: check if username already exists
	existingUsername, _ := s.userRepo.GetByUsername(req.Username)
	if existingUsername != nil {
		return nil, fmt.Errorf("username already exists")
	}

	// Validate: check if division exists (if provided)
	if req.DivisionID != nil {
		_, err := s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create auth CreateUser
	authID, err := s.authRepo.CreateAuthUser(req.Email, string(hashedPassword))
	if err != nil {
		return nil, fmt.Errorf("failed to create auth user: %w", err)
	}

	// Create user
	user := &domain.User{
		AuthID:     authID,
		Username:   req.Username,
		Email:      req.Email,
		FullName:   req.FullName,
		Role:       req.Role,
		DivisionID: req.DivisionID,
		IsActive:   true,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *userService) UpdateUser(id uuid.UUID, req *domain.UpdateUserRequest) (*domain.User, error) {
	// Check if user exist
	existing, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Validate: check if division exists (if provided)
	if req.DivisionID != nil {
		_, err := s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// Update user
	user := &domain.User{
		ID:         id,
		AuthID:     existing.AuthID,
		Username:   existing.Username,
		Email:      existing.Email,
		FullName:   req.FullName,
		Role:       req.Role,
		DivisionID: req.DivisionID,
		IsActive:   req.IsActive,
	}

	err = s.userRepo.Update(user)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

func (s *userService) DeleteUser(id uuid.UUID) error {
	// Check if user exists
	_, err := s.userRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	err = s.userRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}
