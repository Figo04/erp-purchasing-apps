package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// PRODUCT ENTITY
// ============================================

type Product struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	ProductCode    string     `db:"product_code" json:"product_code"`
	Name           string     `db:"name" json:"name"`
	CategoryID     uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName   string     `db:"category_name" json:"category_name,omitempty"`
	SupplierID     uuid.UUID  `db:"supplier_id" json:"supplier_id"`
	SupplierCode   string     `db:"supplier_code" json:"supplier_code,omitempty"`
	SupplierName   string     `db:"supplier_name" json:"supplier_name,omitempty"`
	DivisionID     *uuid.UUID `db:"division_id" json:"division_id"`
	DivisionCode   string     `db:"division_code" json:"division_code"`
	DivisionName   string     `db:"division_name" json:"division_name"`
	UnitPrice      float64    `db:"unit_price" json:"unit_price"`
	Unit           string     `db:"unit" json:"unit"`
	Description    *string    `db:"description" json:"description,omitempty"`
	Specifications *string    `db:"specifications" json:"specifications,omitempty"`
	IsActive       bool       `db:"is_active" json:"is_active"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreateProductRequest struct {
	ProductCode    string     `json:"product_code" binding:"required"`
	Name           string     `json:"name" binding:"required"`
	CategoryID     uuid.UUID  `json:"category_id" binding:"required"`
	SupplierID     uuid.UUID  `json:"supplier_id" binding:"required"`
	DivisionID     *uuid.UUID `json:"division_id"`
	UnitPrice      float64    `json:"unit_price" binding:"required,min=0"`
	Unit           string     `json:"unit" binding:"required"`
	Description    *string    `json:"description"`
	Specifications *string    `json:"specifications"`
}

type UpdateProductRequest struct {
	Name           string     `json:"name" binding:"required"`
	CategoryID     uuid.UUID  `json:"category_id" binding:"required"`
	SupplierID     uuid.UUID  `json:"supplier_id" binding:"required"`
	DivisionID     *uuid.UUID `json:"division_id"`
	UnitPrice      float64    `json:"unit_price" binding:"required,min=0"`
	Unit           string     `json:"unit" binding:"required"`
	Description    *string    `json:"description"`
	Specifications *string    `json:"specifications"`
	IsActive       bool       `json:"is_active"`
}

// ============================================
// FILTERS
// ============================================

type ProductFilter struct {
	CategoryID *uuid.UUID
	SupplierID *uuid.UUID //
	Search     *string
	IsActive   *bool
}

// ============================================
// REPOSITORY INTERFACE
// ============================================

type ProductRepository interface {
	GetAll(filter ProductFilter) ([]Product, error)
	GetByID(id uuid.UUID) (*Product, error)
	GetByCode(code string) (*Product, error)
	GetByName(name string) (*Product, error)
	GetLastProductByCategory(categoryID uuid.UUID) (*Product, error)
	GetBySupplier(supplierID uuid.UUID) ([]Product, error)
	GetLastSequenceByCombo(categoryID, divisionID uuid.UUID) (int, error)
	HasLPBHistory(productID uuid.UUID) (bool, error)
	Update(product *Product) error
	Create(product *Product) error
	Delete(id uuid.UUID) error
}

// ============================================
// SERVICE INTERFACE
// ============================================

type ProductService interface {
	GetAllProducts(filter ProductFilter) ([]Product, error)
	GetProductByID(id uuid.UUID) (*Product, error)
	GetProductByCode(code string) (*Product, error)
	GetProductByName(name string) (*Product, error)
	CheckProductNameExists(name string) (bool, *Product, error)
	GetProductsBySupplier(supplierID uuid.UUID) ([]Product, error)
	CreateProduct(req *CreateProductRequest) (*Product, error)
	UpdateProduct(id uuid.UUID, req *UpdateProductRequest) (*Product, error)
	DeleteProduct(id uuid.UUID) error
	GenerateProductCodeSuggestion(categoryID, divisionID uuid.UUID) (string, error)
	ValidateProductCode(code string) (bool, error)
}
