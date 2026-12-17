package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type productAssessmentService struct {
	assessmentRepo domain.ProductAssessmentRepository
	productRepo    domain.ProductRepository
	categoryRepo   domain.CategoryRepository
	productService domain.ProductService
	supplierRepo   domain.SupplierRepository
	divisionRepo   domain.DivisionRepository
}

func NewProductAssessmentService(
	assessmentRepo domain.ProductAssessmentRepository,
	productRepo domain.ProductRepository,
	categoryRepo domain.CategoryRepository,
	productService domain.ProductService,
	supplierRepo domain.SupplierRepository,
	divisionRepo domain.DivisionRepository,
) domain.ProductAssessmentService {
	return &productAssessmentService{
		assessmentRepo: assessmentRepo,
		productRepo:    productRepo,
		categoryRepo:   categoryRepo,
		productService: productService,
		supplierRepo:   supplierRepo,
		divisionRepo:   divisionRepo,
	}
}

// ============================================
// HELPER: Validate Sub-Category Only
// ============================================

func (s *productAssessmentService) validateSubCategory(categoryID uuid.UUID) error {
	category, err := s.categoryRepo.GetByID(categoryID)
	if err != nil {
		return fmt.Errorf("category not found")
	}

	// Check if this is a parent category
	if category.ParentID == nil {
		return fmt.Errorf("please select a sub-category (e.g., 1.1 Bahan Baku, 2.3 Mesin, etc.), not parent category '%s'", category.Name)
	}

	// Additional validation: check if code contains dot (sub-category pattern)
	if !strings.Contains(category.Code, ".") {
		return fmt.Errorf("invalid category selection, please choose a specific sub-category")
	}

	return nil
}

// ============================================
// HELPER: Auto-Generate Product Code
// ============================================

func (s *productAssessmentService) generateProductCode(categoryID uuid.UUID) (string, error) {
	// Get category
	category, err := s.categoryRepo.GetByID(categoryID)
	if err != nil {
		return "", fmt.Errorf("category not found: %w", err)
	}

	// Get last product with same category
	lastProduct, err := s.productRepo.GetLastProductByCategory(categoryID)

	var seqNumber int

	if err != nil || lastProduct == nil {
		// No existing product in this category, start from 001
		seqNumber = 1
	} else {
		// Extract sequential number from last product code
		// Format: "PROD-1.1-005" -> ["PROD", "1.1", "005"]
		parts := strings.Split(lastProduct.ProductCode, "-")

		if len(parts) >= 3 {
			// Get last part (sequential number)
			lastSeqStr := parts[len(parts)-1]

			// Convert to int and increment
			lastSeq, err := strconv.Atoi(lastSeqStr)
			if err != nil {
				// If parsing fails, start from 1
				seqNumber = 1
			} else {
				seqNumber = lastSeq + 1
			}
		} else {
			// Invalid format, start from 1
			seqNumber = 1
		}
	}

	// Generate code: PROD-{CATEGORY_CODE}-{SEQ}
	// Example: PROD-1.1-001, PROD-2.3-015
	productCode := fmt.Sprintf("PROD-%s-%03d", category.Code, seqNumber)

	return productCode, nil
}

// ============================================
// SERVICE METHODS
// ============================================

func (s *productAssessmentService) GetAllProductAssessments(filter domain.ProductAssessmentFilter) ([]domain.ProductAssessment, error) {
	assessments, err := s.assessmentRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get product assessments: %w", err)
	}
	return assessments, nil
}

func (s *productAssessmentService) GetProductAssessmentByID(id uuid.UUID) (*domain.ProductAssessment, error) {
	assessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product assessment not found: %w", err)
	}
	return assessment, nil
}

func (s *productAssessmentService) CreateProductAssessment(
	req *domain.CreateProductAssessmentRequest,
	requesterID uuid.UUID,
) (*domain.ProductAssessment, error) {
	// Validate: must select sub-category only
	err := s.validateSubCategory(req.CategoryID)
	if err != nil {
		return nil, err
	}

	// Validate supplier exists
	_, err = s.supplierRepo.GetByID(req.SupplierID)
	if err != nil {
		return nil, fmt.Errorf("supplier not found")
	}

	// Validate division if provided
	if req.DivisionID != nil {
		_, err = s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// Validate price
	if req.UnitPrice <= 0 {
		return nil, fmt.Errorf("unit price must be greater than 0")
	}

	// Create assessment with pending status
	assessment := &domain.ProductAssessment{
		ProductName:    req.ProductName,
		CategoryID:     req.CategoryID,
		DivisionID:     req.DivisionID,
		Unit:           req.Unit,
		Description:    req.Description,
		Specifications: req.Specifications,
		SupplierID:     req.SupplierID,
		UnitPrice:      req.UnitPrice,
		RequesterID:    requesterID,
		Status:         "pending",
		Notes:          req.Notes,
	}

	err = s.assessmentRepo.Create(assessment)
	if err != nil {
		return nil, fmt.Errorf("failed to create product assessment: %w", err)
	}

	// Get created assessment with joined data
	createdAssessment, err := s.assessmentRepo.GetByID(assessment.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created assessment: %w", err)
	}

	return createdAssessment, nil
}

func (s *productAssessmentService) UpdateProductAssessment(
	id uuid.UUID,
	req *domain.UpdateProductAssessmentRequest,
) (*domain.ProductAssessment, error) {
	// Check if assessment exists and is still pending
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product assessment not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot update assessment with status: %s", existing.Status)
	}

	// Validate: check if category exists
	err = s.validateSubCategory(req.CategoryID)
	if err != nil {
		return nil, err
	}

	// Update assessment
	assessment := &domain.ProductAssessment{
		ID:             id,
		ProductName:    req.ProductName,
		CategoryID:     req.CategoryID,
		Unit:           req.Unit,
		Description:    req.Description,
		Specifications: req.Specifications,
		Notes:          req.Notes,
	}

	err = s.assessmentRepo.Update(assessment)
	if err != nil {
		return nil, fmt.Errorf("failed to update product assessment: %w", err)
	}

	// Get updated assessment
	updatedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated assessment: %w", err)
	}

	return updatedAssessment, nil
}

func (s *productAssessmentService) DeleteProductAssessment(id uuid.UUID) error {
	// Check if assessment exists
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("product assessment not found: %w", err)
	}

	if existing.Status != "pending" {
		return fmt.Errorf("cannot delete assessment with status: %s", existing.Status)
	}

	err = s.assessmentRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete product assessment: %w", err)
	}

	return nil
}

func (s *productAssessmentService) VerifyProductAssessment(
	id uuid.UUID,
	verifierID uuid.UUID,
	req *domain.VerifyProductAssessmentRequest,
) (*domain.ProductAssessment, error) {
	// Check if assessment exists and is pending
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product assessment not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot verify assessment with status: %s", existing.Status)
	}

	// Update status to verified
	err = s.assessmentRepo.UpdateStatus(id, "verified", &verifierID, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to verify product assessment: %w", err)
	}

	// Get updated assessment
	verifiedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified assessment: %w", err)
	}

	return verifiedAssessment, nil
}

func (s *productAssessmentService) ApproveProductAssessment(
	id uuid.UUID,
	approverID uuid.UUID,
	req *domain.ApproveProductAssessmentRequest,
) (*domain.ProductAssessment, *domain.Product, error) {
	// Check if assessment exists and is verified
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, nil, fmt.Errorf("product assessment not found: %w", err)
	}

	if existing.Status != "verified" {
		return nil, nil, fmt.Errorf("cannot approve assessment with status: %s (must be verified first)", existing.Status)
	}

	if existing.DivisionID == nil {
		return nil, nil, fmt.Errorf("division is required to generate product code")
	}

	// ============================================
	// AUTO-GENERATE PRODUCT CODE
	// ============================================
	var productCode string

	if req.ProductCode != nil && *req.ProductCode != "" {
		// Manual code provided
		productCode = *req.ProductCode
	} else {
		// Auto-generate with category + division
		generatedCode, err := s.productService.GenerateProductCodeSuggestion(
			existing.CategoryID,
			*existing.DivisionID, // Use division from assessment
		)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to generate product code: %w", err)
		}
		productCode = generatedCode
	}

	// Validate: check if product code already exists
	existingProduct, _ := s.productRepo.GetByCode(productCode)
	if existingProduct != nil {
		return nil, nil, fmt.Errorf("product with code '%s' already exists", productCode)
	}

	// ============================================
	// CREATE PRODUCT IN MASTER TABLE
	// ============================================
	product := &domain.Product{
		ProductCode:    productCode,
		Name:           existing.ProductName,
		CategoryID:     existing.CategoryID,
		Unit:           existing.Unit,
		Description:    existing.Description,
		Specifications: existing.Specifications,
		SupplierID:     existing.SupplierID,
		UnitPrice:      existing.UnitPrice,
		IsActive:       true,
	}

	err = s.productRepo.Create(product)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create product: %w", err)
	}

	// ============================================
	// UPDATE ASSESSMENT STATUS TO APPROVED
	// ============================================
	err = s.assessmentRepo.UpdateStatus(id, "approved", nil, &approverID, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to approve product assessment: %w", err)
	}

	// Get updated assessment
	approvedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get approved assessment: %w", err)
	}

	// Get created product with category name
	createdProduct, err := s.productRepo.GetByID(product.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get created product: %w", err)
	}

	return approvedAssessment, createdProduct, nil
}

func (s *productAssessmentService) RejectProductAssessment(
	id uuid.UUID,
	rejectorID uuid.UUID,
	req *domain.RejectAssessmentRequest,
) (*domain.ProductAssessment, error) {
	// Check if assessment exists
	existing, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product assessment not found: %w", err)
	}

	if existing.Status == "approved" || existing.Status == "rejected" {
		return nil, fmt.Errorf("cannot reject assessment with status: %s", existing.Status)
	}

	// Update status to rejected
	err = s.assessmentRepo.UpdateStatus(id, "rejected", nil, nil, &req.RejectionReason)
	if err != nil {
		return nil, fmt.Errorf("failed to reject product assessment: %w", err)
	}

	// Get updated assessment
	rejectedAssessment, err := s.assessmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get rejected assessment: %w", err)
	}

	return rejectedAssessment, nil
}
