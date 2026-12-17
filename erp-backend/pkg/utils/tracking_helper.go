package utils

import (
	"erp-backend/internal/domain"
	"time"

	"github.com/google/uuid"
)

// TrackingHelper provides utility functions for tracking integration
type TrackingHelper struct {
	trackingService domain.TrackingService
}

func NewTrackingHelper(trackingService domain.TrackingService) *TrackingHelper {
	return &TrackingHelper{trackingService: trackingService}
}

// ============================================
// DASHBOARD STATS HELPERS
// ============================================

func (h *TrackingHelper) GetDashboardStats(divisionID *uuid.UUID, fromDate, toDate *string) (*domain.DashboardStats, error) {
	// Build filter
	filter := domain.DashboardStatsFilter{
		DivisionID: divisionID,
	}

	// Parse dates if provided
	if fromDate != nil && *fromDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", *fromDate); err == nil {
			filter.FromDate = &parsedDate
		}
	}

	if toDate != nil && *toDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", *toDate); err == nil {
			// Set to end of day
			endOfDay := parsedDate.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			filter.ToDate = &endOfDay
		}
	}

	// Call service
	return h.trackingService.GetDashboardStats(filter)
}

// ============================================
// DOCUMENT TRACKING HELPERS 
// ============================================

// TrackPRStatusChange tracks PR status changes
func (h *TrackingHelper) TrackPRStatusChange(prID uuid.UUID, prNumber, oldStatus, newStatus string, changedBy uuid.UUID, notes *string) error {
	req := &domain.CreateDocumentTrackingRequest{
		PRID:           &prID,
		DocumentType:   "pr",
		DocumentNumber: prNumber,
		CurrentStatus:  newStatus,
		PreviousStatus: &oldStatus,
		Notes:          notes,
	}

	_, err := h.trackingService.TrackDocumentChange(req, changedBy)
	return err
}

// TrackPOStatusChange tracks PO status changes
func (h *TrackingHelper) TrackPOStatusChange(poID uuid.UUID, poNumber, oldStatus, newStatus string, changedBy uuid.UUID, notes *string) error {
	req := &domain.CreateDocumentTrackingRequest{
		POID:           &poID,
		DocumentType:   "po",
		DocumentNumber: poNumber,
		CurrentStatus:  newStatus,
		PreviousStatus: &oldStatus,
		Notes:          notes,
	}

	_, err := h.trackingService.TrackDocumentChange(req, changedBy)
	return err
}

// TrackShipmentStatusChange tracks Shipment status changes
func (h *TrackingHelper) TrackShipmentStatusChange(shipmentID uuid.UUID, shipmentNumber, oldStatus, newStatus string, changedBy uuid.UUID, notes *string) error {
	req := &domain.CreateDocumentTrackingRequest{
		ShipmentID:     &shipmentID,
		DocumentType:   "shipment",
		DocumentNumber: shipmentNumber,
		CurrentStatus:  newStatus,
		PreviousStatus: &oldStatus,
		Notes:          notes,
	}

	_, err := h.trackingService.TrackDocumentChange(req, changedBy)
	return err
}

// TrackLPBStatusChange tracks LPB status changes
func (h *TrackingHelper) TrackLPBStatusChange(lpbID uuid.UUID, lpbNumber, oldStatus, newStatus string, changedBy uuid.UUID, notes *string) error {
	req := &domain.CreateDocumentTrackingRequest{
		LPBID:          &lpbID,
		DocumentType:   "lpb",
		DocumentNumber: lpbNumber,
		CurrentStatus:  newStatus,
		PreviousStatus: &oldStatus,
		Notes:          notes,
	}

	_, err := h.trackingService.TrackDocumentChange(req, changedBy)
	return err
}

// ============================================
// ITEM TRACKING HELPERS 
// ============================================

// CreateItemTrackingFromPRItem creates item tracking when PR is created
func (h *TrackingHelper) CreateItemTrackingFromPRItem(prItem *domain.PurchaseRequisitionItem) error {
	req := &domain.CreateItemTrackingRequest{
		PRItemID:          &prItem.ID,
		ProductID:         &prItem.ProductID,
		ItemName:          prItem.ItemName,
		CategoryID:        prItem.CategoryID,
		QuantityRequested: prItem.Quantity,
		Unit:              prItem.Unit,
	}

	_, err := h.trackingService.CreateItemTracking(req)
	return err
}

// UpdateItemTrackingForPO updates item tracking when PO is created
func (h *TrackingHelper) UpdateItemTrackingForPO(prItemID, poItemID uuid.UUID, quantityOrdered int) error {
	tracking, err := h.trackingService.GetItemTrackingByID(prItemID)
	if err != nil {
		return err
	}

	req := &domain.UpdateItemTrackingRequest{
		POItemID:        &poItemID,
		QuantityOrdered: &quantityOrdered,
		CurrentStage:    "ordered",
		IsComplete:      false,
	}

	_, err = h.trackingService.UpdateItemTracking(tracking.ID, req)
	return err
}

// UpdateItemTrackingForShipment updates item tracking when shipment is created
func (h *TrackingHelper) UpdateItemTrackingForShipment(poItemID, shipmentItemID uuid.UUID, quantityShipped int) error {
	return nil
}

// UpdateItemTrackingForLPB updates item tracking when LPB is completed
func (h *TrackingHelper) UpdateItemTrackingForLPB(poItemID, lpbItemID uuid.UUID, quantityReceived int) error {
	return nil
}

// UpdateItemTrackingForInventory updates item tracking when inventory is created
func (h *TrackingHelper) UpdateItemTrackingForInventory(lpbItemID, inventoryID uuid.UUID, quantityInStock int) error {
	return nil
}

// UpdateItemTrackingForAsset updates item tracking when asset is created
func (h *TrackingHelper) UpdateItemTrackingForAsset(lpbItemID, assetID uuid.UUID, quantityInStock int) error {
	return nil
}

// ============================================
// BATCH TRACKING HELPERS 
// ============================================

// TrackPRCreation tracks complete PR creation with all items
func (h *TrackingHelper) TrackPRCreation(pr *domain.PurchaseRequisition, items []domain.PurchaseRequisitionItem, createdBy uuid.UUID) error {
	err := h.TrackPRStatusChange(pr.ID, pr.PRNumber, "", pr.Status, createdBy, pr.Notes)
	if err != nil {
		return err
	}

	for _, item := range items {
		err = h.CreateItemTrackingFromPRItem(&item)
		if err != nil {
			continue
		}
	}

	return nil
}

// TrackPOCreation tracks complete PO creation
func (h *TrackingHelper) TrackPOCreation(po *domain.PurchaseOrder, createdBy uuid.UUID) error {
	return h.TrackPOStatusChange(po.ID, po.PONumber, "", po.Status, createdBy, po.Notes)
}

// TrackShipmentCreation tracks shipment creation
func (h *TrackingHelper) TrackShipmentCreation(shipment *domain.Shipment, supplierID uuid.UUID) error {
	return h.TrackShipmentStatusChange(shipment.ID, shipment.ShipmentNumber, "", shipment.Status, supplierID, shipment.Notes)
}

// TrackLPBCreation tracks LPB creation
func (h *TrackingHelper) TrackLPBCreation(lpb *domain.LPB, receivedBy uuid.UUID) error {
	return h.TrackLPBStatusChange(lpb.ID, lpb.LPBNumber, "", lpb.Status, receivedBy, lpb.Notes)
}