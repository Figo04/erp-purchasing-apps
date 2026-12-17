package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// LPB (Laporan Penerimaan Barang)
// ============================================

type LPB struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	LPBNumber      string     `db:"lpb_number" json:"lpb_number"`
	POID           uuid.UUID  `db:"po_id" json:"po_id"`
	PONumber       string     `db:"po_number" json:"po_number,omitempty"`
	ShipmentID     *uuid.UUID `db:"shipment_id" json:"shipment_id,omitempty"`
	ShipmentNumber *string    `db:"shipment_number" json:"shipment_number,omitempty"`
	SupplierID     uuid.UUID  `db:"supplier_id" json:"supplier_id"`
	SupplierName   string     `db:"supplier_name" json:"supplier_name,omitempty"`
	SupplierCode   string     `db:"supplier_code" json:"supplier_code"`
	ReceiptDate    time.Time  `db:"receipt_date" json:"receipt_date"`
	ReceivedBy     uuid.UUID  `db:"received_by" json:"received_by"`
	ReceivedByName string     `db:"received_by_name" json:"received_by_name,omitempty"`
	Status         string     `db:"status" json:"status"`
	Notes          *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
	InvoiceNumber  *string    `db:"invoice_number" json:"invoice_number,omitempty"`
	InvoiceAmount  *float64   `db:"invoice_amount" json:"invoice_amount,omitempty"`
	PaymentStatus  string     `db:"payment_status" json:"payment_status"`
	PaymentID      *uuid.UUID `db:"payment_id" json:"payment_id,omitempty"`
	BeacukaiDoc   *string    `db:"beacukai_doc" json:"beacukai_doc,omitempty"`
	BeacukaiTgl   *time.Time `db:"beacukai_tgl" json:"beacukai_tgl,omitempty"`
	BeacukaiNo    *string    `db:"beacukai_no" json:"beacukai_no,omitempty"`
	BeacukaiNoAju *string    `db:"beacukai_no_aju" json:"beacukai_no_aju,omitempty"`

	Items []LPBItem `json:"items,omitempty"`
}

type LPBItem struct {
	ID               uuid.UUID  `db:"id" json:"id"`
	LPBID            uuid.UUID  `db:"lpb_id" json:"lpb_id"`
	POItemID         uuid.UUID  `db:"po_item_id" json:"po_item_id"`
	ProductID        *uuid.UUID `db:"product_id" json:"product_id,omitempty"`
	ProductCode      *string    `db:"product_code" json:"product_code,omitempty"`
	ItemName         string     `db:"item_name" json:"item_name"`
	CategoryID       uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName     string     `db:"category_name" json:"category_name,omitempty"`
	QuantityOrdered  int        `db:"quantity_ordered" json:"quantity_ordered"`
	QuantityReceived int        `db:"quantity_received" json:"quantity_received"`
	Unit             string     `db:"unit" json:"unit"`
	Notes            *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt        time.Time  `db:"created_at" json:"created_at"`
	BeacukaiDoc   *string    `db:"beacukai_doc" json:"beacukai_doc,omitempty"`
	BeacukaiTgl   *time.Time `db:"beacukai_tgl" json:"beacukai_tgl,omitempty"`
	BeacukaiNo    *string    `db:"beacukai_no" json:"beacukai_no,omitempty"`
	BeacukaiNoAju *string    `db:"beacukai_no_aju" json:"beacukai_no_aju,omitempty"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreateLPBItemRequest struct {
	POItemID         uuid.UUID `json:"po_item_id" binding:"required"`
	QuantityReceived int       `json:"quantity_received" binding:"required,min=1"`
	Notes            *string   `json:"notes"`
	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`
}

type CreateLPBRequest struct {
	POID          uuid.UUID  `json:"po_id" binding:"required"`
	ShipmentID    *uuid.UUID `json:"shipment_id"`
	ReceiptDate   *time.Time `json:"receipt_date"`
	InvoiceNumber *string    `json:"invoice_number"`
	InvoiceAmount *float64   `json:"invoice_amount"`
	Notes         *string    `json:"notes"`
	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`

	Items []CreateLPBItemRequest `json:"items" binding:"required,min=1"`
}

type UpdateLPBRequest struct {
	InvoiceNumber *string  `json:"invoice_number"`
	InvoiceAmount *float64 `json:"invoice_amount"`
	Notes         *string  `json:"notes"`
	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`

	Items []CreateLPBItemRequest `json:"items" binding:"required,min=1"`
}

type CompleteLPBRequest struct {
	Notes *string `json:"notes"`
}

// ============================================
// FILTERS
// ============================================

type LPBFilter struct {
	POID       *uuid.UUID
	SupplierID *uuid.UUID
	ReceivedBy *uuid.UUID
	Status     *string
	Search     *string
	FromDate   *time.Time
	ToDate     *time.Time
	BeacukaiNo    *string
	BeacukaiNoAju *string
	BeacukaiFrom  *time.Time
	BeacukaiTo    *time.Time
}

// ============================================
// REPOSITORY INTERFACE
// ============================================

type LPBRepository interface {
	// LPB
	GetAll(filter LPBFilter) ([]LPB, error)
	GetByID(id uuid.UUID) (*LPB, error)
	GetByLPBNumber(lpbNumber string) (*LPB, error)
	GetByPOID(poID uuid.UUID) ([]LPB, error)
	GetByShipmentID(shipmentID uuid.UUID) (*LPB, error)
	Create(lpb *LPB) error
	Update(lpb *LPB) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string) error

	// LPB Items
	GetItemsByLPBID(lpbID uuid.UUID) ([]LPBItem, error)
	CreateItem(item *LPBItem) error
	DeleteItemsByLPBID(lpbID uuid.UUID) error

	// LPB Number Generation
	GetLastLPBNumber(year int, month int) (string, error)

	// Statistics
	GetTotalReceivedByPOItemID(poItemID uuid.UUID) (int, error)

	// Payment status update
	UpdatePaymentStatus(lpbID uuid.UUID, paymentStatus string, paymentID *uuid.UUID) error

	// ✅ BEACUKAI SEARCH (NEW)
	SearchByBeacukai(beacukaiNo *string, beacukaiAju *string, fromDate *time.Time, toDate *time.Time) ([]LPB, error)
}

// ============================================
// SERVICE INTERFACE
// ============================================

type LPBService interface {
	GetAllLPBs(filter LPBFilter) ([]LPB, error)
	GetLPBByID(id uuid.UUID) (*LPB, error)
	GetLPBsByPOID(poID uuid.UUID) ([]LPB, error)
	CreateLPB(req *CreateLPBRequest, receivedBy uuid.UUID) (*LPB, error)
	CreateLPBFromShipment(shipmentID uuid.UUID, receivedBy uuid.UUID) (*LPB, error)
	UpdateLPB(id uuid.UUID, req *UpdateLPBRequest, userID uuid.UUID) (*LPB, error)
	DeleteLPB(id uuid.UUID, userID uuid.UUID) error
	CompleteLPB(id uuid.UUID, userID uuid.UUID, req *CompleteLPBRequest) (*LPB, error)
	SearchLPBByBeacukai(beacukaiNo *string, beacukaiAju *string, fromDate *time.Time, toDate *time.Time) ([]LPB, error)
}
