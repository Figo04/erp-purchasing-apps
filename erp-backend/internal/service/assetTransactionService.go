package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type assetTransactionService struct {
	assetRepo       domain.AssetRepository
	transactionRepo domain.AssetTransactionRepository
}

func NewAssetTransactionService(
	assetRepo domain.AssetRepository,
	transactionRepo domain.AssetTransactionRepository,
) domain.AssetTransactionService {
	return &assetTransactionService{
		assetRepo:       assetRepo,
		transactionRepo: transactionRepo,
	}
}

// ============================================
// TRANSACTION IN (Purchase / Loan In)
// ============================================

func (s *assetTransactionService) CreateTransactionIn(req *domain.CreateAssetTransactionInRequest, userID uuid.UUID) ([]*domain.Asset, error) {
	var createdAssets []*domain.Asset

	for i := 0; i < req.Quantity; i++ {
		assetCode := fmt.Sprintf("ASSET-%s-%d-%d",
			req.CategoryID.String()[:8],
			time.Now().Unix(),
			i+1)


		ownership := "milik_customer"
		sourceType := "manual"

		asset := &domain.Asset{
			AssetCode:       assetCode,
			Name:            req.ItemName,
			CategoryID:      req.CategoryID,
			Ownership:       ownership, // milik_customer
			Status:          "available",
			AssetType:       req.AssetType,
			SourceType:      sourceType, //manual
			Quantity:        1,
			DivisionID:      req.DivisionID,
			PurchasePrice:   req.UnitPrice,
			Notes:           req.Notes,
			BeacukaiDocIn:   req.BeacukaiDoc,
			BeacukaiTglIn:   req.BeacukaiTgl,
			BeacukaiNoIn:    req.BeacukaiNo,
			BeacukaiNoAjuIn: req.BeacukaiNoAju,
		}

		err := s.assetRepo.Create(asset)
		if err != nil {
			return nil, fmt.Errorf("failed to create asset %d: %w", i+1, err)
		}

		createdAsset, err := s.assetRepo.GetByID(asset.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get created asset: %w", err)
		}

		createdAssets = append(createdAssets, createdAsset)

		// Create transaction record
		var totalAmount *float64
		if req.UnitPrice != nil {
			total := *req.UnitPrice
			totalAmount = &total
		}

		transaction := &domain.AssetTransaction{
			AssetID:            &asset.ID,
			TransactionType:    "in",
			TransactionSubtype: req.TransactionSubtype,
			CompanyName:        &req.CompanyName,
			CompanyAddress:     req.CompanyAddress,
			ReceiptNumber:      req.ReceiptNumber,
			Quantity:           1,
			UnitPrice:          req.UnitPrice,
			TotalAmount:        totalAmount,
			BeacukaiDoc:        req.BeacukaiDoc,
			BeacukaiTgl:        req.BeacukaiTgl,
			BeacukaiNo:         req.BeacukaiNo,
			BeacukaiNoAju:      req.BeacukaiNoAju,
			Status:             "completed",
			Notes:              req.Notes,
			PerformedBy:        userID,
			TransactionDate:    time.Now(),
		}

		err = s.transactionRepo.CreateTransaction(transaction)
		if err != nil {
			return nil, fmt.Errorf("failed to create transaction record: %w", err)
		}
	}

	return createdAssets, nil
}

// ============================================
// TRANSACTION OUT (Sale / Loan Out / Return)
// ============================================

func (s *assetTransactionService) CreateTransactionOut(req *domain.CreateAssetTransactionOutRequest, userID uuid.UUID) (*domain.Asset, error) {
	// 1. Get existing asset
	asset, err := s.assetRepo.GetByID(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	// 2. Validate quantity
	if req.Quantity > asset.Quantity {
		return nil, fmt.Errorf("requested quantity (%d) exceeds available quantity (%d)", req.Quantity, asset.Quantity)
	}

	// 3. Validate status (except for return)
	if asset.Status != "available" && req.TransactionSubtype != "return" {
		return nil, fmt.Errorf("asset is not available (current status: %s)", asset.Status)
	}

	// 4. Calculate total amount
	var totalAmount *float64
	if req.UnitPrice != nil {
		total := float64(req.Quantity) * (*req.UnitPrice)
		totalAmount = &total
	}

	newQuantity := asset.Quantity - req.Quantity

	// 5. Determine new status based on transaction subtype
	var newStatus string
	switch req.TransactionSubtype {
	case "sale":
		if newQuantity > 0 {
			newStatus = "available"
		} else {
			newStatus = "sold"
		}
	case "loan_out":
		newStatus = "loanable"
	case "return":
		newStatus = "available"
	default:
		return nil, fmt.Errorf("invalid transaction subtype: %s", req.TransactionSubtype)
	}

	// 6. Update Asset
	asset.Quantity = newQuantity
	asset.Status = newStatus
	asset.BeacukaiDocOut = req.BeacukaiDoc
	asset.BeacukaiTglOut = req.BeacukaiTgl
	asset.BeacukaiNoOut = req.BeacukaiNo
	asset.BeacukaiNoAjuOut = req.BeacukaiNoAju

	// Update notes with transaction info
	txNote := fmt.Sprintf("[%s] %s: Qty %d (Remaining: %d)",
		req.TransactionSubtype,
		time.Now().Format("2006-01-02"),
		req.Quantity,
		newQuantity)

	if req.Notes != nil {
		txNote += " - " + *req.Notes
	}

	if asset.Notes != nil {
		combined := *asset.Notes + "\n" + txNote
		asset.Notes = &combined
	} else {
		asset.Notes = &txNote
	}

	err = s.assetRepo.Update(asset)
	if err != nil {
		return nil, fmt.Errorf("failed to update asset: %w", err)
	}

	// 7. Create Transaction Record
	transaction := &domain.AssetTransaction{
		AssetID:            &asset.ID,
		TransactionType:    "out",
		TransactionSubtype: req.TransactionSubtype,
		CompanyName:        req.CompanyName,
		CompanyAddress:     req.CompanyAddress,
		ReceiptNumber:      req.ReceiptNumber,
		ReceiptFileURL:     req.ReceiptFileURL,
		Quantity:           req.Quantity,
		UnitPrice:          req.UnitPrice,
		TotalAmount:        totalAmount,
		BeacukaiDoc:        req.BeacukaiDoc,
		BeacukaiTgl:        req.BeacukaiTgl,
		BeacukaiNo:         req.BeacukaiNo,
		BeacukaiNoAju:      req.BeacukaiNoAju,
		Status:             "completed",
		Notes:              req.Notes,
		PerformedBy:        userID,
		TransactionDate:    time.Now(),
	}

	err = s.transactionRepo.CreateTransaction(transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// 8. Get updated asset
	updatedAsset, err := s.assetRepo.GetByID(asset.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated asset: %w", err)
	}

	return updatedAsset, nil
}

// ============================================
// TRANSACTION DISPOSED
// ============================================

func (s *assetTransactionService) CreateTransactionDisposed(req *domain.CreateAssetTransactionDisposedRequest, userID uuid.UUID) (*domain.Asset, error) {
	// 1. Get existing asset
	asset, err := s.assetRepo.GetByID(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	// 2. Validate quantity
	if req.Quantity > asset.Quantity {
		return nil, fmt.Errorf("requested quantity (%d) exceeds available quantity (%d)", req.Quantity, asset.Quantity)
	}

	// 3. Cannot dispose assigned asset
	if asset.AssignedTo != nil {
		return nil, fmt.Errorf("cannot dispose asset that is currently assigned")
	}

	newQuantity := asset.Quantity - req.Quantity

	// 4. Update Asset
	if newQuantity == 0 {
		// All disposed
		asset.Status = "disposed"
	}

	asset.Quantity = newQuantity
	asset.BeacukaiDocOut = req.BeacukaiDoc
	asset.BeacukaiTglOut = req.BeacukaiTgl
	asset.BeacukaiNoOut = req.BeacukaiNo
	asset.BeacukaiNoAjuOut = req.BeacukaiNoAju

	// Update notes with disposal info
	disposalNote := fmt.Sprintf("[DISPOSED] %s: Qty %d (Remaining: %d) - Reason: %s",
		time.Now().Format("2006-01-02"),
		req.Quantity,
		newQuantity,
		req.Reason)

	if req.Notes != nil {
		disposalNote += " - " + *req.Notes
	}

	if asset.Notes != nil {
		combined := *asset.Notes + "\n" + disposalNote
		asset.Notes = &combined
	} else {
		asset.Notes = &disposalNote
	}

	err = s.assetRepo.Update(asset)
	if err != nil {
		return nil, fmt.Errorf("failed to update asset: %w", err)
	}

	// 5. Create Transaction Record
	transaction := &domain.AssetTransaction{
		AssetID:            &asset.ID,
		TransactionType:    "disposed",
		TransactionSubtype: "disposed",
		ReceiptNumber:      req.ReceiptNumber,
		ReceiptFileURL:     req.ReceiptFileURL,
		Quantity:           req.Quantity,
		BeacukaiDoc:        req.BeacukaiDoc,
		BeacukaiTgl:        req.BeacukaiTgl,
		BeacukaiNo:         req.BeacukaiNo,
		BeacukaiNoAju:      req.BeacukaiNoAju,
		Status:             "completed",
		Notes:              &req.Reason,
		PerformedBy:        userID,
		TransactionDate:    time.Now(),
	}

	err = s.transactionRepo.CreateTransaction(transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// 6. Get updated asset
	disposedAsset, err := s.assetRepo.GetByID(asset.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get disposed asset: %w", err)
	}

	return disposedAsset, nil
}

// ============================================
// QUERY METHODS
// ============================================

func (s *assetTransactionService) GetTransactionHistory(assetID uuid.UUID) ([]domain.AssetTransaction, error) {
	transactions, err := s.transactionRepo.GetTransactionsByAssetID(assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction history: %w", err)
	}
	return transactions, nil
}

func (s *assetTransactionService) GetAllTransactions(filter domain.AssetTransactionFilter) ([]domain.AssetTransaction, error) {
	transactions, err := s.transactionRepo.GetAllTransactions(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	return transactions, nil
}
