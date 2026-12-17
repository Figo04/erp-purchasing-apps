package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type assetService struct {
	assetRepo    domain.AssetRepository
	lpbRepo      domain.LPBRepository
	productRepo  domain.ProductRepository
	categoryRepo domain.CategoryRepository
	divisionRepo domain.DivisionRepository
}

func NewAssetService(
	assetRepo domain.AssetRepository,
	lpbRepo domain.LPBRepository,
	productRepo domain.ProductRepository,
	categoryRepo domain.CategoryRepository,
	divisionRepo domain.DivisionRepository,
) domain.AssetService {
	return &assetService{
		assetRepo:    assetRepo,
		lpbRepo:      lpbRepo,
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		divisionRepo: divisionRepo,
	}
}

// ============================================
// HELPER FUNCTIONS
// ============================================

func stringPtr(s string) *string {
	return &s
}

func (s *assetService) isAssetCategory(categoryCode string) bool {
	var prefix string
	if strings.Contains(categoryCode, ".") {
		prefix = strings.Split(categoryCode, ".")[0]
	} else {
		prefix = categoryCode
	}
	return prefix == "2"
}

func (s *assetService) generateAssetCode(categoryCode string, sequence int) string {
	return fmt.Sprintf("ASSET-%s-%04d", categoryCode, sequence)
}

// ============================================
// GET METHODS
// ============================================

func (s *assetService) GetAllAssets(filter domain.AssetFilter) ([]domain.Asset, error) {
	assets, err := s.assetRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get assets: %w", err)
	}
	return assets, nil
}

func (s *assetService) GetAssetByID(id uuid.UUID) (*domain.Asset, error) {
	asset, err := s.assetRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}
	return asset, nil
}

// ============================================
// CREATE ASSET MANUAL (Milik Customer)
// ============================================

func (s *assetService) CreateAssetManual(req *domain.CreateAssetManualRequest, createdBy uuid.UUID) (*domain.Asset, error) {
	// 1. Validate category (must be 2.x)
	category, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("category not found")
	}

	if !s.isAssetCategory(category.Code) {
		return nil, fmt.Errorf("category '%s' is not an Asset category (must be 2.x)", category.Name)
	}

	// 2. Validate division if provided
	if req.DivisionID != nil {
		_, err := s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// 3. Validate product if provided
	if req.ProductID != nil {
		_, err := s.productRepo.GetByID(*req.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found")
		}
	}

	// 4. Generate asset code
	filter := domain.AssetFilter{
		CategoryID: &req.CategoryID,
	}
	existingAssets, _ := s.assetRepo.GetAll(filter)
	sequence := len(existingAssets) + 1
	assetCode := s.generateAssetCode(category.Code, sequence)

	// 5. Determine purchase price
	var purchasePrice *float64
	if req.PurchasePrice != nil {
		purchasePrice = req.PurchasePrice
	} else if req.UnitPrice != nil {
		purchasePrice = req.UnitPrice
	}

	// 6. Create asset with ownership = milik_customer
	asset := &domain.Asset{
		AssetCode:       assetCode,
		ProductID:       req.ProductID,
		Name:            req.ItemName,
		CategoryID:      req.CategoryID,
		Ownership:       "milik_customer",
		Status:          "available",
		AssetType:       req.AssetType,
		SourceType:      "manual",
		Quantity:        req.Quantity,
		DivisionID:      req.DivisionID,
		PurchasePrice:   purchasePrice,
		Notes:           req.Notes,
		BeacukaiDocIn:   req.BeacukaiDoc,
		BeacukaiTglIn:   req.BeacukaiTgl,
		BeacukaiNoIn:    req.BeacukaiNo,
		BeacukaiNoAjuIn: req.BeacukaiNoAju,
	}

	err = s.assetRepo.Create(asset)
	if err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	// 7. Create transaction record
	transaction := &domain.InventoryTransaction{
		AssetID:         &asset.ID,
		TransactionType: "in",
		Quantity:        asset.Quantity,
		ReferenceType:   stringPtr("manual"),
		PerformedBy:     createdBy,
		Notes:           req.Notes,
	}
	_ = s.assetRepo.CreateTransaction(transaction)

	// 8. Get created asset with full details
	createdAsset, err := s.assetRepo.GetByID(asset.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created asset: %w", err)
	}

	return createdAsset, nil
}

// ============================================
// CREATE ASSET FROM LPB (Milik Sendiri - AUTO)
// ============================================

func (s *assetService) CreateAssetFromLPB(lpbID uuid.UUID) error {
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
		return fmt.Errorf("failed to get lpb items: %w", err)
	}

	if len(items) == 0 {
		return fmt.Errorf("LPB has no items to process")
	}

	// Process each item
	for _, item := range items {
		// Get category
		category, err := s.categoryRepo.GetByID(item.CategoryID)
		if err != nil {
			continue
		}

		// Only process Asset (2.x)
		if !s.isAssetCategory(category.Code) {
			continue
		}

		// Determine beacukai source: Item-level OR Header-level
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

		// Get next sequence number
		filter := domain.AssetFilter{
			CategoryID: &item.CategoryID,
		}
		existingAssets, _ := s.assetRepo.GetAll(filter)
		sequence := len(existingAssets) + 1

		// Generate asset code
		assetCode := s.generateAssetCode(category.Code, sequence)

		// Default asset type based on category
		assetType := "mesin"
		if strings.Contains(strings.ToLower(category.Name), "peralatan") {
			assetType = "sparepart"
		}

		// Create asset with ownership = milik_sendiri
		asset := &domain.Asset{
			AssetCode:       assetCode,
			ProductID:       item.ProductID,
			Name:            item.ItemName,
			CategoryID:      item.CategoryID,
			Ownership:       "milik_sendiri",
			Status:          "available",
			AssetType:       assetType,
			SourceType:      "supplier",
			Quantity:        item.QuantityReceived,
			Notes:           item.Notes,
			BeacukaiDocIn:   beacukaiDoc,
			BeacukaiTglIn:   beacukaiTgl,
			BeacukaiNoIn:    beacukaiNo,
			BeacukaiNoAjuIn: beacukaiAju,
			LPBID:           &lpbID,
		}

		err = s.assetRepo.Create(asset)
		if err != nil {
			return fmt.Errorf("failed to create asset: %w", err)
		}

		// Create transaction
		transaction := &domain.InventoryTransaction{
			AssetID:         &asset.ID,
			TransactionType: "in",
			Quantity:        item.QuantityReceived,
			ReferenceType:   stringPtr("lpb"),
			ReferenceID:     &lpbID,
			PerformedBy:     lpb.ReceivedBy,
			Notes:           item.Notes,
		}
		_ = s.assetRepo.CreateTransaction(transaction)
	}

	return nil
}

// ============================================
// UPDATE ASSET
// ============================================

func (s *assetService) UpdateAsset(id uuid.UUID, req *domain.UpdateAssetRequest, userID uuid.UUID) (*domain.Asset, error) {
	existing, err := s.assetRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	// Validate division if changed
	if req.DivisionID != nil && existing.DivisionID != req.DivisionID {
		_, err := s.divisionRepo.GetByID(*req.DivisionID)
		if err != nil {
			return nil, fmt.Errorf("division not found")
		}
	}

	// Update asset
	asset := &domain.Asset{
		ID:            id,
		AssetCode:     existing.AssetCode,
		ProductID:     existing.ProductID,
		Name:          req.Name,
		CategoryID:    existing.CategoryID,
		Ownership:     existing.Ownership,
		Status:        req.Status,
		AssetType:     req.AssetType,
		SourceType:    existing.SourceType,
		Quantity:      req.Quantity,
		DivisionID:    req.DivisionID,
		PurchasePrice: req.PurchasePrice,
		AssignedTo:    existing.AssignedTo,
		AssignedDate:  existing.AssignedDate,
		Notes:         req.Notes,
	}

	err = s.assetRepo.Update(asset)
	if err != nil {
		return nil, fmt.Errorf("failed to update asset: %w", err)
	}

	// If quantity changed, create transaction
	if req.Quantity != existing.Quantity {
		diff := req.Quantity - existing.Quantity
		transactionType := "adjustment"
		quantity := diff
		if diff < 0 {
			quantity = -diff
		}

		transaction := &domain.InventoryTransaction{
			AssetID:         &id,
			TransactionType: transactionType,
			Quantity:        quantity,
			ReferenceType:   stringPtr("adjustment"),
			PerformedBy:     userID,
			Notes:           req.Notes,
		}
		_ = s.assetRepo.CreateTransaction(transaction)
	}

	updatedAsset, err := s.assetRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated asset: %w", err)
	}

	return updatedAsset, nil
}

// ============================================
// ASSIGN ASSET
// ============================================

func (s *assetService) AssignAsset(id uuid.UUID, req *domain.AssignAssetRequest, userID uuid.UUID) (*domain.Asset, error) {
	existing, err := s.assetRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	if existing.Status != "available" {
		return nil, fmt.Errorf("asset is not available (current status: %s)", existing.Status)
	}

	if existing.Quantity <= 0 {
		return nil, fmt.Errorf("asset has no available quantity")
	}

	now := time.Now()
	asset := &domain.Asset{
		ID:            id,
		AssetCode:     existing.AssetCode,
		ProductID:     existing.ProductID,
		Name:          existing.Name,
		CategoryID:    existing.CategoryID,
		Ownership:     existing.Ownership,
		Status:        existing.Status,
		AssetType:     existing.AssetType,
		SourceType:    existing.SourceType,
		Quantity:      existing.Quantity,
		DivisionID:    existing.DivisionID,
		PurchasePrice: existing.PurchasePrice,
		AssignedTo:    &req.AssignedTo,
		AssignedDate:  &now,
		Notes:         req.Notes,
	}

	err = s.assetRepo.Update(asset)
	if err != nil {
		return nil, fmt.Errorf("failed to assign asset: %w", err)
	}

	assignedAsset, err := s.assetRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get assigned asset: %w", err)
	}

	return assignedAsset, nil
}

// ============================================
// DELETE ASSET
// ============================================

func (s *assetService) DeleteAsset(id uuid.UUID, userID uuid.UUID) error {
	asset, err := s.assetRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	// Check if asset is assigned
	if asset.AssignedTo != nil {
		return fmt.Errorf("cannot delete asset that is currently assigned")
	}

	// Check if asset is in use
	if asset.Status == "loanable" || asset.Status == "saleable" {
		return fmt.Errorf("cannot delete asset with status '%s'", asset.Status)
	}

	err = s.assetRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete asset: %w", err)
	}

	return nil
}

// ============================================
// GET TRANSACTION HISTORY
// ============================================

func (s *assetService) GetTransactionHistory(assetID uuid.UUID) ([]domain.InventoryTransaction, error) {
	transactions, err := s.assetRepo.GetTransactionsByAssetID(assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction history: %w", err)
	}
	return transactions, nil
}
