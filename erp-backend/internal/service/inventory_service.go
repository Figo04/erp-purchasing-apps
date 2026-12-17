package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type inventoryService struct {
	inventoryRepo domain.InventoryRepository
	lpbRepo       domain.LPBRepository
	productRepo   domain.ProductRepository
	categoryRepo  domain.CategoryRepository
}

func NewInventoryService(
	inventoryRepo domain.InventoryRepository,
	lpbRepo domain.LPBRepository,
	productRepo domain.ProductRepository,
	categoryRepo domain.CategoryRepository,
) domain.InventoryService {
	return &inventoryService{
		inventoryRepo: inventoryRepo,
		lpbRepo:       lpbRepo,
		productRepo:   productRepo,
		categoryRepo:  categoryRepo,
	}
}

// =====================================================
// HELPER: Check if category is Material or Logistik
// =====================================================

func (s *inventoryService) isInventoryCategory(categoryCode string) bool {
	// Extract prefix (1, 2, 3 ,4)
	var prefix string
	if strings.Contains(categoryCode, ".") {
		prefix = strings.Split(categoryCode, ".")[0]
	} else {
		prefix = categoryCode
	}

	// Material (1.x) or Logistik (3.x, 4.x) -> Inventory
	// Asset (2.x) -> Asset table
	return prefix == "1" || prefix == "3" || prefix == "4"
}

// ============================================
// SERVICE METHODS
// ============================================

func (s *inventoryService) GetAllInventory(filter domain.InventoryFilter) ([]domain.Inventory, error) {
	inventories, err := s.inventoryRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory: %w", err)
	}
	return inventories, nil
}

func (s *inventoryService) GetInventoryByID(id uuid.UUID) (*domain.Inventory, error) {
	inventory, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("inventory not found: %w", err)
	}
	return inventory, nil
}

func (s *inventoryService) CreateInventory(req *domain.CreateInventoryRequest, createdBy uuid.UUID) (*domain.Inventory, error) {
	// Get product
	product, err := s.productRepo.GetByID(req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	// Get category
	category, err := s.categoryRepo.GetByID(product.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("category not found")
	}

	// Validate: must be Material or Logistik category
	if !s.isInventoryCategory(category.Code) {
		return nil, fmt.Errorf("product category '%s' should use Asset management, not Inventory", category.Name)
	}

	// Create inventory
	now := time.Now()
	inventory := &domain.Inventory{
		ProductID:    req.ProductID,
		ProductName:  product.Name,
		CategoryID:   product.CategoryID,
		LPBItemID:    nil,
		Quantity:     req.Quantity,
		Unit:         product.Unit,
		Location:     req.Location,
		Status:       "available",
		ReceivedDate: req.ReceivedDate,
		Notes:        req.Notes,
	}

	if inventory.ReceivedDate == nil {
		inventory.ReceivedDate = &now
	}

	err = s.inventoryRepo.Create(inventory)
	if err != nil {
		return nil, fmt.Errorf("failed to create inventory: %w", err)
	}

	// Create transaction record
	transaction := &domain.InventoryTransaction{
		InventoryID:     &inventory.ID,
		TransactionType: "in",
		Quantity:        req.Quantity,
		ToLocation:      req.Location,
		ReferenceType:   stringPtr("manual"),
		PerformedBy:     createdBy,
		Notes:           req.Notes,
	}

	err = s.inventoryRepo.CreateTransaction(transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Get created inventory
	createdInventory, err := s.inventoryRepo.GetByID(inventory.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created inventory: %w", err)
	}

	return createdInventory, nil
}

func (s *inventoryService) CreateInventoryFromLPB(lpbID uuid.UUID) error {
	// Get LPB
	lpb, err := s.lpbRepo.GetByID(lpbID)
	if err != nil {
		return fmt.Errorf("LPB not found: %w", err)
	}

	if lpb.Status != "completed" {
		return fmt.Errorf("LPB must be completed first")
	}

	// Get LPB items
	items, err := s.lpbRepo.GetItemsByLPBID(lpbID)
	if err != nil {
		return fmt.Errorf("failed to get LPB items: %w", err)
	}

	// Process each item
	for _, item := range items {
		// Get category
		category, err := s.categoryRepo.GetByID(item.CategoryID)
		if err != nil {
			continue // Skip if category not found
		}

		// Check if ProductID exists
		if item.ProductID == nil {
			continue
		}

		// Only process Material & Logistik (not Asset)
		if !s.isInventoryCategory(category.Code) {
			continue // Skip Asset items
		}

		// Priority: Item beacukai > LPB header beacukai
		beacukaiDoc := item.BeacukaiDoc
		beacukaiTgl := item.BeacukaiTgl
		beacukaiNo := item.BeacukaiNo
		beacukaiAju := item.BeacukaiNoAju

		// Fallback to LPB header if item doesn't have beacukai
		if beacukaiNo == nil || *beacukaiNo == "" {
			beacukaiDoc = lpb.BeacukaiDoc
			beacukaiTgl = lpb.BeacukaiTgl
			beacukaiNo = lpb.BeacukaiNo
			beacukaiAju = lpb.BeacukaiNoAju
		}

		// Check if inventory already exists for this product
		existing, err := s.inventoryRepo.GetByProductID(*item.ProductID)
		if err == nil && existing != nil {
			// Inventory exists, update quantity
			newQuantity := existing.Quantity + item.QuantityReceived
			err = s.inventoryRepo.UpdateQuantity(existing.ID, newQuantity)
			if err != nil {
				return fmt.Errorf("failed to update inventory quantity: %w", err)
			}

			// Create transaction
			transaction := &domain.InventoryTransaction{
				InventoryID:     &existing.ID,
				TransactionType: "in",
				Quantity:        item.QuantityReceived,
				ReferenceType:   stringPtr("lpb"),
				ReferenceID:     &lpbID,
				PerformedBy:     lpb.ReceivedBy,
				Notes:           item.Notes,
			}
			err = s.inventoryRepo.CreateTransaction(transaction)
			if err != nil {
				return fmt.Errorf("failed to create transaction: %w", err)
			}
		} else {
			// Create new inventory
			inventory := &domain.Inventory{
				ProductID:    *item.ProductID,
				ProductName:  item.ItemName,
				CategoryID:   item.CategoryID,
				POItemID:     &item.POItemID,
				LPBItemID:    &item.ID,
				Quantity:     item.QuantityReceived,
				Unit:         item.Unit,
				Status:       "available",
				ReceivedDate: &lpb.ReceiptDate,
				BeacukaiDoc:   beacukaiDoc,
				BeacukaiTgl:   beacukaiTgl,
				BeacukaiNo:    beacukaiNo,
				BeacukaiNoAju: beacukaiAju,
				LPBID:         &lpbID,
			}

			err = s.inventoryRepo.Create(inventory)
			if err != nil {
				return fmt.Errorf("failed to create inventory: %w", err)
			}

			// Create transaction
			transaction := &domain.InventoryTransaction{
				InventoryID:     &inventory.ID,
				TransactionType: "in",
				Quantity:        item.QuantityReceived,
				ReferenceType:   stringPtr("lpb"),
				ReferenceID:     &lpbID,
				PerformedBy:     lpb.ReceivedBy,
				Notes:           item.Notes,
			}
			err = s.inventoryRepo.CreateTransaction(transaction)
			if err != nil {
				return fmt.Errorf("failed to create transaction: %w", err)
			}
		}
	}

	return nil
}

func (s *inventoryService) UpdateInventory(id uuid.UUID, req *domain.UpdateInventoryRequest, userID uuid.UUID) (*domain.Inventory, error) {
	existing, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("inventory not found: %w", err)
	}

	// Update inventory
	inventory := &domain.Inventory{
		ID:       id,
		Quantity: req.Quantity,
		Location: req.Location,
		Status:   req.Status,
		Notes:    req.Notes,
	}

	err = s.inventoryRepo.Update(inventory)
	if err != nil {
		return nil, fmt.Errorf("failed to update inventory: %w", err)
	}

	// if quantity changed, create transaction
	if req.Quantity != existing.Quantity {
		diff := req.Quantity - existing.Quantity
		transactionType := "adjustment" //
		quantity := diff
		if diff < 0 {
			quantity = -diff // Make positive for record
		}

		notes := fmt.Sprintf("Manual adjustment: %d → %d", existing.Quantity, req.Quantity)
		if req.Notes != nil {
			notes += fmt.Sprintf(" | %s", *req.Notes)
		}

		transaction := &domain.InventoryTransaction{
			InventoryID:     &id,
			TransactionType: transactionType, //
			Quantity:        quantity,
			ReferenceType:   stringPtr("manual_update"),
			PerformedBy:     userID,
			Notes:           &notes,
		}
		err = s.inventoryRepo.CreateTransaction(transaction)
		if err != nil {
			return nil, fmt.Errorf("failed to create transaction: %w", err)
		}
	}

	updatedInventory, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated inventory: %w", err)
	}

	return updatedInventory, nil
}

func (s *inventoryService) AdjustInventory(id uuid.UUID, req *domain.AdjustInventoryRequest, userID uuid.UUID) (*domain.Inventory, error) {
	existing, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("inventory not found: %w", err)
	}

	newQuantity := existing.Quantity + req.Quantity
	if newQuantity < 0 {
		return nil, fmt.Errorf("resulting quantity cannot be negative")
	}

	err = s.inventoryRepo.UpdateQuantity(id, newQuantity)
	if err != nil {
		return nil, fmt.Errorf("failed to adjust inventory: %w", err)
	}

	// Create transaction
	transactionType := "adjustment"
	quantity := req.Quantity
	if quantity < 0 {
		quantity = -quantity
	}

	notes := fmt.Sprintf("Adjustment: %s", req.Reason)
	if req.Notes != nil {
		notes += fmt.Sprintf(" - %s", *req.Notes)
	}

	transaction := &domain.InventoryTransaction{
		InventoryID:     &id,
		TransactionType: transactionType,
		Quantity:        quantity,
		ReferenceType:   stringPtr("adjustment"),
		PerformedBy:     userID,
		Notes:           &notes,
	}
	err = s.inventoryRepo.CreateTransaction(transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	adjustedInventory, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get adjusted inventory: %w", err)
	}

	return adjustedInventory, nil
}

func (s *inventoryService) DeleteInventory(id uuid.UUID, userID uuid.UUID) error {
	_, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("inventory not found: %w", err)
	}

	err = s.inventoryRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory: %w", err)
	}

	return nil
}

func (s *inventoryService) GetTransactionHistory(inventoryID uuid.UUID) ([]domain.InventoryTransaction, error) {
	transactions, err := s.inventoryRepo.GetTransactionsByInventoryID(inventoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction history: %w", err)
	}
	return transactions, nil
}