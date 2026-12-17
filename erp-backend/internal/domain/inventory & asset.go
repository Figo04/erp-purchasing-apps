package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// INVENTORY (Material & Logistik) - NO CHANGES
// ============================================

type Inventory struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	ProductID    uuid.UUID  `db:"product_id" json:"product_id"`
	ProductCode  string     `db:"product_code" json:"product_code,omitempty"`
	ItemName     string     `db:"item_name" json:"item_name"`
	ProductName  string     `db:"product_name" json:"product_name,omitempty"`
	CategoryID   uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName string     `db:"category_name" json:"category_name,omitempty"`
	POItemID     *uuid.UUID `db:"po_item_id" json:"po_item_id,omitempty"`
	LPBItemID    *uuid.UUID `db:"lpb_item_id" json:"lpb_item_id,omitempty"`
	Quantity     int        `db:"quantity" json:"quantity"`
	Unit         string     `db:"unit" json:"unit"`
	Location     *string    `db:"location" json:"location,omitempty"`
	Status       string     `db:"status" json:"status"` // available, reserved, damaged, disposed
	ReceivedDate *time.Time `db:"received_date" json:"received_date,omitempty"`
	Notes        *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`

	// Beacukai fields
	BeacukaiDoc   *string    `db:"beacukai_doc" json:"beacukai_doc,omitempty"`
	BeacukaiTgl   *time.Time `db:"beacukai_tgl" json:"beacukai_tgl,omitempty"`
	BeacukaiNo    *string    `db:"beacukai_no" json:"beacukai_no,omitempty"`
	BeacukaiNoAju *string    `db:"beacukai_no_aju" json:"beacukai_no_aju,omitempty"`
	LPBID         *uuid.UUID `db:"lpb_id" json:"lpb_id,omitempty"`
}

// ============================================
// ASSET (UPDATED - SIMPLIFIED)
// ============================================

type Asset struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	AssetCode    string     `db:"asset_code" json:"asset_code"`
	ProductID    *uuid.UUID `db:"product_id" json:"product_id,omitempty"`
	ProductCode  *string    `db:"product_code" json:"product_code,omitempty"`
	Name         string     `db:"name" json:"name"`
	CategoryID   uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName string     `db:"category_name" json:"category_name,omitempty"`

	// ✅ SIMPLIFIED FIELDS
	Ownership  string `db:"ownership" json:"ownership"`     // milik_sendiri, milik_customer
	Status     string `db:"status" json:"status"`           // available, saleable, loanable, disposed, sold
	AssetType  string `db:"asset_type" json:"asset_type"`   // mesin, sparepart
	SourceType string `db:"source_type" json:"source_type"` // supplier, manual

	Quantity       int        `db:"quantity" json:"quantity"`
	DivisionID     *uuid.UUID `db:"division_id" json:"division_id,omitempty"`
	DivisionName   *string    `db:"division_name" json:"division_name,omitempty"`
	DivisionCode   *string    `db:"division_code" json:"division_code,omitempty"`
	PurchasePrice  *float64   `db:"purchase_price" json:"purchase_price,omitempty"`
	AssignedTo     *uuid.UUID `db:"assigned_to" json:"assigned_to,omitempty"`
	AssignedToName *string    `db:"assigned_to_name" json:"assigned_to_name,omitempty"`
	AssignedDate   *time.Time `db:"assigned_date" json:"assigned_date,omitempty"`
	Notes          *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`

	// Beacukai IN (when asset comes in)
	BeacukaiDocIn   *string    `db:"beacukai_doc_in" json:"beacukai_doc_in,omitempty"`
	BeacukaiTglIn   *time.Time `db:"beacukai_tgl_in" json:"beacukai_tgl_in,omitempty"`
	BeacukaiNoIn    *string    `db:"beacukai_no_in" json:"beacukai_no_in,omitempty"`
	BeacukaiNoAjuIn *string    `db:"beacukai_no_aju_in" json:"beacukai_no_aju_in,omitempty"`

	// Beacukai OUT (when asset goes out)
	BeacukaiDocOut   *string    `db:"beacukai_doc_out" json:"beacukai_doc_out,omitempty"`
	BeacukaiTglOut   *time.Time `db:"beacukai_tgl_out" json:"beacukai_tgl_out,omitempty"`
	BeacukaiNoOut    *string    `db:"beacukai_no_out" json:"beacukai_no_out,omitempty"`
	BeacukaiNoAjuOut *string    `db:"beacukai_no_aju_out" json:"beacukai_no_aju_out,omitempty"`

	LPBID *uuid.UUID `db:"lpb_id" json:"lpb_id,omitempty"`
}

// ============================================
// INVENTORY TRANSACTION - NO CHANGES
// ============================================

type InventoryTransaction struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	InventoryID     *uuid.UUID `db:"inventory_id" json:"inventory_id,omitempty"`
	AssetID         *uuid.UUID `db:"asset_id" json:"asset_id,omitempty"`
	TransactionType string     `db:"transaction_type" json:"transaction_type"` // in, out, transfer, adjustment
	Quantity        int        `db:"quantity" json:"quantity"`
	FromLocation    *string    `db:"from_location" json:"from_location,omitempty"`
	ToLocation      *string    `db:"to_location" json:"to_location,omitempty"`
	ReferenceType   *string    `db:"reference_type" json:"reference_type,omitempty"`
	ReferenceID     *uuid.UUID `db:"reference_id" json:"reference_id,omitempty"`
	PerformedBy     uuid.UUID  `db:"performed_by" json:"performed_by"`
	PerformedByName string     `db:"performed_by_name" json:"performed_by_name,omitempty"`
	Notes           *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
}

// ============================================
// ASSET TRANSACTION (UPDATED - SIMPLIFIED)
// ============================================

type AssetTransaction struct {
	ID                 uuid.UUID  `db:"id" json:"id"`
	AssetID            *uuid.UUID `db:"asset_id" json:"asset_id,omitempty"`
	TransactionType    string     `db:"transaction_type" json:"transaction_type"`       // 'out', 'disposed'
	TransactionSubtype string     `db:"transaction_subtype" json:"transaction_subtype"` // OUT: 'sale', 'loan_out', 'return' | 'disposed'

	// Company Info
	CompanyName    *string `db:"company_name" json:"company_name,omitempty"`
	CompanyAddress *string `db:"company_address" json:"company_address,omitempty"`
	ReceiptNumber  *string `db:"receipt_number" json:"receipt_number,omitempty"`
	ReceiptFileURL *string `db:"receipt_file_url" json:"receipt_file_url,omitempty"`

	// Transaction Details
	Quantity    int      `db:"quantity" json:"quantity"`
	UnitPrice   *float64 `db:"unit_price" json:"unit_price,omitempty"`
	TotalAmount *float64 `db:"total_amount" json:"total_amount,omitempty"`

	// Beacukai
	BeacukaiDoc   *string    `db:"beacukai_doc" json:"beacukai_doc,omitempty"`
	BeacukaiTgl   *time.Time `db:"beacukai_tgl" json:"beacukai_tgl,omitempty"`
	BeacukaiNo    *string    `db:"beacukai_no" json:"beacukai_no,omitempty"`
	BeacukaiNoAju *string    `db:"beacukai_no_aju" json:"beacukai_no_aju,omitempty"`

	// Metadata
	Status          string    `db:"status" json:"status"` // 'completed', 'cancelled'
	Notes           *string   `db:"notes" json:"notes,omitempty"`
	PerformedBy     uuid.UUID `db:"performed_by" json:"performed_by"`
	PerformedByName *string   `db:"performed_by_name" json:"performed_by_name,omitempty"`
	TransactionDate time.Time `db:"transaction_date" json:"transaction_date"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

// ============================================
// REQUEST DTOs - INVENTORY (NO CHANGES)
// ============================================

type CreateInventoryRequest struct {
	ProductID    uuid.UUID  `json:"product_id" binding:"required"`
	Quantity     int        `json:"quantity" binding:"required,min=1"`
	Location     *string    `json:"location"`
	ReceivedDate *time.Time `json:"received_date"`
	Notes        *string    `json:"notes"`
}

type UpdateInventoryRequest struct {
	Quantity int     `json:"quantity" binding:"required,min=0"`
	Location *string `json:"location"`
	Status   string  `json:"status" binding:"required"`
	Notes    *string `json:"notes"`
}

type AdjustInventoryRequest struct {
	Quantity int     `json:"quantity" binding:"required"`
	Reason   string  `json:"reason" binding:"required"`
	Notes    *string `json:"notes"`
}

// ============================================
// REQUEST DTOs - ASSET (UPDATED)
// ============================================

// Manual Create Asset (Milik Customer)
type CreateAssetManualRequest struct {
	// Company Information
	CompanyName    string  `json:"company_name" binding:"required"`
	CompanyAddress *string `json:"company_address"`
	ReceiptNumber  *string `json:"receipt_number"`
	ReceiptFileURL *string `json:"receipt_file_url"`

	// Product Information
	ProductID  *uuid.UUID `json:"product_id"` // Optional
	ItemName   string     `json:"item_name" binding:"required"`
	CategoryID uuid.UUID  `json:"category_id" binding:"required"` // Must be 2.x
	AssetType  string     `json:"asset_type" binding:"required,oneof=mesin sparepart"`
	DivisionID *uuid.UUID `json:"division_id"`

	// Quantity & Price
	Quantity      int      `json:"quantity" binding:"required,min=1"`
	UnitPrice     *float64 `json:"unit_price"`
	PurchasePrice *float64 `json:"purchase_price"` // Alias

	// Beacukai IN
	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`

	Notes *string `json:"notes"`
}

// Update Asset
type UpdateAssetRequest struct {
	Name          string     `json:"name" binding:"required"`
	Status        string     `json:"status" binding:"required,oneof=available saleable loanable disposed sold"`
	AssetType     string     `json:"asset_type" binding:"required,oneof=mesin sparepart"`
	Quantity      int        `json:"quantity" binding:"required,min=0"`
	DivisionID    *uuid.UUID `json:"division_id"`
	PurchasePrice *float64   `json:"purchase_price"`
	Notes         *string    `json:"notes"`
}

// Assign Asset
type AssignAssetRequest struct {
	AssignedTo uuid.UUID `json:"assigned_to" binding:"required"`
	Notes      *string   `json:"notes"`
}

// Transaction OUT
type CreateAssetTransactionInRequest struct {
	TransactionSubtype string `json:"transaction_subtype" binding:"required,oneof=purchase loan_in"`

	// Company Information
	CompanyName    string  `json:"company_name" binding:"required"`
	CompanyAddress *string `json:"company_address"`
	ReceiptNumber  *string `json:"receipt_number"`

	// Product Information
	ItemName   string     `json:"item_name" binding:"required"`
	CategoryID uuid.UUID  `json:"category_id" binding:"required"`
	AssetType  string     `json:"asset_type" binding:"required,oneof=mesin sparepart"`
	DivisionID *uuid.UUID `json:"division_id"`

	// Quantity & Price
	Quantity  int      `json:"quantity" binding:"required,min=1"`
	UnitPrice *float64 `json:"unit_price"`

	// Beacukai IN (Optional for Transaction IN)
	BeacukaiDoc   *string    `json:"beacukai_doc"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl"`
	BeacukaiNo    *string    `json:"beacukai_no"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`

	Notes *string `json:"notes"`
}

// Transaction OUT
type CreateAssetTransactionOutRequest struct {
	AssetID            uuid.UUID `json:"asset_id" binding:"required"`
	TransactionSubtype string    `json:"transaction_subtype" binding:"required,oneof=sale loan_out return"`

	// Company Information
	CompanyName    *string `json:"company_name"`
	CompanyAddress *string `json:"company_address"`
	ReceiptNumber  *string `json:"receipt_number"`
	ReceiptFileURL *string `json:"receipt_file_url"`

	// Transaction Details
	Quantity  int      `json:"quantity" binding:"required,min=1"`
	UnitPrice *float64 `json:"unit_price"`

	// Beacukai OUT (REQUIRED)
	BeacukaiDoc   *string    `json:"beacukai_doc" binding:"required"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl" binding:"required"`
	BeacukaiNo    *string    `json:"beacukai_no" binding:"required"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`

	Notes *string `json:"notes"`
}

// Transaction DISPOSED
type CreateAssetTransactionDisposedRequest struct {
	AssetID        uuid.UUID `json:"asset_id" binding:"required"`
	Quantity       int       `json:"quantity" binding:"required,min=1"`
	Reason         string    `json:"reason" binding:"required"`
	ReceiptNumber  *string   `json:"receipt_number"`
	ReceiptFileURL *string   `json:"receipt_file_url"`

	// Beacukai OUT (REQUIRED)
	BeacukaiDoc   *string    `json:"beacukai_doc" binding:"required"`
	BeacukaiTgl   *time.Time `json:"beacukai_tgl" binding:"required"`
	BeacukaiNo    *string    `json:"beacukai_no" binding:"required"`
	BeacukaiNoAju *string    `json:"beacukai_no_aju"`

	Notes *string `json:"notes"`
}

// ============================================
// FILTERS
// ============================================

type InventoryFilter struct {
	ProductID  *uuid.UUID
	CategoryID *uuid.UUID
	Status     *string
	Location   *string
	Search     *string

	// Beacukai filters
	BeacukaiNo    *string
	BeacukaiNoAju *string
	BeacukaiFrom  *time.Time
	BeacukaiTo    *time.Time
}

type AssetFilter struct {
	ProductID  *uuid.UUID
	CategoryID *uuid.UUID
	Ownership  *string // milik_sendiri, milik_customer
	Status     *string // available, saleable, loanable, disposed, sold
	AssetType  *string // mesin, sparepart
	SourceType *string // supplier, manual
	DivisionID *uuid.UUID
	AssignedTo *uuid.UUID
	Search     *string

	// Beacukai filters
	BeacukaiNo    *string
	BeacukaiNoAju *string
}

type TransactionFilter struct {
	InventoryID     *uuid.UUID
	AssetID         *uuid.UUID
	TransactionType *string
	PerformedBy     *uuid.UUID
	FromDate        *time.Time
	ToDate          *time.Time
}

type AssetTransactionFilter struct {
	AssetID            *uuid.UUID
	TransactionType    *string // 'out', 'disposed'
	TransactionSubtype *string
	PerformedBy        *uuid.UUID
	FromDate           *time.Time
	ToDate             *time.Time
	Status             *string
}

// ============================================
// REPOSITORY INTERFACES
// ============================================

type InventoryRepository interface {
	GetAll(filter InventoryFilter) ([]Inventory, error)
	GetByID(id uuid.UUID) (*Inventory, error)
	GetByProductID(productID uuid.UUID) (*Inventory, error)
	Create(inventory *Inventory) error
	Update(inventory *Inventory) error
	UpdateQuantity(id uuid.UUID, quantity int) error
	Delete(id uuid.UUID) error

	// Transactions
	CreateTransaction(transaction *InventoryTransaction) error
	GetTransactionsByInventoryID(inventoryID uuid.UUID) ([]InventoryTransaction, error)
	GetAllTransactions(filter TransactionFilter) ([]InventoryTransaction, error)
}

type AssetRepository interface {
	// CRUD
	GetAll(filter AssetFilter) ([]Asset, error)
	GetByID(id uuid.UUID) (*Asset, error)
	GetByAssetCode(assetCode string) (*Asset, error)
	Create(asset *Asset) error
	Update(asset *Asset) error
	Delete(id uuid.UUID) error

	// Transaction history
	CreateTransaction(transaction *InventoryTransaction) error
	GetTransactionsByAssetID(assetID uuid.UUID) ([]InventoryTransaction, error)
}

type AssetTransactionRepository interface {
	CreateTransaction(tx *AssetTransaction) error
	GetTransactionByID(id uuid.UUID) (*AssetTransaction, error)
	GetTransactionsByAssetID(assetID uuid.UUID) ([]AssetTransaction, error)
	GetAllTransactions(filter AssetTransactionFilter) ([]AssetTransaction, error)
}

// ============================================
// SERVICE INTERFACES
// ============================================

type InventoryService interface {
	GetAllInventory(filter InventoryFilter) ([]Inventory, error)
	GetInventoryByID(id uuid.UUID) (*Inventory, error)
	CreateInventory(req *CreateInventoryRequest, createdBy uuid.UUID) (*Inventory, error)
	CreateInventoryFromLPB(lpbID uuid.UUID) error
	UpdateInventory(id uuid.UUID, req *UpdateInventoryRequest, userID uuid.UUID) (*Inventory, error)
	AdjustInventory(id uuid.UUID, req *AdjustInventoryRequest, userID uuid.UUID) (*Inventory, error)
	DeleteInventory(id uuid.UUID, userID uuid.UUID) error
	GetTransactionHistory(inventoryID uuid.UUID) ([]InventoryTransaction, error)
}

type AssetService interface {
	// Basic CRUD
	GetAllAssets(filter AssetFilter) ([]Asset, error)
	GetAssetByID(id uuid.UUID) (*Asset, error)

	// Create Manual (Milik Customer)
	CreateAssetManual(req *CreateAssetManualRequest, createdBy uuid.UUID) (*Asset, error)

	// Create from LPB (Milik Sendiri) - Auto
	CreateAssetFromLPB(lpbID uuid.UUID) error

	// Update & Delete
	UpdateAsset(id uuid.UUID, req *UpdateAssetRequest, userID uuid.UUID) (*Asset, error)
	AssignAsset(id uuid.UUID, req *AssignAssetRequest, userID uuid.UUID) (*Asset, error)
	DeleteAsset(id uuid.UUID, userID uuid.UUID) error

	// Transaction History
	GetTransactionHistory(assetID uuid.UUID) ([]InventoryTransaction, error)
}

type AssetTransactionService interface {
	// Transaction IN (Purchase / Loan In)
	CreateTransactionIn(req *CreateAssetTransactionInRequest, userID uuid.UUID) ([]*Asset, error)

	// Transaction OUT (Sale / Loan Out / Return)
	CreateTransactionOut(req *CreateAssetTransactionOutRequest, userID uuid.UUID) (*Asset, error)

	// Transaction DISPOSED
	CreateTransactionDisposed(req *CreateAssetTransactionDisposedRequest, userID uuid.UUID) (*Asset, error)

	// Query
	GetTransactionHistory(assetID uuid.UUID) ([]AssetTransaction, error)
	GetAllTransactions(filter AssetTransactionFilter) ([]AssetTransaction, error)
}
