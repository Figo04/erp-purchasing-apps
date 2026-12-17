package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// PRODUCT ASSESSMENT
// ============================================

type ProductAssessment struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	ProductName     string     `db:"product_name" json:"product_name"`
	CategoryID      uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName    string     `db:"category_name" json:"category_name,omitempty"`
	CategoryCode    string     `db:"category_code" json:"category_code,omitempty"`
	Unit            string     `db:"unit" json:"unit"`
	Description     *string    `db:"description" json:"description,omitempty"`
	Specifications  *string    `db:"specifications" json:"specifications,omitempty"`
	RequesterID     uuid.UUID  `db:"requester_id" json:"requester_id"`
	RequesterName   string     `db:"requester_name" json:"requester_name,omitempty"`
	SupplierID      uuid.UUID  `db:"supplier_id" json:"supplier_id"`
	DivisionID      *uuid.UUID `db:"division_id" json:"division_id"`
	DivisionCode    string     `db:"division_code" json:"division_code"`
	DivisionName    string     `db:"division_name" json:"division_name"`
	SupplierName    string     `db:"supplier_name" json:"supplier_name"`
	UnitPrice       float64    `db:"unit_price" json:"unit_price"`
	Status          string     `db:"status" json:"status"` // pending, verified, approved, rejected
	VerifiedBy      *uuid.UUID `db:"verified_by" json:"verified_by,omitempty"`
	VerifiedByName  *string    `db:"verified_by_name" json:"verified_by_name,omitempty"`
	VerifiedAt      *time.Time `db:"verified_at" json:"verified_at,omitempty"`
	ApprovedBy      *uuid.UUID `db:"approved_by" json:"approved_by,omitempty"`
	ApprovedByName  *string    `db:"approved_by_name" json:"approved_by_name,omitempty"`
	ApprovedAt      *time.Time `db:"approved_at" json:"approved_at,omitempty"`
	RejectionReason *string    `db:"rejection_reason" json:"rejection_reason,omitempty"`
	Notes           *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

type CreateProductAssessmentRequest struct {
	ProductName    string     `json:"product_name" binding:"required"`
	CategoryID     uuid.UUID  `json:"category_id" binding:"required"`
	Unit           string     `json:"unit" binding:"required"`
	SupplierID     uuid.UUID  `json:"supplier_id" binding:"required"`
	DivisionID     *uuid.UUID `json:"division_id"`
	UnitPrice      float64    `json:"unit_price" binding:"required,min=0"`
	Description    *string    `json:"description"`
	Specifications *string    `json:"specifications"`
	Notes          *string    `json:"notes"`
}

type UpdateProductAssessmentRequest struct {
	ProductName    string     `json:"product_name" binding:"required"`
	CategoryID     uuid.UUID  `json:"category_id" binding:"required"`
	DivisionID     *uuid.UUID `json:"division_id"`
	Unit           string     `json:"unit" binding:"required"`
	Description    *string    `json:"description"`
	Specifications *string    `json:"specifications"`
	Notes          *string    `json:"notes"`
}

type VerifyProductAssessmentRequest struct {
	Notes *string `json:"notes"`
}

type ApproveProductAssessmentRequest struct {
	ProductCode *string `json:"product_code"`
	Notes       *string `json:"notes"`
}

type RejectAssessmentRequest struct {
	RejectionReason string `json:"rejection_reason" binding:"required"`
}

type ProductAssessmentFilter struct {
	Status      *string // pending, verified, approved, rejected
	CategoryID  *uuid.UUID
	RequesterID *uuid.UUID
	Search      *string
}

// ============================================
// SUPPLIER ASSESSMENT
// ============================================

type SupplierAssessment struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	SupplierName    string     `db:"supplier_name" json:"supplier_name"`
	ContactName     *string    `db:"contact_name" json:"contact_name,omitempty"`
	Phone           *string    `db:"phone" json:"phone,omitempty"`
	Email           *string    `db:"email" json:"email,omitempty"`
	Address         *string    `db:"address" json:"address,omitempty"`
	RequesterID     uuid.UUID  `db:"requester_id" json:"requester_id"`
	RequesterName   string     `db:"requester_name" json:"requester_name,omitempty"`
	Status          string     `db:"status" json:"status"`
	VerifiedBy      *uuid.UUID `db:"verified_by" json:"verified_by,omitempty"`
	VerifiedByName  *string    `db:"verified_by_name" json:"verified_by_name,omitempty"`
	VerifiedAt      *time.Time `db:"verified_at" json:"verified_at,omitempty"`
	ApprovedBy      *uuid.UUID `db:"approved_by" json:"approved_by,omitempty"`
	ApprovedByName  *string    `db:"approved_by_name" json:"approved_by_name,omitempty"`
	ApprovedAt      *time.Time `db:"approved_at" json:"approved_at,omitempty"`
	RejectionReason *string    `db:"rejection_reason" json:"rejection_reason,omitempty"`
	Notes           *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

type CreateSupplierAssessmentRequest struct {
	SupplierName string  `json:"supplier_name" binding:"required"`
	ContactName  *string `json:"contact_name"`
	Phone        *string `json:"phone"`
	Email        *string `json:"email"`
	Address      *string `json:"address"`
	Notes        *string `json:"notes"`
}

type UpdateSupplierAssessmentRequest struct {
	SupplierName string  `json:"supplier_name" binding:"required"`
	ContactName  *string `json:"contact_name"`
	Phone        *string `json:"phone"`
	Email        *string `json:"email"`
	Address      *string `json:"address"`
	Notes        *string `json:"notes"`
}

type VerifySupplierAssessmentRequest struct {
	Notes *string `json:"notes"`
}

type ApproveSupplierAssessmentRequest struct {
	SupplierCode string  `json:"supplier_code" binding:"required"` // Code untuk supplier yang akan dibuat
	AuthEmail    *string `json:"auth_email"`
	Password     *string `json:"password"`
	CanLogin     bool    `json:"can_login"`
	Notes        *string `json:"notes"`
}

type SupplierAssessmentFilter struct {
	Status      *string // pending, verified, approved, rejected
	RequesterID *uuid.UUID
	Search      *string
}

// ============================================
// REPOSITORY INTERFACES
// ============================================

type ProductAssessmentRepository interface {
	GetAll(filter ProductAssessmentFilter) ([]ProductAssessment, error)
	GetByID(id uuid.UUID) (*ProductAssessment, error)
	Create(assessment *ProductAssessment) error
	Update(assessment *ProductAssessment) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string, verifiedBy, approvedBy *uuid.UUID, rejectionReason *string) error
}

type SupplierAssessmentRepository interface {
	GetAll(filter SupplierAssessmentFilter) ([]SupplierAssessment, error)
	GetByID(id uuid.UUID) (*SupplierAssessment, error)
	Create(assessment *SupplierAssessment) error
	Update(assessment *SupplierAssessment) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string, verifiedBy, approvedBy *uuid.UUID, rejectionReason *string) error
}

// ============================================
// SERVICE INTERFACES
// ============================================

type ProductAssessmentService interface {
	GetAllProductAssessments(filter ProductAssessmentFilter) ([]ProductAssessment, error)
	GetProductAssessmentByID(id uuid.UUID) (*ProductAssessment, error)
	CreateProductAssessment(req *CreateProductAssessmentRequest, requesterID uuid.UUID) (*ProductAssessment, error)
	UpdateProductAssessment(id uuid.UUID, req *UpdateProductAssessmentRequest) (*ProductAssessment, error)
	DeleteProductAssessment(id uuid.UUID) error
	VerifyProductAssessment(id uuid.UUID, verifierID uuid.UUID, req *VerifyProductAssessmentRequest) (*ProductAssessment, error)
	ApproveProductAssessment(id uuid.UUID, approverID uuid.UUID, req *ApproveProductAssessmentRequest) (*ProductAssessment, *Product, error)
	RejectProductAssessment(id uuid.UUID, rejectorID uuid.UUID, req *RejectAssessmentRequest) (*ProductAssessment, error)
}

type SupplierAssessmentService interface {
	GetAllSupplierAssessments(filter SupplierAssessmentFilter) ([]SupplierAssessment, error)
	GetSupplierAssessmentByID(id uuid.UUID) (*SupplierAssessment, error)
	CreateSupplierAssessment(req *CreateSupplierAssessmentRequest, requesterID uuid.UUID) (*SupplierAssessment, error)
	UpdateSupplierAssessment(id uuid.UUID, req *UpdateSupplierAssessmentRequest) (*SupplierAssessment, error)
	DeleteSupplierAssessment(id uuid.UUID) error
	VerifySupplierAssessment(id uuid.UUID, verifierID uuid.UUID, req *VerifySupplierAssessmentRequest) (*SupplierAssessment, error)
	ApproveSupplierAssessment(id uuid.UUID, approverID uuid.UUID, req *ApproveSupplierAssessmentRequest) (*SupplierAssessment, *Supplier, error)
	RejectSupplierAssessment(id uuid.UUID, rejectorID uuid.UUID, req *RejectAssessmentRequest) (*SupplierAssessment, error)
}
