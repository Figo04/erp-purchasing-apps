package domain

import (
	"time"

	"github.com/google/uuid"
)

// ============================================
// DOCUMENT TRACKING
// ============================================

type DocumentTracking struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	PRID           *uuid.UUID `db:"pr_id" json:"pr_id,omitempty"`
	POID           *uuid.UUID `db:"po_id" json:"po_id,omitempty"`
	ShipmentID     *uuid.UUID `db:"shipment_id" json:"shipment_id,omitempty"`
	LPBID          *uuid.UUID `db:"lpb_id" json:"lpb_id,omitempty"`
	DocumentType   string     `db:"document_type" json:"document_type"` // pr, po, shipment, lpb
	DocumentNumber string     `db:"document_number" json:"document_number"`
	CurrentStatus  string     `db:"current_status" json:"current_status"`
	PreviousStatus *string    `db:"previous_status" json:"previous_status,omitempty"`
	ChangedBy      uuid.UUID  `db:"changed_by" json:"changed_by"`
	ChangedByName  string     `db:"changed_by_name" json:"changed_by_name,omitempty"`
	ChangedAt      time.Time  `db:"changed_at" json:"changed_at"`
	Notes          *string    `db:"notes" json:"notes,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
}

// ============================================
// ACTIVITY LOG
// ============================================

type ActivityLog struct {
	ID          uuid.UUID              `db:"id" json:"id"`
	UserID      uuid.UUID              `db:"user_id" json:"user_id"`
	UserEmail   string                 `db:"user_email" json:"user_email"`
	UserRole    string                 `db:"user_role" json:"user_role"`
	Action      string                 `db:"action" json:"action"`           // create, update, delete, approve, reject
	EntityType  string                 `db:"entity_type" json:"entity_type"` // pr, po, product, supplier
	EntityID    *uuid.UUID             `db:"entity_id" json:"entity_id,omitempty"`
	EntityName  *string                `db:"entity_name" json:"entity_name,omitempty"`
	Description *string                `db:"description" json:"description,omitempty"`
	OldData     map[string]interface{} `db:"old_data" json:"old_data,omitempty"`
	NewData     map[string]interface{} `db:"new_data" json:"new_data,omitempty"`
	IPAddress   *string                `db:"ip_address" json:"ip_address,omitempty"`
	UserAgent   *string                `db:"user_agent" json:"user_agent,omitempty"`
	CreatedAt   time.Time              `db:"created_at" json:"created_at"`
}

// ============================================
// ITEM TRACKING
// ============================================

type ItemTracking struct {
	ID                uuid.UUID  `db:"id" json:"id"`
	PRItemID          *uuid.UUID `db:"pr_item_id" json:"pr_item_id,omitempty"`
	POItemID          *uuid.UUID `db:"po_item_id" json:"po_item_id,omitempty"`
	ShipmentItemID    *uuid.UUID `db:"shipment_item_id" json:"shipment_item_id,omitempty"`
	LPBItemID         *uuid.UUID `db:"lpb_item_id" json:"lpb_item_id,omitempty"`
	InventoryID       *uuid.UUID `db:"inventory_id" json:"inventory_id,omitempty"`
	AssetID           *uuid.UUID `db:"asset_id" json:"asset_id,omitempty"`
	ProductID         *uuid.UUID `db:"product_id" json:"product_id,omitempty"`
	ProductCode       *string    `db:"product_code" json:"product_code,omitempty"`
	ItemName          string     `db:"item_name" json:"item_name"`
	CategoryID        uuid.UUID  `db:"category_id" json:"category_id"`
	CategoryName      string     `db:"category_name" json:"category_name,omitempty"`
	QuantityRequested *int       `db:"quantity_requested" json:"quantity_requested,omitempty"`
	QuantityOrdered   *int       `db:"quantity_ordered" json:"quantity_ordered,omitempty"`
	QuantityShipped   *int       `db:"quantity_shipped" json:"quantity_shipped,omitempty"`
	QuantityReceived  *int       `db:"quantity_received" json:"quantity_received,omitempty"`
	QuantityInStock   *int       `db:"quantity_in_stock" json:"quantity_in_stock,omitempty"`
	Unit              string     `db:"unit" json:"unit"`
	CurrentStage      string     `db:"current_stage" json:"current_stage"` // requested, ordered, shipped, received, in_stock
	IsComplete        bool       `db:"is_complete" json:"is_complete"`
	CreatedAt         time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at" json:"updated_at"`
}

// ============================================
// AUDIT TRAIL
// ============================================

type AuditTrail struct {
	ID            uuid.UUID              `db:"id" json:"id"`
	TableName     string                 `db:"table_name" json:"table_name"`
	RecordID      uuid.UUID              `db:"record_id" json:"record_id"`
	Operation     string                 `db:"operation" json:"operation"` // INSERT, UPDATE, DELETE
	UserID        *uuid.UUID             `db:"user_id" json:"user_id,omitempty"`
	Username      *string                `db:"username" json:"username,omitempty"`
	OldValues     map[string]interface{} `db:"old_values" json:"old_values,omitempty"`
	NewValues     map[string]interface{} `db:"new_values" json:"new_values,omitempty"`
	ChangedFields []string               `db:"changed_fields" json:"changed_fields,omitempty"`
	PerformedAt   time.Time              `db:"performed_at" json:"performed_at"`
	IPAddress     *string                `db:"ip_address" json:"ip_address,omitempty"`
	UserAgent     *string                `db:"user_agent" json:"user_agent,omitempty"`
}

// ============================================
// NOTIFICATION HISTORY
// ============================================

type NotificationHistory struct {
	ID               uuid.UUID  `db:"id" json:"id"`
	UserID           *uuid.UUID `db:"user_id" json:"user_id,omitempty"`
	RecipientEmail   string     `db:"recipient_email" json:"recipient_email"`
	NotificationType string     `db:"notification_type" json:"notification_type"`
	Title            string     `db:"title" json:"title"`
	Message          string     `db:"message" json:"message"`
	EntityType       *string    `db:"entity_type" json:"entity_type,omitempty"`
	EntityID         *uuid.UUID `db:"entity_id" json:"entity_id,omitempty"`
	EntityReference  *string    `db:"entity_reference" json:"entity_reference,omitempty"`
	Status           string     `db:"status" json:"status"` // sent, delivered, read, failed
	SentAt           time.Time  `db:"sent_at" json:"sent_at"`
	ReadAt           *time.Time `db:"read_at" json:"read_at,omitempty"`
	CreatedAt        time.Time  `db:"created_at" json:"created_at"`
}

// ============================================
// PURCHASE FLOW SUMMARY (from view)
// ============================================

type PurchaseFlowSummary struct {
	PRID                uuid.UUID  `db:"pr_id" json:"pr_id"`
	PRNumber            string     `db:"pr_number" json:"pr_number"`
	DivisionID          uuid.UUID  `db:"division_id" json:"division_id"`
	DivisionCode        string     `db:"division_code" json:"division_code"`
	DivisionName        string     `db:"division_name" json:"division_name"`
	ProcessingType      string     `db:"processing_type" json:"processing_type"`
	PRStatus            string     `db:"pr_status" json:"pr_status"`
	PRCreatedAt         time.Time  `db:"pr_created_at" json:"pr_created_at"`
	POID                *uuid.UUID `db:"po_id" json:"po_id,omitempty"`
	PONumber            *string    `db:"po_number" json:"po_number,omitempty"`
	POStatus            *string    `db:"po_status" json:"po_status,omitempty"`
	ShipmentStatus      *string    `db:"shipment_status" json:"shipment_status,omitempty"`
	POCreatedAt         *time.Time `db:"po_created_at" json:"po_created_at,omitempty"`
	ShipmentID          *uuid.UUID `db:"shipment_id" json:"shipment_id,omitempty"`
	ShipmentNumber      *string    `db:"shipment_number" json:"shipment_number,omitempty"`
	ShipmentStatusField *string    `db:"shipment_status_field" json:"shipment_status_field,omitempty"`
	ShipmentCreatedAt   *time.Time `db:"shipment_created_at" json:"shipment_created_at,omitempty"`
	LPBID               *uuid.UUID `db:"lpb_id" json:"lpb_id,omitempty"`
	LPBNumber           *string    `db:"lpb_number" json:"lpb_number,omitempty"`
	LPBStatus           *string    `db:"lpb_status" json:"lpb_status,omitempty"`
	PaymentStatus       *string    `db:"payment_status" json:"payment_status,omitempty"`
	LPBCreatedAt        *time.Time `db:"lpb_created_at" json:"lpb_created_at,omitempty"`
	DaysSincePR         *float64   `db:"days_since_pr" json:"days_since_pr,omitempty"`
	OverallStatus       string     `db:"overall_status" json:"overall_status"`
}

// ============================================
// TRACKING TIMELINE (Helper)
// ============================================

type TrackingTimeline struct {
	Stage          string    `db:"stage" json:"stage"`
	DocumentNumber string    `db:"document_number" json:"document_number"`
	Status         string    `db:"status" json:"status"`
	ChangedAt      time.Time `db:"changed_at" json:"changed_at"`
	ChangedByName  string    `db:"changed_by_name" json:"changed_by_name"`
}

// ============================================
// REQUEST DTOs
// ============================================

type CreateDocumentTrackingRequest struct {
	PRID           *uuid.UUID `json:"pr_id"`
	POID           *uuid.UUID `json:"po_id"`
	ShipmentID     *uuid.UUID `json:"shipment_id"`
	LPBID          *uuid.UUID `json:"lpb_id"`
	DocumentType   string     `json:"document_type" binding:"required"`
	DocumentNumber string     `json:"document_number" binding:"required"`
	CurrentStatus  string     `json:"current_status" binding:"required"`
	PreviousStatus *string    `json:"previous_status"`
	Notes          *string    `json:"notes"`
}

type CreateActivityLogRequest struct {
	Action      string                 `json:"action" binding:"required"`
	EntityType  string                 `json:"entity_type" binding:"required"`
	EntityID    *uuid.UUID             `json:"entity_id"`
	EntityName  *string                `json:"entity_name"`
	Description *string                `json:"description"`
	OldData     map[string]interface{} `json:"old_data"`
	NewData     map[string]interface{} `json:"new_data"`
}

type CreateItemTrackingRequest struct {
	PRItemID          *uuid.UUID `json:"pr_item_id"`
	ProductID         *uuid.UUID `json:"product_id"`
	ItemName          string     `json:"item_name" binding:"required"`
	CategoryID        uuid.UUID  `json:"category_id" binding:"required"`
	QuantityRequested int        `json:"quantity_requested" binding:"required,min=1"`
	Unit              string     `json:"unit" binding:"required"`
}

type UpdateItemTrackingRequest struct {
	POItemID         *uuid.UUID `json:"po_item_id"`
	ShipmentItemID   *uuid.UUID `json:"shipment_item_id"`
	LPBItemID        *uuid.UUID `json:"lpb_item_id"`
	InventoryID      *uuid.UUID `json:"inventory_id"`
	AssetID          *uuid.UUID `json:"asset_id"`
	QuantityOrdered  *int       `json:"quantity_ordered"`
	QuantityShipped  *int       `json:"quantity_shipped"`
	QuantityReceived *int       `json:"quantity_received"`
	QuantityInStock  *int       `json:"quantity_in_stock"`
	CurrentStage     string     `json:"current_stage" binding:"required"`
	IsComplete       bool       `json:"is_complete"`
}

type DashboardStats struct {
	TotalPR           int        `json:"total_pr"`
	TotalPO           int        `json:"total_po"`
	TotalLPB          int        `json:"total_lpb"`
	TotalPayments     int        `json:"total_payments"`
	PendingPR         int        `json:"pending_pr"`
	PendingPO         int        `json:"pending_po"`
	PendingPayments   int        `json:"pending_payments"`
	OverduePayments   int        `json:"overdue_payments"`
	LowStockItems     int        `json:"low_stock_items"`
	IncomingShipments int        `json:"incoming_shipments"`
	TotalSpending     float64    `json:"total_spending"`
	GeneratedAt       time.Time  `json:"generated_at"`
	DivisionID        *uuid.UUID `json:"division_id,omitempty"`
}

type DashboardStatsFilter struct {
	DivisionID *uuid.UUID
	FromDate   *time.Time
	ToDate     *time.Time
}

// ============================================
// FILTERS
// ============================================

type DocumentTrackingFilter struct {
	PRID          *uuid.UUID
	POID          *uuid.UUID
	ShipmentID    *uuid.UUID
	LPBID         *uuid.UUID
	DocumentType  *string
	CurrentStatus *string
	ChangedBy     *uuid.UUID
	FromDate      *time.Time
	ToDate        *time.Time
}

type ActivityLogFilter struct {
	UserID     *uuid.UUID
	Action     *string
	EntityType *string
	EntityID   *uuid.UUID
	FromDate   *time.Time
	ToDate     *time.Time
	Search     *string
}

type ItemTrackingFilter struct {
	ProductID    *uuid.UUID
	CategoryID   *uuid.UUID
	CurrentStage *string
	IsComplete   *bool
	Search       *string
}

type PurchaseFlowFilter struct {
	DivisionID     *uuid.UUID
	ProcessingType *string
	OverallStatus  *string
	FromDate       *time.Time
	ToDate         *time.Time
	Search         *string
}

// ============================================
// REPOSITORY INTERFACES
// ============================================

type DocumentTrackingRepository interface {
	GetAll(filter DocumentTrackingFilter) ([]DocumentTracking, error)
	GetByID(id uuid.UUID) (*DocumentTracking, error)
	GetByPRID(prID uuid.UUID) ([]DocumentTracking, error)
	GetByPOID(poID uuid.UUID) ([]DocumentTracking, error)
	GetTimeLine(prID uuid.UUID) ([]TrackingTimeline, error)
	Create(tracking *DocumentTracking) error
	Delete(id uuid.UUID) error
}

type ActivityLogRepository interface {
	GetAll(filter ActivityLogFilter) ([]ActivityLog, error)
	GetByID(id uuid.UUID) (*ActivityLog, error)
	GetByUserID(userID uuid.UUID, limit int) ([]ActivityLog, error)
	GetByEntity(entityType string, entityID uuid.UUID) ([]ActivityLog, error)
	Create(log *ActivityLog) error
}

type ItemTrackingRepository interface {
	GetAll(filter ItemTrackingFilter) ([]ItemTracking, error)
	GetByID(id uuid.UUID) (*ItemTracking, error)
	GetByPRItemID(prItemID uuid.UUID) (*ItemTracking, error)
	GetByProductID(productID uuid.UUID) ([]ItemTracking, error)
	Create(tracking *ItemTracking) error
	Update(tracking *ItemTracking) error
	Delete(id uuid.UUID) error
}

type AuditTrailRepository interface {
	GetAll(tableName string, recordID *uuid.UUID, limit int) ([]AuditTrail, error)
	GetByID(id uuid.UUID) (*AuditTrail, error)
	Create(audit *AuditTrail) error
}

type NotificationHistoryRepository interface {
	GetAll(userID *uuid.UUID, status *string, limit int) ([]NotificationHistory, error)
	GetByID(id uuid.UUID) (*NotificationHistory, error)
	Create(notification *NotificationHistory) error
	MarkAsRead(id uuid.UUID) error
}

type PurchaseFlowRepository interface {
	GetSummary(filter PurchaseFlowFilter) ([]PurchaseFlowSummary, error)
	GetByPRID(prID uuid.UUID) (*PurchaseFlowSummary, error)
}

// ============================================
// SERVICE INTERFACES
// ============================================

type TrackingService interface {
	// Document Tracking
	GetAllDocumentTracking(filter DocumentTrackingFilter) ([]DocumentTracking, error)
	GetDocumentTrackingByID(id uuid.UUID) (*DocumentTracking, error)
	GetTrackingTimeline(prID uuid.UUID) ([]TrackingTimeline, error)
	TrackDocumentChange(req *CreateDocumentTrackingRequest, changedBy uuid.UUID) (*DocumentTracking, error)

	// Activity Log
	GetAllActivityLogs(filter ActivityLogFilter) ([]ActivityLog, error)
	GetActivityLogByID(id uuid.UUID) (*ActivityLog, error)
	GetUserActivityHistory(userID uuid.UUID, limit int) ([]ActivityLog, error)
	LogActivity(req *CreateActivityLogRequest, userID uuid.UUID, ipAddress, userAgent string) error

	// Item Tracking
	GetAllItemTracking(filter ItemTrackingFilter) ([]ItemTracking, error)
	GetItemTrackingByID(id uuid.UUID) (*ItemTracking, error)
	GetItemTrackingByProduct(productID uuid.UUID) ([]ItemTracking, error)
	CreateItemTracking(req *CreateItemTrackingRequest) (*ItemTracking, error)
	UpdateItemTracking(id uuid.UUID, req *UpdateItemTrackingRequest) (*ItemTracking, error)

	// Purchase Flow Summary
	GetPurchaseFlowSummary(filter PurchaseFlowFilter) ([]PurchaseFlowSummary, error)
	GetFlowDetailsByPR(prID uuid.UUID) (*PurchaseFlowSummary, error)

	GetDashboardStats(filter DashboardStatsFilter) (*DashboardStats, error)
}

type AuditService interface {
	GetAuditTrail(tableName string, recordID *uuid.UUID, limit int) ([]AuditTrail, error)
	LogAudit(tableName string, recordID uuid.UUID, operation string, userID uuid.UUID, oldValues, newValues map[string]interface{}) error
}

type NotificationService interface {
	GetNotifications(userID *uuid.UUID, status *string, limit int) ([]NotificationHistory, error)
	SendNotification(userID uuid.UUID, notificationType, title, message string, entityType *string, entityID *uuid.UUID, entityRef *string) error
	MarkNotificationAsRead(id uuid.UUID) error
}
