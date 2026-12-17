package service

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type supplierService struct {
	supplierRepo domain.SupplierRepository
}

func NewSupplierService(supplierRepo domain.SupplierRepository) domain.SupplierService {
	return &supplierService{
		supplierRepo: supplierRepo,
	}
}

func (s *supplierService) GetAllSuppliers(filter domain.SupplierFilter) ([]domain.Supplier, error) {
	return s.supplierRepo.GetAll(filter)
}

func (s *supplierService) GetSupplierByID(id uuid.UUID) (*domain.Supplier, error) {
	return s.supplierRepo.GetByID(id)
}

func (s *supplierService) CreateSupplier(req *domain.CreateSupplierRequest) (*domain.Supplier, error) {
	// Check if supplier code already exists
	existing, _ := s.supplierRepo.GetByCode(req.SupplierCode)
	if existing != nil {
		return nil, fmt.Errorf("supplier code already exists")
	}

	if req.AuthEmail != nil && *req.AuthEmail != "" {
		existingEmail, _ := s.supplierRepo.GetByAuthEmail(*req.AuthEmail)
		if existingEmail != nil {
			return nil, fmt.Errorf("auth email already exists")
		}
	}

	var passwordHash *string
	if req.Password != nil && *req.Password != "" {
		hashedBytes, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		hashStr := string(hashedBytes)
		passwordHash = &hashStr
	}

	supplier := &domain.Supplier{
		SupplierCode: req.SupplierCode,
		Name:         req.Name,
		ContactName:  req.ContactName,
		Phone:        req.Phone,
		Email:        req.Email,
		Address:      req.Address,
		AuthEmail:    req.AuthEmail,
		PasswordHash: passwordHash, 
		CanLogin:     req.CanLogin,
		IsActive:     true,
	}

	err := s.supplierRepo.Create(supplier)
	if err != nil {
		return nil, fmt.Errorf("failed to create supplier: %w", err)
	}

	return supplier, nil
}

func (s *supplierService) UpdateSupplier(id uuid.UUID, req *domain.UpdateSupplierRequest) (*domain.Supplier, error) {
	// Get existing supplier
	supplier, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("supplier not found")
	}

	if req.AuthEmail != nil && *req.AuthEmail != "" {
		if supplier.AuthEmail == nil || *supplier.AuthEmail != *req.AuthEmail {
			existingEmail, _ := s.supplierRepo.GetByAuthEmail(*req.AuthEmail)
			if existingEmail != nil && existingEmail.ID != id {
				return nil, fmt.Errorf("auth email already exists")
			}
		}
	}

	if req.Password != nil && *req.Password != "" {
		hashedBytes, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		hashStr := string(hashedBytes)
		supplier.PasswordHash = &hashStr
	}

	// Update fields
	supplier.Name = req.Name
	supplier.ContactName = req.ContactName
	supplier.Phone = req.Phone
	supplier.Email = req.Email
	supplier.Address = req.Address
	supplier.AuthEmail = req.AuthEmail
	supplier.CanLogin = req.CanLogin
	supplier.IsActive = req.IsActive

	err = s.supplierRepo.Update(supplier)
	if err != nil {
		return nil, fmt.Errorf("failed to update supplier: %w", err)
	}

	return supplier, nil
}

func (s *supplierService) DeleteSupplier(id uuid.UUID) error {
	return s.supplierRepo.Delete(id)
}