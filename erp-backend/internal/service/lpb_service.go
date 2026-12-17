package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type lpbService struct {
	lpbRepo          domain.LPBRepository
	poRepo           domain.PurchaseOrderRepository
	shipmentRepo     domain.ShipmentRepository
	inventoryService domain.InventoryService
	assetService     domain.AssetService
}

func NewLPBService(
	lpbRepo domain.LPBRepository,
	poRepo domain.PurchaseOrderRepository,
	shipmentRepo domain.ShipmentRepository,
	inventoryService domain.InventoryService,
	assetService domain.AssetService,
) domain.LPBService {
	return &lpbService{
		lpbRepo:          lpbRepo,
		poRepo:           poRepo,
		shipmentRepo:     shipmentRepo,
		inventoryService: inventoryService,
		assetService:     assetService,
	}
}

// ============================================
// HELPER: Generate LPB Number
// ============================================

func (s *lpbService) generateLPBNumber(year int, month int) (string, error) {
	lastLPBNumber, err := s.lpbRepo.GetLastLPBNumber(year, month)

	var sequence int
	if err != nil || lastLPBNumber == "" {
		sequence = 1
	} else {
		parts := strings.Split(lastLPBNumber, "-")
		if len(parts) != 3 {
			return "", fmt.Errorf("invalid LPB number format: %s", lastLPBNumber)
		}

		lastSeq, err := strconv.Atoi(parts[2])
		if err != nil {
			return "", fmt.Errorf("failed to parse sequence number: %w", err)
		}
		sequence = lastSeq + 1
	}

	lpbNumber := fmt.Sprintf("LPB-%d%02d-%03d", year, month, sequence)
	return lpbNumber, nil
}

// ============================================
// SERVICE METHODS
// ============================================

func (s *lpbService) GetAllLPBs(filter domain.LPBFilter) ([]domain.LPB, error) {
	lpbs, err := s.lpbRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPBs: %w", err)
	}

	for i := range lpbs {
		items, err := s.lpbRepo.GetItemsByLPBID(lpbs[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for LPB %s: %w", lpbs[i].LPBNumber, err)
		}
		lpbs[i].Items = items
	}

	return lpbs, nil
}

func (s *lpbService) GetLPBByID(id uuid.UUID) (*domain.LPB, error) {
	lpb, err := s.lpbRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("LPB not found: %w", err)
	}

	items, err := s.lpbRepo.GetItemsByLPBID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPB items: %w", err)
	}
	lpb.Items = items

	return lpb, nil
}

func (s *lpbService) GetLPBsByPOID(poID uuid.UUID) ([]domain.LPB, error) {
	lpbs, err := s.lpbRepo.GetByPOID(poID)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPBs by PO ID: %w", err)
	}

	for i := range lpbs {
		items, err := s.lpbRepo.GetItemsByLPBID(lpbs[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for LPB %s: %w", lpbs[i].LPBNumber, err)
		}
		lpbs[i].Items = items
	}

	return lpbs, nil
}

func (s *lpbService) CreateLPB(req *domain.CreateLPBRequest, receivedBy uuid.UUID) (*domain.LPB, error) {
	po, err := s.poRepo.GetByID(req.POID)
	if err != nil {
		return nil, fmt.Errorf("purchase order not found")
	}

	if po.Status != "approved" {
		return nil, fmt.Errorf("can only create LPB for approved PO (current status: %s)", po.Status)
	}

	if req.InvoiceNumber != nil && *req.InvoiceNumber != "" {
		if req.InvoiceAmount == nil || *req.InvoiceAmount <= 0 {
			return nil, fmt.Errorf("invoice amount must be greater than 0 when invoice number is provided")
		}
	}

	poItems, err := s.poRepo.GetItemsByPOID(req.POID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PO items: %w", err)
	}

	if len(poItems) == 0 {
		return nil, fmt.Errorf("PO has no items")
	}

	poItemMap := make(map[uuid.UUID]*domain.PurchaseOrderItem)
	for i := range poItems {
		poItemMap[poItems[i].ID] = &poItems[i]
	}

	for _, itemReq := range req.Items {
		poItem, exists := poItemMap[itemReq.POItemID]
		if !exists {
			return nil, fmt.Errorf("PO item not found: %s", itemReq.POItemID)
		}

		if itemReq.QuantityReceived <= 0 {
			return nil, fmt.Errorf("quantity received must be greater than 0 for item '%s'", poItem.ItemName)
		}

		totalReceived, err := s.lpbRepo.GetTotalReceivedByPOItemID(itemReq.POItemID)
		if err != nil {
			return nil, fmt.Errorf("failed to get total received: %w", err)
		}

		if totalReceived+itemReq.QuantityReceived > poItem.Quantity {
			return nil, fmt.Errorf("quantity received (%d) exceeds remaining quantity for item '%s' (ordered: %d, already received: %d, remaining: %d)",
				itemReq.QuantityReceived, poItem.ItemName, poItem.Quantity, totalReceived, poItem.Quantity-totalReceived)
		}
	}

	now := time.Now()
	if req.ReceiptDate != nil {
		now = *req.ReceiptDate
	}
	lpbNumber, err := s.generateLPBNumber(now.Year(), int(now.Month()))
	if err != nil {
		return nil, fmt.Errorf("failed to generate LPB number: %w", err)
	}

	// Include beacukai fields
	lpb := &domain.LPB{
		LPBNumber:     lpbNumber,
		POID:          req.POID,
		ShipmentID:    req.ShipmentID,
		ReceiptDate:   now,
		ReceivedBy:    receivedBy,
		Status:        "draft",
		Notes:         req.Notes,
		InvoiceNumber: req.InvoiceNumber,
		InvoiceAmount: req.InvoiceAmount,
		PaymentStatus: "unpaid",
		BeacukaiDoc:   req.BeacukaiDoc,
		BeacukaiTgl:   req.BeacukaiTgl,
		BeacukaiNo:    req.BeacukaiNo,
		BeacukaiNoAju: req.BeacukaiNoAju,
	}

	fmt.Printf("DEBUG: Creating LPB with Beacukai - Doc: %v, Tgl: %v, No: %v, Aju: %v\n",
		lpb.BeacukaiDoc, lpb.BeacukaiTgl, lpb.BeacukaiNo, lpb.BeacukaiNoAju)

	err = s.lpbRepo.Create(lpb)
	if err != nil {
		return nil, fmt.Errorf("failed to create LPB: %w", err)
	}

	// Include beacukai fields per item
	for _, itemReq := range req.Items {
		poItem := poItemMap[itemReq.POItemID]

		item := &domain.LPBItem{
			LPBID:            lpb.ID,
			POItemID:         itemReq.POItemID,
			ItemName:         poItem.ItemName,
			QuantityOrdered:  poItem.Quantity,
			QuantityReceived: itemReq.QuantityReceived,
			Unit:             poItem.Unit,
			Notes:            itemReq.Notes,
			BeacukaiDoc:      itemReq.BeacukaiDoc,
			BeacukaiTgl:      itemReq.BeacukaiTgl,
			BeacukaiNo:       itemReq.BeacukaiNo,
			BeacukaiNoAju:    itemReq.BeacukaiNoAju,
		}

		err = s.lpbRepo.CreateItem(item)
		if err != nil {
			_ = s.lpbRepo.Delete(lpb.ID)
			return nil, fmt.Errorf("failed to create LPB item '%s': %w", poItem.ItemName, err)
		}
	}

	createdLPB, err := s.GetLPBByID(lpb.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created LPB: %w", err)
	}

	fmt.Printf("DEBUG: Final LPB - ID: %s, Beacukai No: %v, Aju: %v\n",
		createdLPB.ID, createdLPB.BeacukaiNo, createdLPB.BeacukaiNoAju)

	return createdLPB, nil
}

func (s *lpbService) CreateLPBFromShipment(shipmentID uuid.UUID, receivedBy uuid.UUID) (*domain.LPB, error) {
	shipment, err := s.shipmentRepo.GetByID(shipmentID)
	if err != nil {
		return nil, fmt.Errorf("shipment not found")
	}

	if shipment.InvoiceNumber == nil || *shipment.InvoiceNumber == "" {
		return nil, fmt.Errorf("shipment does not have invoice number")
	}

	if shipment.InvoiceAmount == nil || *shipment.InvoiceAmount <= 0 {
		return nil, fmt.Errorf("shipment does not have valid invoice amount")
	}

	existingLPB, _ := s.lpbRepo.GetByShipmentID(shipmentID)
	if existingLPB != nil {
		return nil, fmt.Errorf("LPB already exists for this shipment: %s", existingLPB.LPBNumber)
	}

	shipmentItems, err := s.shipmentRepo.GetItemsByShipmentID(shipmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment items: %w", err)
	}

	lpbItems := []domain.CreateLPBItemRequest{}
	for _, shipItem := range shipmentItems {
		lpbItems = append(lpbItems, domain.CreateLPBItemRequest{
			POItemID:         shipItem.POItemID,
			QuantityReceived: shipItem.QuantityShipped,
			Notes:            shipItem.Notes,
		})
	}

	// Include beacukai from shipment (if exists)
	req := &domain.CreateLPBRequest{
		POID:          shipment.POID,
		ShipmentID:    &shipmentID,
		ReceiptDate:   &shipment.ShipmentDate,
		InvoiceNumber: shipment.InvoiceNumber,
		InvoiceAmount: shipment.InvoiceAmount,
		BeacukaiDoc:   shipment.BeacukaiDoc,
		BeacukaiTgl:   shipment.BeacukaiTgl,
		BeacukaiNo:    shipment.BeacukaiNo,
		BeacukaiNoAju: shipment.BeacukaiNoAju,
		Items:         lpbItems,
	}

	return s.CreateLPB(req, receivedBy)
}

func (s *lpbService) UpdateLPB(id uuid.UUID, req *domain.UpdateLPBRequest, userID uuid.UUID) (*domain.LPB, error) {
	existing, err := s.lpbRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("LPB not found: %w", err)
	}

	if existing.Status != "draft" {
		return nil, fmt.Errorf("cannot update LPB with status: %s", existing.Status)
	}

	poItems, err := s.poRepo.GetItemsByPOID(existing.POID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PO items: %w", err)
	}

	poItemMap := make(map[uuid.UUID]*domain.PurchaseOrderItem)
	for i := range poItems {
		poItemMap[poItems[i].ID] = &poItems[i]
	}

	for _, itemReq := range req.Items {
		poItem, exists := poItemMap[itemReq.POItemID]
		if !exists {
			return nil, fmt.Errorf("PO item not found: %s", itemReq.POItemID)
		}

		totalReceived, err := s.lpbRepo.GetTotalReceivedByPOItemID(itemReq.POItemID)
		if err != nil {
			return nil, fmt.Errorf("failed to get total received: %w", err)
		}

		currentLPBItems, _ := s.lpbRepo.GetItemsByLPBID(id)
		for _, currentItem := range currentLPBItems {
			if currentItem.POItemID == itemReq.POItemID {
				totalReceived -= currentItem.QuantityReceived
			}
		}

		if totalReceived+itemReq.QuantityReceived > poItem.Quantity {
			return nil, fmt.Errorf("quantity received exceeds order for item '%s'", poItem.ItemName)
		}
	}

	// Include beacukai fields
	lpb := &domain.LPB{
		ID:            id,
		Notes:         req.Notes,
		InvoiceNumber: req.InvoiceNumber,
		InvoiceAmount: req.InvoiceAmount,
		BeacukaiDoc:   req.BeacukaiDoc,
		BeacukaiTgl:   req.BeacukaiTgl,
		BeacukaiNo:    req.BeacukaiNo,
		BeacukaiNoAju: req.BeacukaiNoAju,
	}

	err = s.lpbRepo.Update(lpb)
	if err != nil {
		return nil, fmt.Errorf("failed to update LPB: %w", err)
	}

	err = s.lpbRepo.DeleteItemsByLPBID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete old items: %w", err)
	}

	// Include beacukai per item
	for _, itemReq := range req.Items {
		poItem := poItemMap[itemReq.POItemID]

		item := &domain.LPBItem{
			LPBID:            id,
			POItemID:         itemReq.POItemID,
			ItemName:         poItem.ItemName,
			QuantityOrdered:  poItem.Quantity,
			QuantityReceived: itemReq.QuantityReceived,
			Unit:             poItem.Unit,
			Notes:            itemReq.Notes,
			BeacukaiDoc:      itemReq.BeacukaiDoc,
			BeacukaiTgl:      itemReq.BeacukaiTgl,
			BeacukaiNo:       itemReq.BeacukaiNo,
			BeacukaiNoAju:    itemReq.BeacukaiNoAju,
		}

		err = s.lpbRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create LPB item: %w", err)
		}
	}

	updatedLPB, err := s.GetLPBByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated LPB: %w", err)
	}

	return updatedLPB, nil
}

func (s *lpbService) DeleteLPB(id uuid.UUID, userID uuid.UUID) error {
	existing, err := s.lpbRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("LPB not found: %w", err)
	}

	if existing.Status != "draft" {
		return fmt.Errorf("cannot delete LPB with status: %s", existing.Status)
	}

	err = s.lpbRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete LPB: %w", err)
	}

	return nil
}

func (s *lpbService) CompleteLPB(id uuid.UUID, userID uuid.UUID, req *domain.CompleteLPBRequest) (*domain.LPB, error) {
	existing, err := s.lpbRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("LPB not found: %w", err)
	}

	if existing.Status != "draft" {
		return nil, fmt.Errorf("cannot complete LPB with status: %s", existing.Status)
	}

	if existing.InvoiceNumber == nil || *existing.InvoiceNumber == "" {
		return nil, fmt.Errorf("invoice number is required to complete LPB")
	}

	if existing.InvoiceAmount == nil || *existing.InvoiceAmount <= 0 {
		return nil, fmt.Errorf("invoice amount is required to complete LPB")
	}

	err = s.lpbRepo.UpdateStatus(id, "completed")
	if err != nil {
		return nil, fmt.Errorf("failed to complete LPB: %w", err)
	}

	//  Auto-propagate beacukai to inventory & asset
	go func() {
		err := s.inventoryService.CreateInventoryFromLPB(id)
		if err != nil {
			fmt.Printf("ERROR: Failed to create inventory from LPB %s: %v\n", id, err)
		}

		err = s.assetService.CreateAssetFromLPB(id)
		if err != nil {
			fmt.Printf("ERROR: Failed to create asset from LPB %s: %v\n", id, err)
		}
	}()

	poItems, err := s.poRepo.GetItemsByPOID(existing.POID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PO items: %w", err)
	}

	allReceived := true
	for _, poItem := range poItems {
		totalReceived, err := s.lpbRepo.GetTotalReceivedByPOItemID(poItem.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to check received quantity: %w", err)
		}

		if totalReceived < poItem.Quantity {
			allReceived = false
			break
		}
	}

	if allReceived {
		err = s.poRepo.UpdateStatus(existing.POID, "received", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to update PO status: %w", err)
		}

		totalItems := len(poItems)
		err = s.poRepo.UpdateShipmentStatus(existing.POID, "fully_shipped", totalItems)
		if err != nil {
			return nil, fmt.Errorf("failed to update shipment status: %w", err)
		}
	} else {
		partialCount := 0
		for _, poItem := range poItems {
			totalReceived, _ := s.lpbRepo.GetTotalReceivedByPOItemID(poItem.ID)
			if totalReceived > 0 {
				partialCount++
			}
		}

		err = s.poRepo.UpdateShipmentStatus(existing.POID, "partial_shipped", partialCount)
		if err != nil {
			return nil, fmt.Errorf("failed to update shipment status: %w", err)
		}
	}

	completedLPB, err := s.GetLPBByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get completed LPB: %w", err)
	}

	return completedLPB, nil
}

// Search LPB by Beacukai
func (s *lpbService) SearchLPBByBeacukai(beacukaiNo *string, beacukaiAju *string, fromDate *time.Time, toDate *time.Time) ([]domain.LPB, error) {
	lpbs, err := s.lpbRepo.SearchByBeacukai(beacukaiNo, beacukaiAju, fromDate, toDate)
	if err != nil {
		return nil, fmt.Errorf("failed to search LPBs by beacukai: %w", err)
	}

	// Populate items for each LPB
	for i := range lpbs {
		items, err := s.lpbRepo.GetItemsByLPBID(lpbs[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for LPB %s: %w", lpbs[i].LPBNumber, err)
		}
		lpbs[i].Items = items
	}

	return lpbs, nil
}
