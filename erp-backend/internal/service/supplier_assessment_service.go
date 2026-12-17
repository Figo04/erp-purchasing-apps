package service

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt" // ✅ TAMBAHAN
)

type supplierAssessmentService struct {
	assessmentRepo domain.SupplierAssessmentRepository
	supplierRepo   domain.SupplierRepository
}

func NewSupplierAssessmentService(
	assessmentRepo domain.SupplierAssessmentRepository,
	supplierRepo domain.SupplierRepository,
) domain.SupplierAssessmentService {
	return &supplierAssessmentService{
		assessmentRepo: assessmentRepo,
		supplierRepo:   supplierRepo,
	}
}

func (s *supplierAssessmentService) GetAllSupplierAssessments(filter domain.SupplierAssessmentFilter) ([]domain.SupplierAssessment, error) {
	assessments, err := s.assessmentRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get supplier assessments: %w", err)
	}
	return assessments, nil
}

func (s *supplierAssessmentService) GetSupplierAssessmentByID(id uuid.UUID) (*domain.SupplierAssessment, error) {
	assessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("supplier assessment not found: %w", err)
	}
	return assessment, nil
}

func (s *supplierAssessmentService) CreateSupplierAssessment(
	req *domain.CreateSupplierAssessmentRequest,
	requesterID uuid.UUID,
) (*domain.SupplierAssessment, error) {
	// Create assessment with pending status
	assessment := &domain.SupplierAssessment{
		SupplierName: req.SupplierName,
		ContactName:  req.ContactName,
		Phone:        req.Phone,
		Email:        req.Email,
		Address:      req.Address,
		RequesterID:  requesterID,
		Status:       "pending",
		Notes:        req.Notes,
	}

	err := s.assessmentRepo.Create(assessment)
	if err != nil {
		return nil, fmt.Errorf("failed to create supplier assessment: %w", err)
	}

	// Get created assessment with joined data
	createdAssessment, err := s.assessmentRepo.GetByID(assessment.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created assessment: %w", err)
	}

	return createdAssessment, nil
}

func (s *supplierAssessmentService) UpdateSupplierAssessment(
	id uuid.UUID,
	req *domain.UpdateSupplierAssessmentRequest,
) (*domain.SupplierAssessment, error) {
	// Check if assessment exists and is still pending
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("supplier assessment not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot update assessment with status: %s", existing.Status)
	}

	// Update assessment
	assessment := &domain.SupplierAssessment{
		ID:           id,
		SupplierName: req.SupplierName,
		ContactName:  req.ContactName,
		Phone:        req.Phone,
		Email:        req.Email,
		Address:      req.Address,
		Notes:        req.Notes,
	}

	err = s.assessmentRepo.Update(assessment)
	if err != nil {
		return nil, fmt.Errorf("failed to update supplier assessment: %w", err)
	}

	// Get updated assessment
	updatedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated assessment: %w", err)
	}

	return updatedAssessment, nil
}

func (s *supplierAssessmentService) DeleteSupplierAssessment(id uuid.UUID) error {
	// Check if assessment exists
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("supplier assessment not found: %w", err)
	}

	if existing.Status != "pending" {
		return fmt.Errorf("cannot delete assessment with status: %s", existing.Status)
	}

	err = s.assessmentRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete supplier assessment: %w", err)
	}

	return nil
}

func (s *supplierAssessmentService) VerifySupplierAssessment(
	id uuid.UUID,
	verifierID uuid.UUID,
	req *domain.VerifySupplierAssessmentRequest,
) (*domain.SupplierAssessment, error) {
	// Check if assessment exists and is pending
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("supplier assessment not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot verify assessment with status: %s", existing.Status)
	}

	// Update status to verified
	err = s.assessmentRepo.UpdateStatus(id, "verified", &verifierID, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to verify supplier assessment: %w", err)
	}

	// Get updated assessment
	verifiedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified assessment: %w", err)
	}

	return verifiedAssessment, nil
}

// ApproveSupplierAssessment dengan login credentials
func (s *supplierAssessmentService) ApproveSupplierAssessment(
	id uuid.UUID,
	approverID uuid.UUID,
	req *domain.ApproveSupplierAssessmentRequest,
) (*domain.SupplierAssessment, *domain.Supplier, error) {
	// Check if assessment exists and is verified
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, nil, fmt.Errorf("supplier assessment not found: %w", err)
	}

	if existing.Status != "verified" {
		return nil, nil, fmt.Errorf("cannot approve assessment with status: %s (must be verified first)", existing.Status)
	}

	// Validate: check if supplier code already exists
	existingSupplier, _ := s.supplierRepo.GetByCode(req.SupplierCode)
	if existingSupplier != nil {
		return nil, nil, fmt.Errorf("supplier with code '%s' already exists", req.SupplierCode)
	}

	// if can_login = true, auth_email and password must be provided
	if req.CanLogin {
		if req.AuthEmail == nil || *req.AuthEmail == "" {
			return nil, nil, fmt.Errorf("auth_email is required when can_login is true")
		}
		if req.Password == nil || *req.Password == "" {
			return nil, nil, fmt.Errorf("password is required when can_login is true")
		}

		// Check if auth_email already exists
		existingAuthEmail, _ := s.supplierRepo.GetByAuthEmail(*req.AuthEmail)
		if existingAuthEmail != nil {
			return nil, nil, fmt.Errorf("auth email '%s' already exists", *req.AuthEmail)
		}
	}

	// Hash password if provided
	var passwordHash *string
	if req.Password != nil && *req.Password != "" {
		hashedBytes, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to hash password: %w", err)
		}
		hashStr := string(hashedBytes)
		passwordHash = &hashStr
	}

	// Create supplier in master_supplier (with login credentials)
	supplier := &domain.Supplier{
		SupplierCode: req.SupplierCode,
		Name:         existing.SupplierName,
		ContactName:  existing.ContactName,
		Phone:        existing.Phone,
		Email:        existing.Email,
		Address:      existing.Address,
		AuthEmail:    req.AuthEmail,    
		PasswordHash: passwordHash,     
		CanLogin:     req.CanLogin,     
		IsActive:     true,
	}

	err = s.supplierRepo.Create(supplier)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create supplier: %w", err)
	}

	// Update assessment status to approved
	err = s.assessmentRepo.UpdateStatus(id, "approved", nil, &approverID, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to approve supplier assessment: %w", err)
	}

	// Get updated assessment
	approvedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get approved assessment: %w", err)
	}

	// Get created supplier
	createdSupplier, err := s.supplierRepo.GetByID(supplier.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get created supplier: %w", err)
	}

	return approvedAssessment, createdSupplier, nil
}

func (s *supplierAssessmentService) RejectSupplierAssessment(
	id uuid.UUID,
	rejectorID uuid.UUID,
	req *domain.RejectAssessmentRequest,
) (*domain.SupplierAssessment, error) {
	// Check if assessment exists
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("supplier assessment not found: %w", err)
	}

	if existing.Status == "approved" || existing.Status == "rejected" {
		return nil, fmt.Errorf("cannot reject assessment with status: %s", existing.Status)
	}

	// Update status to rejected
	err = s.assessmentRepo.UpdateStatus(id, "rejected", nil, nil, &req.RejectionReason)
	if err != nil {
		return nil, fmt.Errorf("failed to reject supplier assessment: %w", err)
	}

	// Get updated assessment
	rejectedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get rejected assessment: %w", err)
	}

	return rejectedAssessment, nil
}