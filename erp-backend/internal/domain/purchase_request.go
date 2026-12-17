package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// PURCHASE REQUISITION (PR/SPP)
// ============================================

type PurchaseRequisition struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	PRNumber       string     `db:"pr_number" json:"pr_number"`
	DivisionID     uuid.UUID  `db:"division_id" json:"division_id"`
	DivisionCode   string     `db:"division_code" json:"division_code,omitempty"`
	DivisionName   string     `db:"division_name" json:"division_name,omitempty"`
	ProcessingType string     `db:"processing_type" json:"processing_type"` // material, aset, logistik
	RequesterID    uuid.UUID  `db:"requester_id" json:"requester_id"`
	RequesterName  string     `db:"requester_name" json:"requester_name,omitempty"`
	Year           int        `db:"year" json:"year"`
	Status         string     `db:"status" json:"status"` // draft, pending, approved, rejected, closed
	ApprovedBy     *uuid.UUID `db:"approved_by" json:"approved_by,omitempty"`
	ApprovedByName *string    `db:"approved_by_name" json:"approved_by_name,omitempty"`
	ApprovedAt     *time.Time `db:"approved_at" json:"approved_at,omitempty"`
	RejectionReason *string   `db:"rejection_reason" json:"rejection_reason,omitempty"`
	Notes          *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
	
	// Items (not from DB, populated separately)
	Items []PurchaseRequisitionItem `json:"items,omitempty"`
}

type PurchaseRequisitionItem struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	PRID         uuid.UUID  `db:"pr_id" json:"pr_id"`
	ProductID    uuid.UUID  `db:"product_id" json:"product_id"`                   
	ProductCode  string     `db:"product_code" json:"product_code,omitempty"`
	ItemName     string     `db:"item_name" json:"item_name"`
	CategoryID   uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName string     `db:"category_name" json:"category_name,omitempty"`
	SupplierID   uuid.UUID  `db:"supplier_id" json:"supplier_id"`                 
	SupplierName string     `db:"supplier_name" json:"supplier_name,omitempty"`   
	Quantity     int        `db:"quantity" json:"quantity"`
	Unit         string     `db:"unit" json:"unit"`
	UnitPrice    float64    `db:"unit_price" json:"unit_price"`                   
	Subtotal     float64    `db:"subtotal" json:"subtotal"`                       
	Notes        *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreatePRItemRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"` 
	Quantity  int       `json:"quantity" binding:"required,min=1"`
	Notes     *string   `json:"notes"`
}

type UpdatePRItemRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"` 
	Quantity  int       `json:"quantity" binding:"required,min=1"`
	Notes     *string   `json:"notes"`
}

type CreatePRRequest struct {
	DivisionID uuid.UUID             `json:"division_id" binding:"required"`
	Notes      *string               `json:"notes"`
	Items      []CreatePRItemRequest `json:"items" binding:"required,min=1"`
}

type UpdatePRRequest struct {
	Notes *string                 `json:"notes"`
	Items []UpdatePRItemRequest   `json:"items" binding:"required,min=1"`
}

type ApprovePRRequest struct {
	Notes *string `json:"notes"`
}

type RejectPRRequest struct {
	RejectionReason string `json:"rejection_reason" binding:"required"`
}

// ============================================
// FILTERS
// ============================================

type PRFilter struct {
	DivisionID     *uuid.UUID
	RequesterID    *uuid.UUID
	ProcessingType *string // material, aset, logistik
	Status         *string // draft, pending, approved, rejected, closed
	Year           *int
	Search         *string // search by PR number
	SupplierID     *uuid.UUID // Filter by supplier
}

// ============================================
// REPOSITORY INTERFACE
// ============================================

type PurchaseRequisitionRepository interface {
	// PR
	GetAll(filter PRFilter) ([]PurchaseRequisition, error)
	GetByID(id uuid.UUID) (*PurchaseRequisition, error)
	GetByPRNumber(prNumber string) (*PurchaseRequisition, error)
	Create(pr *PurchaseRequisition) error
	Update(pr *PurchaseRequisition) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string, approvedBy *uuid.UUID, rejectionReason *string) error
	
	// PR Items
	GetItemsByPRID(prID uuid.UUID) ([]PurchaseRequisitionItem, error)
	CreateItem(item *PurchaseRequisitionItem) error
	DeleteItemsByPRID(prID uuid.UUID) error
	
	// PR Number Generation
	GetLastPRNumber(divisionCode string, year int) (string, error)
}

// ============================================
// SERVICE INTERFACE
// ============================================

type PurchaseRequisitionService interface {
	GetAllPRs(filter PRFilter) ([]PurchaseRequisition, error)
	GetPRByID(id uuid.UUID) (*PurchaseRequisition, error)
	CreatePR(req *CreatePRRequest, requesterID uuid.UUID) (*PurchaseRequisition, error)
	UpdatePR(id uuid.UUID, req *UpdatePRRequest, userID uuid.UUID) (*PurchaseRequisition, error)
	DeletePR(id uuid.UUID, userID uuid.UUID) error
	ApprovePR(id uuid.UUID, approverID uuid.UUID, req *ApprovePRRequest) (*PurchaseRequisition, error)
	RejectPR(id uuid.UUID, rejectorID uuid.UUID, req *RejectPRRequest) (*PurchaseRequisition, error)
	ClosePR(id uuid.UUID, userID uuid.UUID) (*PurchaseRequisition, error)
}