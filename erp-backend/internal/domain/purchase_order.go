package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// PURCHASE ORDER (PO)
// ============================================

type PurchaseOrder struct {
	ID                   uuid.UUID  `db:"id" json:"id"`
	PONumber             string     `db:"po_number" json:"po_number"`
	SupplierID           uuid.UUID  `db:"supplier_id" json:"supplier_id"`
	SupplierCode         string     `db:"supplier_code" json:"supplier_code,omitempty"`
	SupplierName         string     `db:"supplier_name" json:"supplier_name,omitempty"`
	OrderDate            time.Time  `db:"order_date" json:"order_date"`
	ExpectedDeliveryDate *time.Time `db:"expected_delivery_date" json:"expected_delivery_date,omitempty"`
	TotalAmount          float64    `db:"total_amount" json:"total_amount"`
	Status               string     `db:"status" json:"status"`                   // pending, approved, received, cancelled
	ShipmentStatus       string     `db:"shipment_status" json:"shipment_status"` // not_shipped, partial_shipped, fully_shipped
	TotalShipped         int        `db:"total_shipped" json:"total_shipped"`
	CreatedBy            uuid.UUID  `db:"created_by" json:"created_by"`
	CreatedByName        string     `db:"created_by_name" json:"created_by_name,omitempty"`
	ApprovedBy           *uuid.UUID `db:"approved_by" json:"approved_by,omitempty"`
	ApprovedByName       *string    `db:"approved_by_name" json:"approved_by_name,omitempty"`
	ApprovedAt           *time.Time `db:"approved_at" json:"approved_at,omitempty"`
	Notes                *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt            time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt            time.Time  `db:"updated_at" json:"updated_at"`

	// Related data (populated separately)
	Items []PurchaseOrderItem `json:"items,omitempty"`
	PRs   []string            `json:"pr_numbers,omitempty"` // List of PR numbers linked to this PO
}

type PurchaseOrderItem struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	POID         uuid.UUID  `db:"po_id" json:"po_id"`
	ProductID    *uuid.UUID `db:"product_id" json:"product_id,omitempty"`
	ProductCode  *string    `db:"product_code" json:"product_code,omitempty"`
	ItemName     string     `db:"item_name" json:"item_name"`
	CategoryID   uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName string     `db:"category_name" json:"category_name,omitempty"`
	Quantity     int        `db:"quantity" json:"quantity"`
	Unit         string     `db:"unit" json:"unit"`
	UnitPrice    float64    `db:"unit_price" json:"unit_price"`
	Subtotal     float64    `db:"subtotal" json:"subtotal"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
}

// PO to PR Mapping
type POPRMapping struct {
	ID        uuid.UUID `db:"id" json:"id"`
	POID      uuid.UUID `db:"po_id" json:"po_id"`
	PRID      uuid.UUID `db:"pr_id" json:"pr_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreatePOItemRequest struct {
	ProductID *uuid.UUID `json:"product_id"`
	ItemName  string     `json:"item_name" binding:"required"`
	Quantity  int        `json:"quantity" binding:"required,min=1"`
	Unit      string     `json:"unit" binding:"required"`
	UnitPrice float64    `json:"unit_price" binding:"required,min=0"`
}

type CreatePORequest struct {
	SupplierID           uuid.UUID             `json:"supplier_id" binding:"required"`
	ExpectedDeliveryDate *time.Time            `json:"expected_delivery_date"`
	Notes                *string               `json:"notes"`
	Items                []CreatePOItemRequest `json:"items" binding:"required,min=1"`
	PRIDs                []uuid.UUID           `json:"pr_ids"` // Optional: Link to PRs
}

type UpdatePORequest struct {
	ExpectedDeliveryDate *time.Time            `json:"expected_delivery_date"`
	Notes                *string               `json:"notes"`
	Items                []CreatePOItemRequest `json:"items" binding:"required,min=1"`
}

type ApprovePORequest struct {
	Notes *string `json:"notes"`
}

type RejectPORequest struct {
	Reason string `json:"reason" binding:"required"`
}

// ✅ NEW: PR Group by SUPPLIER (not category)
type PRSupplierGroup struct {
	SupplierID   uuid.UUID     `json:"supplier_id"`
	SupplierName string        `json:"supplier_name"`
	SupplierCode string        `json:"supplier_code"`
	TotalPRs     int           `json:"total_prs"`
	PRs          []PRWithItems `json:"prs"`
}

type PRWithItems struct {
	PR    PurchaseRequisition       `json:"pr"`
	Items []PurchaseRequisitionItem `json:"items"`
}

// ============================================
// FILTERS
// ============================================

type POFilter struct {
	SupplierID     *uuid.UUID
	Status         *string // pending, approved, received, cancelled
	ShipmentStatus *string // not_shipped, partial_shipped, fully_shipped
	CreatedBy      *uuid.UUID
	Search         *string // search by PO number
	FromDate       *time.Time
	ToDate         *time.Time
}

// ============================================
// REPOSITORY INTERFACE
// ============================================

type PurchaseOrderRepository interface {
	// PO
	GetAll(filter POFilter) ([]PurchaseOrder, error)
	GetByID(id uuid.UUID) (*PurchaseOrder, error)
	GetByPONumber(poNumber string) (*PurchaseOrder, error)
	Create(po *PurchaseOrder) error
	Update(po *PurchaseOrder) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string, approvedBy *uuid.UUID) error
	UpdateShipmentStatus(id uuid.UUID, shipmentStatus string, totalShipped int) error

	// PO Items
	GetItemsByPOID(poID uuid.UUID) ([]PurchaseOrderItem, error)
	CreateItem(item *PurchaseOrderItem) error
	DeleteItemsByPOID(poID uuid.UUID) error

	// PO-PR Mapping
	CreatePOPRMapping(mapping *POPRMapping) error
	GetPRsByPOID(poID uuid.UUID) ([]string, error) // Return PR numbers
	GetPOsByPRID(prID uuid.UUID) ([]PurchaseOrder, error)

	// PO Number Generation
	GetLastPONumber(categoryPrefix string, year int) (string, error)
}

// ============================================
// SERVICE INTERFACE
// ============================================

type PurchaseOrderService interface {
	GetAllPOs(filter POFilter) ([]PurchaseOrder, error)
	GetPOByID(id uuid.UUID) (*PurchaseOrder, error)
	CreatePO(req *CreatePORequest, createdBy uuid.UUID) (*PurchaseOrder, error)
	UpdatePO(id uuid.UUID, req *UpdatePORequest, userID uuid.UUID) (*PurchaseOrder, error)
	DeletePO(id uuid.UUID, userID uuid.UUID) error
	ApprovePO(id uuid.UUID, approverID uuid.UUID, req *ApprovePORequest) (*PurchaseOrder, error)
	CancelPO(id uuid.UUID, userID uuid.UUID, req *RejectPORequest) (*PurchaseOrder, error)
	GetPRGroupingsBySupplier() ([]PRSupplierGroup, error)
}
