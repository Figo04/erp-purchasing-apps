package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type shipmentService struct {
	shipmentRepo domain.ShipmentRepository
	poRepo       domain.PurchaseOrderRepository
}

func NewShipmentService(
	shipmentRepo domain.ShipmentRepository,
	poRepo domain.PurchaseOrderRepository,
) domain.ShipmentService {
	return &shipmentService{
		shipmentRepo: shipmentRepo,
		poRepo:       poRepo,
	}
}

// ============================================
// HELPER: Auto-Calculate Invoice Amount
// ============================================

func (s *shipmentService) calculateInvoiceAmount(poItemMap map[uuid.UUID]*domain.PurchaseOrderItem, items []domain.CreateShipmentItemRequest) float64 {
	var totalAmount float64

	for _, itemReq := range items {
		poItem, exists := poItemMap[itemReq.POItemID]
		if !exists {
			continue
		}
		itemTotal := float64(itemReq.QuantityShipped) * poItem.UnitPrice
		totalAmount += itemTotal
	}

	return totalAmount
}

// ============================================
// CREATE SHIPMENT - WITH AUTO INVOICE
// ============================================

func (s *shipmentService) CreateShipment(req *domain.CreateShipmentRequest, supplierID uuid.UUID) (*domain.Shipment, error) {
	// Validate PO exists and is approved
	po, err := s.poRepo.GetByID(req.POID)
	if err != nil {
		return nil, fmt.Errorf("purchase order not found")
	}

	if po.Status != "approved" {
		return nil, fmt.Errorf("can only create shipment for approved PO")
	}

	// Validate supplier matches PO
	if po.SupplierID != supplierID {
		return nil, fmt.Errorf("supplier does not match PO supplier")
	}

	// validate Invoice Number WAJIB
	if req.InvoiceNumber == "" {
		return nil, fmt.Errorf("invoice number is required")
	}

	// Get PO items
	poItems, err := s.poRepo.GetItemsByPOID(req.POID)
	if err != nil || len(poItems) == 0 {
		return nil, fmt.Errorf("PO has no items")
	}

	poItemMap := make(map[uuid.UUID]*domain.PurchaseOrderItem)
	for i := range poItems {
		poItemMap[poItems[i].ID] = &poItems[i]
	}

	// Validate items and check remaining quantity
	for _, itemReq := range req.Items {
		poItem, exists := poItemMap[itemReq.POItemID]
		if !exists {
			return nil, fmt.Errorf("PO item not found: %s", itemReq.POItemID)
		}

		// Check already shipped quantity
		shippedQty, err := s.shipmentRepo.GetShippedQuantityByPOItem(itemReq.POItemID)
		if err != nil {
			return nil, fmt.Errorf("failed to check shipped quantity: %w", err)
		}

		// Validate: total shipped <= ordered
		if shippedQty+itemReq.QuantityShipped > poItem.Quantity {
			return nil, fmt.Errorf("quantity shipped exceeds ordered for item %s (ordered: %d, already shipped: %d, trying to ship: %d)",
				poItem.ItemName, poItem.Quantity, shippedQty, itemReq.QuantityShipped)
		}
	}

	var invoiceAmount float64
	if req.InvoiceAmount != nil && *req.InvoiceAmount > 0 {
		// User provided manual amount (optional override)
		invoiceAmount = *req.InvoiceAmount
	} else {
		// Auto-calculate from PO items
		invoiceAmount = s.calculateInvoiceAmount(poItemMap, req.Items)
	}

	if invoiceAmount <= 0 {
		return nil, fmt.Errorf("calculated invoice amount is zero, please check PO items have valid prices")
	}

	// Generate Shipment Number
	currentYear := time.Now().Year()
	shipmentNumber, err := s.generateShipmentNumber(currentYear)
	if err != nil {
		return nil, fmt.Errorf("failed to generate shipment number: %w", err)
	}

	//  CREATE SHIPMENT WITH AUTO INVOICE
	shipment := &domain.Shipment{
		ShipmentNumber:     shipmentNumber,
		POID:               req.POID,
		SupplierID:         supplierID,
		DeliveryNoteNumber: req.DeliveryNoteNumber,
		ShipmentDate:       time.Now(),
		Status:             "pending",
		Notes:              req.Notes,
		InvoiceNumber:      &req.InvoiceNumber,
		InvoiceAmount:      &invoiceAmount,     
		BeacukaiDoc:        req.BeacukaiDoc,
		BeacukaiTgl:        req.BeacukaiTgl,
		BeacukaiNo:         req.BeacukaiNo,
		BeacukaiNoAju:      req.BeacukaiNoAju,
	}

	err = s.shipmentRepo.Create(shipment)
	if err != nil {
		return nil, fmt.Errorf("failed to create shipment: %w", err)
	}

	// Create Shipment Items (with price & subtotal)
	var items []domain.ShipmentItem
	for _, itemReq := range req.Items {
		poItem := poItemMap[itemReq.POItemID]

		subtotal := float64(itemReq.QuantityShipped) * poItem.UnitPrice

		item := &domain.ShipmentItem{
			ShipmentID:      shipment.ID,
			POItemID:        itemReq.POItemID,
			ItemName:        poItem.ItemName,
			QuantityShipped: itemReq.QuantityShipped,
			Unit:            poItem.Unit,
			UnitPrice:       poItem.UnitPrice, 
			Subtotal:        subtotal,         
			Notes:           itemReq.Notes,
		}

		err = s.shipmentRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create shipment item: %w", err)
		}

		items = append(items, *item)
	}

	// Generate QR Code
	qrCodeData, err := s.generateQRCodeData(shipment, items)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Update QR in database
	err = s.shipmentRepo.UpdateQRCode(shipment.ID, qrCodeData)
	if err != nil {
		return nil, fmt.Errorf("failed to update QR code: %w", err)
	}

	// Get created shipment with full data
	createdShipment, err := s.GetShipmentByID(shipment.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created shipment: %w", err)
	}

	fmt.Printf(" Shipment Created: %s, Invoice: %s, Amount: %.2f (auto-calculated)\n",
		createdShipment.ShipmentNumber, *createdShipment.InvoiceNumber, *createdShipment.InvoiceAmount)

	return createdShipment, nil
}

// ============================================
// UPDATE SHIPMENT - WITH AUTO INVOICE
// ============================================

func (s *shipmentService) UpdateShipment(id uuid.UUID, req *domain.UpdateShipmentRequest, supplierID uuid.UUID) (*domain.Shipment, error) {
	existing, err := s.shipmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("shipment not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot update shipment with status: %s", existing.Status)
	}

	if existing.SupplierID != supplierID {
		return nil, fmt.Errorf("only shipment creator can update")
	}

	// Get PO items
	poItems, err := s.poRepo.GetItemsByPOID(existing.POID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PO items: %w", err)
	}

	poItemMap := make(map[uuid.UUID]*domain.PurchaseOrderItem)
	for i := range poItems {
		poItemMap[poItems[i].ID] = &poItems[i]
	}

	// Validate items
	for _, itemReq := range req.Items {
		poItem := poItemMap[itemReq.POItemID]

		shippedQty, err := s.shipmentRepo.GetShippedQuantityByPOItem(itemReq.POItemID)
		if err != nil {
			return nil, fmt.Errorf("failed to check shipped quantity: %w", err)
		}

		// Subtract current shipment's quantity
		existingItems, _ := s.shipmentRepo.GetItemsByShipmentID(id)
		for _, existingItem := range existingItems {
			if existingItem.POItemID == itemReq.POItemID {
				shippedQty -= existingItem.QuantityShipped
				break
			}
		}

		if shippedQty+itemReq.QuantityShipped > poItem.Quantity {
			return nil, fmt.Errorf("quantity shipped exceeds ordered for item %s", poItem.ItemName)
		}
	}

	var invoiceAmount *float64
	if req.InvoiceAmount != nil && *req.InvoiceAmount > 0 {
		// User provided manual amount
		invoiceAmount = req.InvoiceAmount
	} else {
		// Auto-calculate from new items
		calculated := s.calculateInvoiceAmount(poItemMap, req.Items)
		invoiceAmount = &calculated
	}

	shipment := &domain.Shipment{
		ID:                 id,
		DeliveryNoteNumber: req.DeliveryNoteNumber,
		ShipmentDate:       existing.ShipmentDate, 
		Notes:              req.Notes,
		InvoiceNumber:      req.InvoiceNumber, 
		InvoiceAmount:      invoiceAmount,     
		BeacukaiDoc:        req.BeacukaiDoc,
		BeacukaiTgl:        req.BeacukaiTgl,
		BeacukaiNo:         req.BeacukaiNo,
		BeacukaiNoAju:      req.BeacukaiNoAju,
	}

	err = s.shipmentRepo.Update(shipment)
	if err != nil {
		return nil, fmt.Errorf("failed to update shipment: %w", err)
	}

	// Delete old items
	err = s.shipmentRepo.DeleteItemsByShipmentID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete old items: %w", err)
	}

	// Create new items
	var items []domain.ShipmentItem
	for _, itemReq := range req.Items {
		poItem := poItemMap[itemReq.POItemID]

		subtotal := float64(itemReq.QuantityShipped) * poItem.UnitPrice

		item := &domain.ShipmentItem{
			ShipmentID:      id,
			POItemID:        itemReq.POItemID,
			ItemName:        poItem.ItemName,
			QuantityShipped: itemReq.QuantityShipped,
			Unit:            poItem.Unit,
			UnitPrice:       poItem.UnitPrice,
			Subtotal:        subtotal,        
			Notes:           itemReq.Notes,
		}

		err = s.shipmentRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create shipment item: %w", err)
		}

		items = append(items, *item)
	}

	// Regenerate QR Code
	updatedShipment, err := s.GetShipmentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated shipment: %w", err)
	}

	qrCodeData, err := s.generateQRCodeData(updatedShipment, items)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	err = s.shipmentRepo.UpdateQRCode(id, qrCodeData)
	if err != nil {
		return nil, fmt.Errorf("failed to update QR code: %w", err)
	}

	return s.GetShipmentByID(id)
}

// ============================================
// HELPER METHODS 
// ============================================

func (s *shipmentService) generateShipmentNumber(year int) (string, error) {
	lastShipmentNumber, err := s.shipmentRepo.GetLastShipmentNumber(year)

	var sequence int
	if err != nil || lastShipmentNumber == "" {
		sequence = 1
	} else {
		parts := strings.Split(lastShipmentNumber, "-")
		if len(parts) != 3 {
			return "", fmt.Errorf("invalid shipment number format: %s", lastShipmentNumber)
		}

		lastSeq, err := strconv.Atoi(parts[2])
		if err != nil {
			return "", fmt.Errorf("failed to parse sequence number: %w", err)
		}
		sequence = lastSeq + 1
	}

	shipmentNumber := fmt.Sprintf("SHP-%d-%03d", year, sequence)
	return shipmentNumber, nil
}

func (s *shipmentService) generateQRCodeData(shipment *domain.Shipment, items []domain.ShipmentItem) (string, error) {
	qrData := map[string]interface{}{
		"shipment_id":          shipment.ID.String(),
		"shipment_number":      shipment.ShipmentNumber,
		"po_id":                shipment.POID.String(),
		"supplier_id":          shipment.SupplierID.String(),
		"delivery_note_number": shipment.DeliveryNoteNumber,
		"shipment_date":        shipment.ShipmentDate.Format(time.RFC3339),
		"invoice_number":       shipment.InvoiceNumber,
		"invoice_amount":       shipment.InvoiceAmount,
		"items":                []map[string]interface{}{},
	}

	for _, item := range items {
		qrData["items"] = append(qrData["items"].([]map[string]interface{}), map[string]interface{}{
			"po_item_id":       item.POItemID.String(),
			"item_name":        item.ItemName,
			"quantity_shipped": item.QuantityShipped,
			"unit":             item.Unit,
			"unit_price":       item.UnitPrice,
			"subtotal":         item.Subtotal,
		})
	}

	jsonData, err := json.Marshal(qrData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal QR data: %w", err)
	}

	hash := sha256.Sum256(jsonData)
	hashString := hex.EncodeToString(hash[:])

	qrCodeData := fmt.Sprintf("%s|%s", string(jsonData), hashString)
	return qrCodeData, nil
}

func (s *shipmentService) GetAllShipments(filter domain.ShipmentFilter) ([]domain.Shipment, error) {
	shipments, err := s.shipmentRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipments: %w", err)
	}

	for i := range shipments {
		items, err := s.shipmentRepo.GetItemsByShipmentID(shipments[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for shipment %s: %w", shipments[i].ShipmentNumber, err)
		}
		shipments[i].Items = items
	}

	return shipments, nil
}

func (s *shipmentService) GetShipmentByID(id uuid.UUID) (*domain.Shipment, error) {
	shipment, err := s.shipmentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("shipment not found: %w", err)
	}

	items, err := s.shipmentRepo.GetItemsByShipmentID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment items: %w", err)
	}
	shipment.Items = items

	return shipment, nil
}

func (s *shipmentService) GetShipmentsByPOID(poID uuid.UUID) ([]domain.Shipment, error) {
	shipments, err := s.shipmentRepo.GetByPOID(poID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipments by PO ID: %w", err)
	}

	for i := range shipments {
		items, err := s.shipmentRepo.GetItemsByShipmentID(shipments[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for shipment %s: %w", shipments[i].ShipmentNumber, err)
		}
		shipments[i].Items = items
	}

	return shipments, nil
}

func (s *shipmentService) DeleteShipment(id uuid.UUID, supplierID uuid.UUID) error {
	existing, err := s.shipmentRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("shipment not found: %w", err)
	}

	if existing.Status != "pending" {
		return fmt.Errorf("cannot delete shipment with status: %s", existing.Status)
	}

	if existing.SupplierID != supplierID {
		return fmt.Errorf("only shipment creator can delete")
	}

	err = s.shipmentRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete shipment: %w", err)
	}

	return nil
}

func (s *shipmentService) ScanQRCode(qrCodeData string) (*domain.ScanQRResponse, error) {
	parts := strings.Split(qrCodeData, "|")
	if len(parts) != 2 {
		return &domain.ScanQRResponse{
			Valid:   false,
			Message: "Invalid QR code format",
		}, nil
	}

	jsonData := parts[0]
	providedHash := parts[1]

	hash := sha256.Sum256([]byte(jsonData))
	computedHash := hex.EncodeToString(hash[:])

	if computedHash != providedHash {
		return &domain.ScanQRResponse{
			Valid:   false,
			Message: "QR code has been tampered",
		}, nil
	}

	shipment, err := s.shipmentRepo.GetByQRCode(qrCodeData)
	if err != nil {
		return &domain.ScanQRResponse{
			Valid:   false,
			Message: "Shipment not found",
		}, nil
	}

	items, err := s.shipmentRepo.GetItemsByShipmentID(shipment.ID)
	if err != nil {
		return &domain.ScanQRResponse{
			Valid:   false,
			Message: "Failed to get shipment items",
		}, nil
	}
	shipment.Items = items

	return &domain.ScanQRResponse{
		Shipment: shipment,
		Valid:    true,
		Message:  "QR code is valid",
	}, nil
}

func (s *shipmentService) RegenerateQRCode(id uuid.UUID) (*domain.Shipment, error) {
	shipment, err := s.GetShipmentByID(id)
	if err != nil {
		return nil, fmt.Errorf("shipment not found: %w", err)
	}

	qrCodeData, err := s.generateQRCodeData(shipment, shipment.Items)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	err = s.shipmentRepo.UpdateQRCode(id, qrCodeData)
	if err != nil {
		return nil, fmt.Errorf("failed to update QR code: %w", err)
	}

	return s.GetShipmentByID(id)
}