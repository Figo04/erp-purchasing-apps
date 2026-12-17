package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// SHIPMENT (with QR Code + Auto Invoice)
// ============================================

type Shipment struct {
	ID                 uuid.UUID `db:"id" json:"id"`
	ShipmentNumber     string    `db:"shipment_number" json:"shipment_number"`
	POID               uuid.UUID `db:"po_id" json:"po_id"`
	PONumber           string    `db:"po_number" json:"po_number,omitempty"`
	SupplierID         uuid.UUID `db:"supplier_id" json:"supplier_id"`
	SupplierName       string    `db:"supplier_name" json:"supplier_name,omitempty"`
	DeliveryNoteNumber string    `db:"delivery_note_number" json:"delivery_note_number"`
	ShipmentDate       time.Time `db:"shipment_date" json:"shipment_date"`
	QRCodeData         *string   `db:"qr_code_data" json:"qr_code_data,omitempty"`
	Status             string    `db:"status" json:"status"` // pending, received, partial
	Notes              *string   `db:"notes" json:"notes,omitempty"`

	// ✅ INVOICE FIELDS - Auto-calculated dari PO items
	InvoiceNumber *string  `db:"invoice_number" json:"invoice_number,omitempty"`
	InvoiceAmount *float64 `db:"invoice_amount" json:"invoice_amount,omitempty"` // Auto-calculated

	BeacukaiDoc   *string    `db:"beacukai_doc" json:"beacukai_doc,omitempty"`
	BeacukaiTgl   *time.Time `db:"beacukai_tgl" json:"beacukai_tgl,omitempty"`
	BeacukaiNo    *string    `db:"beacukai_no" json:"beacukai_no,omitempty"`
	BeacukaiNoAju *string    `db:"beacukai_no_aju" json:"beacukai_no_aju,omitempty"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`

	// Related data
	Items []ShipmentItem `json:"items,omitempty"`
}

type ShipmentItem struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	ShipmentID      uuid.UUID  `db:"shipment_id" json:"shipment_id"`
	POItemID        uuid.UUID  `db:"po_item_id" json:"po_item_id"`
	ProductID       *uuid.UUID `db:"product_id" json:"product_id,omitempty"`
	ProductCode     *string    `db:"product_code" json:"product_code,omitempty"`
	ItemName        string     `db:"item_name" json:"item_name"`
	CategoryID      uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName    string     `db:"category_name" json:"category_name,omitempty"`
	QuantityOrdered int        `db:"quantity_ordered" json:"quantity_ordered"`
	QuantityShipped int        `db:"quantity_shipped" json:"quantity_shipped"`
	Unit            string     `db:"unit" json:"unit"`
	UnitPrice       float64    `db:"unit_price" json:"unit_price"` 
	Subtotal        float64    `db:"subtotal" json:"subtotal"`     
	Notes           *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreateShipmentItemRequest struct {
	POItemID        uuid.UUID `json:"po_item_id" binding:"required"`
	QuantityShipped int       `json:"quantity_shipped" binding:"required,min=1"`
	Notes           *string   `json:"notes"`
}

type CreateShipmentRequest struct {
	POID               uuid.UUID                   `json:"po_id" binding:"required"`
	DeliveryNoteNumber string                      `json:"delivery_note_number" binding:"required"`
	Notes              *string                     `json:"notes"`
	Items              []CreateShipmentItemRequest `json:"items" binding:"required,min=1"`
	InvoiceNumber string   `json:"invoice_number" binding:"required"` // Supplier input nomor faktur
	InvoiceAmount *float64 `json:"invoice_amount"`                    // Optional, auto-calculated if empty
	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`
}

type UpdateShipmentRequest struct {
	DeliveryNoteNumber string                      `json:"delivery_note_number" binding:"required"`
	Notes              *string                     `json:"notes"`
	Items              []CreateShipmentItemRequest `json:"items" binding:"required,min=1"`
	InvoiceNumber *string  `json:"invoice_number"`
	InvoiceAmount *float64 `json:"invoice_amount"` // Optional, auto-recalculated if empty

	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`
}

// For QR Scan verification
type ScanQRRequest struct {
	QRCodeData string `json:"qr_code_data" binding:"required"`
}

type ScanQRResponse struct {
	Shipment *Shipment `json:"shipment"`
	Valid    bool      `json:"valid"`
	Message  string    `json:"message"`
}

// ============================================
// FILTERS
// ============================================

type ShipmentFilter struct {
	POID          *uuid.UUID
	SupplierID    *uuid.UUID
	Status        *string // pending, received, partial
	Search        *string // search by shipment number or delivery note
	FromDate      *time.Time
	ToDate        *time.Time
	BeacukaiNo    *string
	BeacukaiNoAju *string
}

// ============================================
// REPOSITORY INTERFACE
// ============================================

type ShipmentRepository interface {
	// Shipment
	GetAll(filter ShipmentFilter) ([]Shipment, error)
	GetByID(id uuid.UUID) (*Shipment, error)
	GetByShipmentNumber(shipmentNumber string) (*Shipment, error)
	GetByQRCode(qrCodeData string) (*Shipment, error)
	GetByPOID(poID uuid.UUID) ([]Shipment, error)
	Create(shipment *Shipment) error
	Update(shipment *Shipment) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string) error
	UpdateQRCode(id uuid.UUID, qrCodeData string) error

	// Shipment Items
	GetItemsByShipmentID(shipmentID uuid.UUID) ([]ShipmentItem, error)
	CreateItem(item *ShipmentItem) error
	DeleteItemsByShipmentID(shipmentID uuid.UUID) error

	// Shipment Number Generation
	GetLastShipmentNumber(year int) (string, error)

	// Check shipped quantity
	GetShippedQuantityByPOItem(poItemID uuid.UUID) (int, error)
}

// ============================================
// SERVICE INTERFACE
// ============================================

type ShipmentService interface {
	GetAllShipments(filter ShipmentFilter) ([]Shipment, error)
	GetShipmentByID(id uuid.UUID) (*Shipment, error)
	GetShipmentsByPOID(poID uuid.UUID) ([]Shipment, error)
	CreateShipment(req *CreateShipmentRequest, supplierID uuid.UUID) (*Shipment, error)
	UpdateShipment(id uuid.UUID, req *UpdateShipmentRequest, supplierID uuid.UUID) (*Shipment, error)
	DeleteShipment(id uuid.UUID, supplierID uuid.UUID) error

	// QR Code operations
	ScanQRCode(qrCodeData string) (*ScanQRResponse, error)
	RegenerateQRCode(id uuid.UUID) (*Shipment, error)
}
