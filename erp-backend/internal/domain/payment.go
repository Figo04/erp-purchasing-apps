package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// PAYMENT (Invoicing & Pembayaran Supplier)
// ============================================

type Payment struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	PaymentNumber   string     `db:"payment_number" json:"payment_number"`
	SupplierID      uuid.UUID  `db:"supplier_id" json:"supplier_id"`
	SupplierName    string     `db:"supplier_name" json:"supplier_name,omitempty"`
	Amount          float64    `db:"amount" json:"amount"`
	DueDate         *time.Time `db:"due_date" json:"due_date,omitempty"`
	PaymentDate     *time.Time `db:"payment_date" json:"payment_date,omitempty"`
	Status          string     `db:"status" json:"status"`
	Method          *string    `db:"method" json:"method,omitempty"`
	ReferenceNumber *string    `db:"reference_number" json:"reference_number,omitempty"`
	PaidBy          *uuid.UUID `db:"paid_by" json:"paid_by,omitempty"`
	PaidByName      *string    `db:"paid_by_name" json:"paid_by_name,omitempty"`
	VerifiedBy      *uuid.UUID `db:"verified_by" json:"verified_by,omitempty"`
	VerifiedByName  *string    `db:"verified_by_name" json:"verified_by_name,omitempty"`
	VerifiedAt      *time.Time `db:"verified_at" json:"verified_at,omitempty"`
	Notes           *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`

	// Related data (populated separately)
	LPBs []LPBPaymentInfo `json:"lpbs,omitempty"`
}

// ✅ FIX: Tambahkan db tags yang sesuai dengan SQL query
type LPBPaymentInfo struct {
	LPBID         uuid.UUID `db:"lpb_id" json:"lpb_id"`                 
	LPBNumber     string    `db:"lpb_number" json:"lpb_number"`         
	InvoiceNumber string    `db:"invoice_number" json:"invoice_number"` 
	Amount        float64   `db:"amount" json:"amount"`                 
}

// PaymentLPBMapping - junction table
type PaymentLPBMapping struct {
	ID        uuid.UUID `db:"id" json:"id"`
	PaymentID uuid.UUID `db:"payment_id" json:"payment_id"`
	LPBID     uuid.UUID `db:"lpb_id" json:"lpb_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreatePaymentRequest struct {
	SupplierID      uuid.UUID   `json:"supplier_id" binding:"required"`
	LPBIDs          []uuid.UUID `json:"lpb_ids" binding:"required,min=1"`
	DueDate         *time.Time  `json:"due_date"`
	Method          *string     `json:"method"`
	ReferenceNumber *string     `json:"reference_number"`
	Notes           *string     `json:"notes"`
}

type UpdatePaymentRequest struct {
	DueDate         *time.Time `json:"due_date"`
	Method          *string    `json:"method"`
	ReferenceNumber *string    `json:"reference_number"`
	Notes           *string    `json:"notes"`
}

type ProcessPaymentRequest struct {
	PaymentDate     time.Time `json:"payment_date" binding:"required"`
	Method          string    `json:"method" binding:"required"`
	ReferenceNumber string    `json:"reference_number" binding:"required"`
	Notes           *string   `json:"notes"`
}

type VerifyPaymentRequest struct {
	Notes *string `json:"notes"`
}

type CancelPaymentRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// For grouping unpaid LPBs by supplier
type SupplierPaymentSummary struct {
	SupplierID   uuid.UUID       `json:"supplier_id"`
	SupplierName string          `json:"supplier_name"`
	TotalAmount  float64         `json:"total_amount"`
	LPBCount     int             `json:"lpb_count"`
	LPBs         []UnpaidLPBInfo `json:"lpbs"`
}

type UnpaidLPBInfo struct {
	LPBID         uuid.UUID  `db:"lpb_id" json:"lpb_id"`
	LPBNumber     string     `db:"lpb_number" json:"lpb_number"`
	PONumber      string     `db:"po_number" json:"po_number"`
	InvoiceNumber *string    `db:"invoice_number" json:"invoice_number,omitempty"`
	Amount        float64    `db:"amount" json:"amount"`
	DueDate       *time.Time `db:"due_date" json:"due_date,omitempty"`
	ReceiptDate   time.Time  `db:"receipt_date" json:"receipt_date"`
}

// ============================================
// FILTERS
// ============================================

type PaymentFilter struct {
	SupplierID *uuid.UUID
	Status     *string
	PaidBy     *uuid.UUID
	Search     *string
	FromDate   *time.Time
	ToDate     *time.Time
}

// ============================================
// REPOSITORY INTERFACE
// ============================================

type PaymentRepository interface {
	GetAll(filter PaymentFilter) ([]Payment, error)
	GetByID(id uuid.UUID) (*Payment, error)
	GetByPaymentNumber(paymentNumber string) (*Payment, error)
	Create(payment *Payment) error
	Update(payment *Payment) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string, paidBy, verifiedBy *uuid.UUID) error

	CreatePaymentLPBMapping(mapping *PaymentLPBMapping) error
	GetLPBsByPaymentID(paymentID uuid.UUID) ([]LPBPaymentInfo, error)
	GetPaymentByLPBID(lpbID uuid.UUID) (*Payment, error)

	GetLastPaymentNumber(year int, month int) (string, error)

	GetUnpaidLPBsBySupplier(supplierID uuid.UUID) ([]UnpaidLPBInfo, error)
	GetUnpaidLPBsGroupedBySupplier() ([]SupplierPaymentSummary, error)
}

// ============================================
// SERVICE INTERFACE
// ============================================

type PaymentService interface {
	GetAllPayments(filter PaymentFilter) ([]Payment, error)
	GetPaymentByID(id uuid.UUID) (*Payment, error)
	GetUnpaidLPBsGroupedBySupplier() ([]SupplierPaymentSummary, error)
	GetUnpaidLPBsBySupplier(supplierID uuid.UUID) ([]UnpaidLPBInfo, error)
	CreatePayment(req *CreatePaymentRequest, createdBy uuid.UUID) (*Payment, error)
	UpdatePayment(id uuid.UUID, req *UpdatePaymentRequest, userID uuid.UUID) (*Payment, error)
	ProcessPayment(id uuid.UUID, req *ProcessPaymentRequest, paidBy uuid.UUID) (*Payment, error)
	VerifyPayment(id uuid.UUID, req *VerifyPaymentRequest, verifiedBy uuid.UUID) (*Payment, error)
	CancelPayment(id uuid.UUID, req *CancelPaymentRequest, userID uuid.UUID) (*Payment, error)
	DeletePayment(id uuid.UUID, userID uuid.UUID) error
}
