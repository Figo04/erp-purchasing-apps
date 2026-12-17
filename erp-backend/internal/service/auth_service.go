package service

import (
	"erp-backend/config"
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	authRepo     domain.AuthRepository
	userRepo     domain.UserRepository
	supplierRepo domain.SupplierRepository 
	cfg          *config.Config
}

func NewAuthService(
	authRepo domain.AuthRepository,
	userRepo domain.UserRepository,
	supplierRepo domain.SupplierRepository, 
	cfg *config.Config,
) domain.AuthService {
	return &authService{
		authRepo:     authRepo,
		userRepo:     userRepo,
		supplierRepo: supplierRepo, 
		cfg:          cfg,
	}
}

func (s *authService) Register(req *domain.CreateUserRequest) (*domain.LoginResponse, error) {
	// Check if email already exists
	existingEmail, _ := s.userRepo.GetByEmail(req.Email)
	if existingEmail != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Check if username already exists
	existingUsername, _ := s.userRepo.GetByUsername(req.Username)
	if existingUsername != nil {
		return nil, fmt.Errorf("username already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create auth user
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

	// GenerateToken
	token, err := utils.GenerateToken(user.ID, user.Email, user.Role, s.cfg.JWT.Secret, s.cfg.JWT.Expiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &domain.LoginResponse{
		Token: token,
		User:  user,
		Role:  user.Role,
	}, nil
}

func (s *authService) Login(req *domain.LoginRequest) (*domain.LoginResponse, error) {
	// ============================================
	// TRY INTERNAL USER LOGIN FIRST
	// ============================================
	authUser, err := s.authRepo.GetAuthUserByEmail(req.Email)
	
	if err == nil && authUser != nil {
		// Internal user found, validate password
		err = s.authRepo.ValidatePassword(authUser.PasswordHash, req.Password)
		if err != nil {
			return nil, fmt.Errorf("invalid email or password")
		}

		// Get user details
		user, err := s.userRepo.GetByAuthID(authUser.ID)
		if err != nil {
			return nil, fmt.Errorf("user not found")
		}

		// Check if user is active
		if !user.IsActive {
			return nil, fmt.Errorf("user account is deactivated")
		}

		// Generate token
		token, err := utils.GenerateToken(user.ID, user.Email, user.Role, s.cfg.JWT.Secret, s.cfg.JWT.Expiration)
		if err != nil {
			return nil, fmt.Errorf("failed to generate token: %w", err)
		}

		return &domain.LoginResponse{
			Token: token,
			User:  user,
			Role:  user.Role,
		}, nil
	}

	// ============================================
	//  IF NOT INTERNAL USER, TRY SUPPLIER LOGIN
	// ============================================
	supplier, err := s.supplierRepo.GetByAuthEmail(req.Email)
	
	if err == nil && supplier != nil {
		// Check if supplier can login
		if !supplier.CanLogin {
			return nil, fmt.Errorf("supplier account is not authorized to login")
		}

		// Check if supplier is active
		if !supplier.IsActive {
			return nil, fmt.Errorf("supplier account is deactivated")
		}

		// Check if supplier has password set
		if supplier.PasswordHash == nil || *supplier.PasswordHash == "" {
			return nil, fmt.Errorf("supplier password not set. Contact administrator")
		}

		// Validate password
		err = bcrypt.CompareHashAndPassword([]byte(*supplier.PasswordHash), []byte(req.Password))
		if err != nil {
			return nil, fmt.Errorf("invalid email or password")
		}

		// Generate token with role "supplier"
		token, err := utils.GenerateToken(supplier.ID, *supplier.AuthEmail, "supplier", s.cfg.JWT.Secret, s.cfg.JWT.Expiration)
		if err != nil {
			return nil, fmt.Errorf("failed to generate token: %w", err)
		}

		return &domain.LoginResponse{
			Token:    token,
			Supplier: supplier,
			Role:     "supplier",
		}, nil
	}

	// ============================================
	// NO USER OR SUPPLIER FOUND
	// ============================================
	return nil, fmt.Errorf("invalid email or password")
}

func (s *authService) ValidateToken(token string) (*domain.User, error) {
	claims, err := utils.ValidateToken(token, s.cfg.JWT.Secret)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if claims.Role == "supplier" {
		// Return dummy user dengan role supplier
		// Atau bisa throw error "supplier not allowed here"
		return &domain.User{
			ID:    claims.UserID,
			Email: claims.Email,
			Role:  "supplier",
		}, nil
	}

	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return &user.User, nil
}