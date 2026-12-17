package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type trackingService struct {
	docTrackingRepo  domain.DocumentTrackingRepository
	activityLogRepo  domain.ActivityLogRepository
	itemTrackingRepo domain.ItemTrackingRepository
	flowRepo         domain.PurchaseFlowRepository
	userRepo         domain.UserRepository
	categoryRepo     domain.CategoryRepository
	productRepo      domain.ProductRepository
}

func NewTrackingService(
	docTrackingRepo domain.DocumentTrackingRepository,
	activityLogRepo domain.ActivityLogRepository,
	itemTrackingRepo domain.ItemTrackingRepository,
	flowRepo domain.PurchaseFlowRepository,
	userRepo domain.UserRepository,
	categoryRepo domain.CategoryRepository,
	productRepo domain.ProductRepository,
) domain.TrackingService {
	return &trackingService{
		docTrackingRepo:  docTrackingRepo,
		activityLogRepo:  activityLogRepo,
		itemTrackingRepo: itemTrackingRepo,
		flowRepo:         flowRepo,
		userRepo:         userRepo,
		categoryRepo:     categoryRepo,
		productRepo:      productRepo,
	}
}

// ============================================
// DOCUMENT TRACKING METHODS
// ============================================

func (s *trackingService) GetAllDocumentTracking(filter domain.DocumentTrackingFilter) ([]domain.DocumentTracking, error) {
	trackings, err := s.docTrackingRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get document tracking: %w", err)
	}
	return trackings, nil
}

func (s *trackingService) GetDocumentTrackingByID(id uuid.UUID) (*domain.DocumentTracking, error) {
	tracking, err := s.docTrackingRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("document tracking not found: %w", err)
	}
	return tracking, nil
}

func (s *trackingService) GetTrackingTimeline(prID uuid.UUID) ([]domain.TrackingTimeline, error) {
	timeline, err := s.docTrackingRepo.GetTimeLine(prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tracking timeline: %w", err)
	}
	return timeline, nil
}

func (s *trackingService) TrackDocumentChange(
	req *domain.CreateDocumentTrackingRequest,
	changedBy uuid.UUID,
) (*domain.DocumentTracking, error) {
	// Validate that at least one document ID is provided
	if req.PRID == nil && req.POID == nil && req.ShipmentID == nil && req.LPBID == nil {
		return nil, fmt.Errorf("at least one document ID must be provided")
	}

	// Validate document type matches provided ID
	switch req.DocumentType {
	case "pr":
		if req.PRID == nil {
			return nil, fmt.Errorf("PR ID is required for document type 'pr'")
		}
	case "po":
		if req.POID == nil {
			return nil, fmt.Errorf("PO ID is required for document type 'po'")
		}
	case "shipment":
		if req.ShipmentID == nil {
			return nil, fmt.Errorf("Shipment ID is required for document type 'shipment'")
		}
	case "lpb":
		if req.LPBID == nil {
			return nil, fmt.Errorf("LPB ID is required for document type 'lpb'")
		}
	default:
		return nil, fmt.Errorf("invalid document type: %s", req.DocumentType)
	}

	tracking := &domain.DocumentTracking{
		PRID:           req.PRID,
		POID:           req.POID,
		ShipmentID:     req.ShipmentID,
		LPBID:          req.LPBID,
		DocumentType:   req.DocumentType,
		DocumentNumber: req.DocumentNumber,
		CurrentStatus:  req.CurrentStatus,
		PreviousStatus: req.PreviousStatus,
		ChangedBy:      changedBy,
		ChangedAt:      time.Now(),
		Notes:          req.Notes,
	}

	err := s.docTrackingRepo.Create(tracking)
	if err != nil {
		return nil, fmt.Errorf("failed to create document tracking: %w", err)
	}

	return tracking, nil
}

// ============================================
// ACTIVITY LOG METHODS
// ============================================

func (s *trackingService) GetAllActivityLogs(filter domain.ActivityLogFilter) ([]domain.ActivityLog, error) {
	logs, err := s.activityLogRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get activity logs: %w", err)
	}
	return logs, nil
}

func (s *trackingService) GetActivityLogByID(id uuid.UUID) (*domain.ActivityLog, error) {
	log, err := s.activityLogRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("activity log not found: %w", err)
	}
	return log, nil
}

func (s *trackingService) GetUserActivityHistory(userID uuid.UUID, limit int) ([]domain.ActivityLog, error) {
	if limit <= 0 {
		limit = 100
	}

	logs, err := s.activityLogRepo.GetByUserID(userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get user activity history: %w", err)
	}
	return logs, nil
}

func (s *trackingService) LogActivity(
	req *domain.CreateActivityLogRequest,
	userID uuid.UUID,
	ipAddress, userAgent string,
) error {
	// Get user info
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	log := &domain.ActivityLog{
		UserID:      userID,
		UserEmail:   user.Email,
		UserRole:    user.Role,
		Action:      req.Action,
		EntityType:  req.EntityType,
		EntityID:    req.EntityID,
		EntityName:  req.EntityName,
		Description: req.Description,
		OldData:     req.OldData,
		NewData:     req.NewData,
		IPAddress:   &ipAddress,
		UserAgent:   &userAgent,
	}

	err = s.activityLogRepo.Create(log)
	if err != nil {
		return fmt.Errorf("failed to log activity: %w", err)
	}

	return nil
}

// ============================================
// ITEM TRACKING METHODS
// ============================================

func (s *trackingService) GetAllItemTracking(filter domain.ItemTrackingFilter) ([]domain.ItemTracking, error) {
	trackings, err := s.itemTrackingRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get item tracking: %w", err)
	}
	return trackings, nil
}

func (s *trackingService) GetItemTrackingByID(id uuid.UUID) (*domain.ItemTracking, error) {
	tracking, err := s.itemTrackingRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("item tracking not found: %w", err)
	}
	return tracking, nil
}

func (s *trackingService) GetItemTrackingByProduct(productID uuid.UUID) ([]domain.ItemTracking, error) {
	trackings, err := s.itemTrackingRepo.GetByProductID(productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get item tracking by product: %w", err)
	}
	return trackings, nil
}

func (s *trackingService) CreateItemTracking(req *domain.CreateItemTrackingRequest) (*domain.ItemTracking, error) {
	// Validate category exists
	_, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("category not found")
	}

	// Get product details if product_id provided
	var productCode *string
	if req.ProductID != nil {
		product, err := s.productRepo.GetByID(*req.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found")
		}
		productCode = &product.ProductCode
	}

	tracking := &domain.ItemTracking{
		PRItemID:          req.PRItemID,
		ProductID:         req.ProductID,
		ProductCode:       productCode,
		ItemName:          req.ItemName,
		CategoryID:        req.CategoryID,
		QuantityRequested: &req.QuantityRequested,
		Unit:              req.Unit,
		CurrentStage:      "requested",
		IsComplete:        false,
	}

	err = s.itemTrackingRepo.Create(tracking)
	if err != nil {
		return nil, fmt.Errorf("failed to create item tracking: %w", err)
	}

	return tracking, nil
}

func (s *trackingService) UpdateItemTracking(id uuid.UUID, req *domain.UpdateItemTrackingRequest) (*domain.ItemTracking, error) {
	// Get existing tracking
	existing, err := s.itemTrackingRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("item tracking not found: %w", err)
	}

	// Update fields
	if req.POItemID != nil {
		existing.POItemID = req.POItemID
	}
	if req.ShipmentItemID != nil {
		existing.ShipmentItemID = req.ShipmentItemID
	}
	if req.LPBItemID != nil {
		existing.LPBItemID = req.LPBItemID
	}
	if req.InventoryID != nil {
		existing.InventoryID = req.InventoryID
	}
	if req.AssetID != nil {
		existing.AssetID = req.AssetID
	}
	if req.QuantityOrdered != nil {
		existing.QuantityOrdered = req.QuantityOrdered
	}
	if req.QuantityShipped != nil {
		existing.QuantityShipped = req.QuantityShipped
	}
	if req.QuantityReceived != nil {
		existing.QuantityReceived = req.QuantityReceived
	}
	if req.QuantityInStock != nil {
		existing.QuantityInStock = req.QuantityInStock
	}

	existing.CurrentStage = req.CurrentStage
	existing.IsComplete = req.IsComplete

	err = s.itemTrackingRepo.Update(existing)
	if err != nil {
		return nil, fmt.Errorf("failed to update item tracking: %w", err)
	}

	return existing, nil
}

// ============================================
// PURCHASE FLOW SUMMARY METHODS
// ============================================

func (s *trackingService) GetPurchaseFlowSummary(filter domain.PurchaseFlowFilter) ([]domain.PurchaseFlowSummary, error) {
	summaries, err := s.flowRepo.GetSummary(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase flow summary: %w", err)
	}
	return summaries, nil
}

func (s *trackingService) GetFlowDetailsByPR(prID uuid.UUID) (*domain.PurchaseFlowSummary, error) {
	summary, err := s.flowRepo.GetByPRID(prID)
	if err != nil {
		return nil, fmt.Errorf("purchase flow not found: %w", err)
	}
	return summary, nil
}

// ============================================
// DASHBOARD STATS METHODS
// ============================================

func (s *trackingService) GetDashboardStats(filter domain.DashboardStatsFilter) (*domain.DashboardStats, error) {
	stats := &domain.DashboardStats{
		GeneratedAt: time.Now(),
		DivisionID:  filter.DivisionID,
	}

	// Build purchase flow filter for queries
	flowFilter := domain.PurchaseFlowFilter{
		DivisionID: filter.DivisionID,
		FromDate:   filter.FromDate,
		ToDate:     filter.ToDate,
	}

	// Get all purchase flow summaries
	summaries, err := s.flowRepo.GetSummary(flowFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase flow summary: %w", err)
	}

	// Calculate statistics from summaries
	stats.TotalPR = len(summaries)

	poMap := make(map[uuid.UUID]bool)
	lpbMap := make(map[uuid.UUID]bool)

	for _, summary := range summaries {
		// Count unique POs
		if summary.POID != nil {
			poMap[*summary.POID] = true
		}

		// Count unique LPBs
		if summary.LPBID != nil {
			lpbMap[*summary.LPBID] = true
		}

		// Count pending PRs
		if summary.PRStatus == "pending" || summary.PRStatus == "draft" {
			stats.PendingPR++
		}

		// Count pending POs
		if summary.POStatus != nil && (*summary.POStatus == "pending" || *summary.POStatus == "draft") {
			stats.PendingPO++
		}

		// Count pending payments
		if summary.PaymentStatus != nil && *summary.PaymentStatus == "pending" {
			stats.PendingPayments++
		}

		// Count overdue payments
		if summary.PaymentStatus != nil && *summary.PaymentStatus == "overdue" {
			stats.OverduePayments++
		}

		// Count incoming shipments
		if summary.ShipmentStatusField != nil &&
			(*summary.ShipmentStatusField == "in_transit" || *summary.ShipmentStatusField == "preparing") {
			stats.IncomingShipments++
		}
	}

	stats.TotalPO = len(poMap)
	stats.TotalLPB = len(lpbMap)

	// Count low stock items from item tracking
	itemFilter := domain.ItemTrackingFilter{
		IsComplete: boolPtr(false),
	}
	items, err := s.itemTrackingRepo.GetAll(itemFilter)
	if err == nil {
		for _, item := range items {
			if item.QuantityInStock != nil && item.QuantityRequested != nil {
				if *item.QuantityInStock < (*item.QuantityRequested / 10) {
					stats.LowStockItems++
				}
			}
		}
	}

	stats.TotalSpending = 0.0
	stats.TotalPayments = stats.PendingPayments + stats.OverduePayments

	return stats, nil
}

// Helper function
func boolPtr(b bool) *bool {
	return &b
}
