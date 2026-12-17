package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type productService struct {
	productRepo  domain.ProductRepository
	categoryRepo domain.CategoryRepository
	supplierRepo domain.SupplierRepository
	divisionRepo domain.DivisionRepository
}

func NewProductService(
	productRepo domain.ProductRepository,
	categoryRepo domain.CategoryRepository,
	supplierRepo domain.SupplierRepository,
	divisionRepo domain.DivisionRepository,
) domain.ProductService {
	return &productService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		supplierRepo: supplierRepo,
		divisionRepo: divisionRepo,
	}
}

func (s *productService) GetAllProducts(filter domain.ProductFilter) ([]domain.Product, error) {
	products, err := s.productRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get all products: %w", err)
	}
	return products, nil
}

func (s *productService) GetProductByID(id uuid.UUID) (*domain.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}
	return product, nil
}

func (s *productService) GetProductByCode(code string) (*domain.Product, error) {
	product, err := s.productRepo.GetByCode(code)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}
	return product, nil
}

// Get products by supplier
func (s *productService) GetProductsBySupplier(supplierID uuid.UUID) ([]domain.Product, error) {
	// Validate supplier exists
	_, err := s.supplierRepo.GetByID(supplierID)
	if err != nil {
		return nil, fmt.Errorf("supplier not found")
	}

	products, err := s.productRepo.GetBySupplier(supplierID)
	if err != nil {
		return nil, fmt.Errorf("failed to get products by supplier: %w", err)
	}
	return products, nil
}

func (s *productService) CreateProduct(req *domain.CreateProductRequest) (*domain.Product, error) {
	// Validate: check if product code already exists
	existing, _ := s.productRepo.GetByCode(req.ProductCode)
	if existing != nil {
		return nil, fmt.Errorf("product with code '%s' already exists", req.ProductCode)
	}

	// Validate: check if category exists
	_, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("category not found")
	}

	// NEW: Validate supplier exists
	_, err = s.supplierRepo.GetByID(req.SupplierID)
	if err != nil {
		return nil, fmt.Errorf("supplier not found")
	}

	// Validate unit price
	if req.UnitPrice < 0 {
		return nil, fmt.Errorf("unit price cannot be negative")
	}

	// Validate division if provided
	if req.DivisionID != nil {
		_, err := s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// Create product
	product := &domain.Product{
		ProductCode:    req.ProductCode,
		Name:           req.Name,
		CategoryID:     req.CategoryID,
		SupplierID:     req.SupplierID,
		DivisionID:     req.DivisionID,
		UnitPrice:      req.UnitPrice,
		Unit:           req.Unit,
		Description:    req.Description,
		Specifications: req.Specifications,
		IsActive:       true,
	}

	err = s.productRepo.Create(product)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Get created product with relations (category, supplier)
	createdProduct, err := s.productRepo.GetByID(product.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created product: %w", err)
	}

	return createdProduct, nil
}

func (s *productService) UpdateProduct(id uuid.UUID, req *domain.UpdateProductRequest) (*domain.Product, error) {
	// Check if product exists
	existing, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Validate: check if category exists
	_, err = s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("category not found")
	}

	_, err = s.supplierRepo.GetByID(req.SupplierID)
	if err != nil {
		return nil, fmt.Errorf("supplier not found")
	}

	if req.UnitPrice < 0 {
		return nil, fmt.Errorf("unit price cannot be negative")
	}

	// Validate division if provided
	if req.DivisionID != nil {
		_, err := s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// Update Product
	product := &domain.Product{
		ID:             id,
		ProductCode:    existing.ProductCode,
		Name:           req.Name,
		CategoryID:     req.CategoryID,
		SupplierID:     req.SupplierID,
		DivisionID:     req.DivisionID,
		UnitPrice:      req.UnitPrice,
		Unit:           req.Unit,
		Description:    req.Description,
		Specifications: req.Specifications,
		IsActive:       req.IsActive,
	}

	err = s.productRepo.Update(product)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// Get updated product with relations
	updatedProduct, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated product: %w", err)
	}

	return updatedProduct, nil
}

func (s *productService) DeleteProduct(id uuid.UUID) error {
	// 1. Check if product exists
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("product not found: %w", err)
	}

	// 2. Check if product has LPB history
	hasHistory, err := s.productRepo.HasLPBHistory(id)
	if err != nil {
		return fmt.Errorf("failed to check product history: %w", err)
	}

	if hasHistory {
		return fmt.Errorf(
			"cannot delete product '%s' (code: %s) because it has purchase history. "+
				"This product has been received in LPB records and must be kept for audit purposes. "+
				"If you want to stop using this product, please set it to 'Inactive' instead",
			product.Name,
			product.ProductCode,
		)
	}

	// 3. If no history, proceed with hard delete
	err = s.productRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	return nil
}

// GetProductByName - Get product by name
func (s *productService) GetProductByName(name string) (*domain.Product, error) {
	product, err := s.productRepo.GetByName(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get product by name: %w", err)
	}
	return product, nil
}

// CheckProductNameExists - Check if product name exists (returns bool + existing product if found)
func (s *productService) CheckProductNameExists(name string) (bool, *domain.Product, error) {
	product, err := s.productRepo.GetByName(name)
	if err != nil {
		return false, nil, fmt.Errorf("failed to check product name: %w", err)
	}

	if product == nil {
		return false, nil, nil // Name available
	}

	return true, product, nil // Name already exists
}

// GenerateProductCodeSuggestion - Generate product code based on category + division
func (s *productService) GenerateProductCodeSuggestion(categoryID, divisionID uuid.UUID) (string, error) {
	// 1. Validate category exists
	category, err := s.categoryRepo.GetByID(categoryID)
	if err != nil {
		return "", fmt.Errorf("category not found")
	}

	// 2. Validate division exists (assuming you have divisionRepo)
	// If not, you need to inject it in NewProductService
	division, err := s.divisionRepo.GetByID(divisionID)
	if err != nil {
		return "", fmt.Errorf("division not found")
	}

	// 3. Get last sequence with same category + division combination
	lastSeq, err := s.productRepo.GetLastSequenceByCombo(categoryID, divisionID)
	if err != nil {
		// If error, start from 0
		lastSeq = 0
	}

	// 4. Generate new sequence number
	newSeq := lastSeq + 1

	// 5. Format product code: PROD-{category_code}-{division_code}-{seq}
	productCode := fmt.Sprintf("PROD-%s-%s-%03d",
		category.Code,
		division.DivisionCode,
		newSeq,
	)

	return productCode, nil
}

// ValidateProductCode - Validate if product code already exists
func (s *productService) ValidateProductCode(code string) (bool, error) {
	existing, err := s.productRepo.GetByCode(code)
	if err != nil {
		// If error contains "no rows", code is available
		if strings.Contains(err.Error(), "no rows") {
			return true, nil // Code is available
		}
		return false, err
	}

	// If product found, code is taken
	if existing != nil {
		return false, nil // Code is NOT available
	}

	return true, nil // Code is available
}
