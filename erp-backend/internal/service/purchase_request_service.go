package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type purchaseRequisitionService struct {
	prRepo       domain.PurchaseRequisitionRepository
	productRepo  domain.ProductRepository
	categoryRepo domain.CategoryRepository
	divisionRepo domain.DivisionRepository
}

func NewPurchaseRequisitionService(
	prRepo domain.PurchaseRequisitionRepository,
	productRepo domain.ProductRepository,
	categoryRepo domain.CategoryRepository,
	divisionRepo domain.DivisionRepository,
) domain.PurchaseRequisitionService {
	return &purchaseRequisitionService{
		prRepo:       prRepo,
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		divisionRepo: divisionRepo,
	}
}

// ============================================
// HELPER: Generate PR Number
// ============================================

func (s *purchaseRequisitionService) generatePRNumber(divisionCode string, year int) (string, error) {
	lastPRNumber, err := s.prRepo.GetLastPRNumber(divisionCode, year)

	var sequence int
	if err != nil || lastPRNumber == "" {
		sequence = 1
	} else {
		parts := strings.Split(lastPRNumber, "-")
		if len(parts) != 3 {
			return "", fmt.Errorf("invalid PR number format: %s", lastPRNumber)
		}

		lastSeq, err := strconv.Atoi(parts[2])
		if err != nil {
			return "", fmt.Errorf("failed to parse sequence number: %w", err)
		}
		sequence = lastSeq + 1
	}

	prNumber := fmt.Sprintf("%s-%d-%03d", divisionCode, year, sequence)
	return prNumber, nil
}

// ============================================
// HELPER: Get processing type from category
// ============================================

func (s *purchaseRequisitionService) getProcessingTypeFromCategory(categoryCode string) (string, error) {
	var prefix string
	if strings.Contains(categoryCode, ".") {
		prefix = strings.Split(categoryCode, ".")[0]
	} else {
		prefix = categoryCode
	}

	switch prefix {
	case "1":
		return "material", nil
	case "2":
		return "aset", nil
	case "3", "4":
		return "logistik", nil
	default:
		return "", fmt.Errorf("unknown category prefix: %s", prefix)
	}
}

// ============================================
//  Validate Items Same SUPPLIER (not category)
// ============================================

func (s *purchaseRequisitionService) validateItemsSameSupplier(items []domain.CreatePRItemRequest) (uuid.UUID, uuid.UUID, string, error) {
	if len(items) == 0 {
		return uuid.Nil, uuid.Nil, "", fmt.Errorf("items cannot be empty")
	}

	var supplierID uuid.UUID
	var categoryID uuid.UUID
	var processingType string

	for i, item := range items {
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil {
			return uuid.Nil, uuid.Nil, "", fmt.Errorf("product not found for item %d", i+1)
		}

		currentSupplierID := product.SupplierID
		currentCategoryID := product.CategoryID

		if i == 0 {
			supplierID = currentSupplierID
			categoryID = currentCategoryID

			category, err := s.categoryRepo.GetByID(categoryID)
			if err != nil {
				return uuid.Nil, uuid.Nil, "", fmt.Errorf("category not found")
			}

			processingType, err = s.getProcessingTypeFromCategory(category.Code)
			if err != nil {
				return uuid.Nil, uuid.Nil, "", err
			}
		} else {
			if currentSupplierID != supplierID {
				return uuid.Nil, uuid.Nil, "", fmt.Errorf("all items must be from the same supplier (item %d has different supplier)", i+1)
			}

			currentCategory, _ := s.categoryRepo.GetByID(currentCategoryID)
			currentProcessingType, _ := s.getProcessingTypeFromCategory(currentCategory.Code)
			if currentProcessingType != processingType {
				return uuid.Nil, uuid.Nil, "", fmt.Errorf("all items must have the same processing type (item %d has different type)", i+1)
			}
		}
	}

	return supplierID, categoryID, processingType, nil
}

func (s *purchaseRequisitionService) validateItemsSameSupplierForUpdate(items []domain.UpdatePRItemRequest) (uuid.UUID, uuid.UUID, string, error) {
	if len(items) == 0 {
		return uuid.Nil, uuid.Nil, "", fmt.Errorf("items cannot be empty")
	}

	var supplierID uuid.UUID
	var categoryID uuid.UUID
	var processingType string

	for i, item := range items {
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil {
			return uuid.Nil, uuid.Nil, "", fmt.Errorf("product not found for item %d", i+1)
		}

		currentSupplierID := product.SupplierID
		currentCategoryID := product.CategoryID

		if i == 0 {
			supplierID = currentSupplierID
			categoryID = currentCategoryID

			category, err := s.categoryRepo.GetByID(categoryID)
			if err != nil {
				return uuid.Nil, uuid.Nil, "", fmt.Errorf("category not found")
			}

			processingType, err = s.getProcessingTypeFromCategory(category.Code)
			if err != nil {
				return uuid.Nil, uuid.Nil, "", err
			}
		} else {
			if currentSupplierID != supplierID {
				return uuid.Nil, uuid.Nil, "", fmt.Errorf("all items must be from the same supplier (item %d has different supplier)", i+1)
			}

			currentCategory, _ := s.categoryRepo.GetByID(currentCategoryID)
			currentProcessingType, _ := s.getProcessingTypeFromCategory(currentCategory.Code)
			if currentProcessingType != processingType {
				return uuid.Nil, uuid.Nil, "", fmt.Errorf("all items must have the same processing type (item %d has different type)", i+1)
			}
		}
	}

	return supplierID, categoryID, processingType, nil
}

// ============================================
// SERVICE METHODS
// ============================================

func (s *purchaseRequisitionService) GetAllPRs(filter domain.PRFilter) ([]domain.PurchaseRequisition, error) {
	prs, err := s.prRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase requisitions: %w", err)
	}

	// Load items for each PR
	for i := range prs {
		items, err := s.prRepo.GetItemsByPRID(prs[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for PR %s: %w", prs[i].PRNumber, err)
		}
		prs[i].Items = items
	}

	return prs, nil
}

func (s *purchaseRequisitionService) GetPRByID(id uuid.UUID) (*domain.PurchaseRequisition, error) {
	pr, err := s.prRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase requisition not found: %w", err)
	}

	// Load items
	items, err := s.prRepo.GetItemsByPRID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR items: %w", err)
	}
	pr.Items = items

	return pr, nil
}

func (s *purchaseRequisitionService) CreatePR(
	req *domain.CreatePRRequest,
	requesterID uuid.UUID,
) (*domain.PurchaseRequisition, error) {
	// Validate division exists
	division, err := s.divisionRepo.GetByID(req.DivisionID)
	if err != nil {
		return nil, fmt.Errorf("division not found")
	}

	// Validate items same supplier and get processing type
	supplierID, _, processingType, err := s.validateItemsSameSupplier(req.Items)
	if err != nil {
		return nil, err
	}

	// Generate PR Number
	currentYear := time.Now().Year()
	prNumber, err := s.generatePRNumber(division.DivisionCode, currentYear)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PR number: %w", err)
	}

	// Create PR
	pr := &domain.PurchaseRequisition{
		PRNumber:       prNumber,
		DivisionID:     req.DivisionID,
		ProcessingType: processingType,
		RequesterID:    requesterID,
		Year:           currentYear,
		Status:         "pending",
		Notes:          req.Notes,
	}

	err = s.prRepo.Create(pr)
	if err != nil {
		return nil, fmt.Errorf("failed to create purchase requisition: %w", err)
	}

	// Create PR Items
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}

		if product.SupplierID != supplierID {
			return nil, fmt.Errorf("product %s does not belong to the same supplier", product.Name)
		}

		item := &domain.PurchaseRequisitionItem{
			PRID:       pr.ID,
			ProductID:  itemReq.ProductID,
			ItemName:   product.Name,
			CategoryID: product.CategoryID,
			SupplierID: product.SupplierID, 
			Quantity:   itemReq.Quantity,
			Unit:       product.Unit,
			UnitPrice:  product.UnitPrice, 
			Notes:      itemReq.Notes,
		}

		err = s.prRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create PR item: %w", err)
		}
	}

	// Get created PR with items
	createdPR, err := s.GetPRByID(pr.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created PR: %w", err)
	}

	return createdPR, nil
}

func (s *purchaseRequisitionService) UpdatePR(
	id uuid.UUID,
	req *domain.UpdatePRRequest,
	userID uuid.UUID,
) (*domain.PurchaseRequisition, error) {
	// Check if PR exists and is still pending
	existing, err := s.prRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase requisition not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot update PR with status: %s", existing.Status)
	}

	// Only requester can update
	if existing.RequesterID != userID {
		return nil, fmt.Errorf("only requester can update this PR")
	}

	// Validator for UpdatePRItemRequest
	supplierID, _, processingType, err := s.validateItemsSameSupplierForUpdate(req.Items)
	if err != nil {
		return nil, err
	}

	// Validate processing type matches existing
	if processingType != existing.ProcessingType {
		return nil, fmt.Errorf("cannot change processing type (current: %s, new: %s)", existing.ProcessingType, processingType)
	}

	// Update PR
	pr := &domain.PurchaseRequisition{
		ID:    id,
		Notes: req.Notes,
	}

	err = s.prRepo.Update(pr)
	if err != nil {
		return nil, fmt.Errorf("failed to update purchase requisition: %w", err)
	}

	// Delete old items
	err = s.prRepo.DeleteItemsByPRID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete old PR items: %w", err)
	}

	// Create new items
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}

		// Validate product belongs to same supplier
		if product.SupplierID != supplierID {
			return nil, fmt.Errorf("product %s does not belong to the same supplier", product.Name)
		}

		item := &domain.PurchaseRequisitionItem{
			PRID:       id,
			ProductID:  itemReq.ProductID,
			ItemName:   product.Name,
			CategoryID: product.CategoryID,
			SupplierID: product.SupplierID,
			Quantity:   itemReq.Quantity,
			Unit:       product.Unit,
			UnitPrice:  product.UnitPrice, 
			Notes:      itemReq.Notes,
		}

		err = s.prRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create PR item: %w", err)
		}
	}

	// Get updated PR
	updatedPR, err := s.GetPRByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated PR: %w", err)
	}

	return updatedPR, nil
}

func (s *purchaseRequisitionService) DeletePR(id uuid.UUID, userID uuid.UUID) error {
	// Check if PR exists
	existing, err := s.prRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("purchase requisition not found: %w", err)
	}

	if existing.Status != "pending" {
		return fmt.Errorf("cannot delete PR with status: %s", existing.Status)
	}

	// Only requester can delete
	if existing.RequesterID != userID {
		return fmt.Errorf("only requester can delete this PR")
	}

	err = s.prRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete purchase requisition: %w", err)
	}

	return nil
}

func (s *purchaseRequisitionService) ApprovePR(
	id uuid.UUID,
	approverID uuid.UUID,
	req *domain.ApprovePRRequest,
) (*domain.PurchaseRequisition, error) {
	// Check if PR exists and is pending
	existing, err := s.prRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase requisition not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot approve PR with status: %s", existing.Status)
	}

	// Update status to approved
	err = s.prRepo.UpdateStatus(id, "approved", &approverID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to approve purchase requisition: %w", err)
	}

	// Get updated PR
	approvedPR, err := s.GetPRByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get approved PR: %w", err)
	}

	return approvedPR, nil
}

func (s *purchaseRequisitionService) RejectPR(
	id uuid.UUID,
	rejectorID uuid.UUID,
	req *domain.RejectPRRequest,
) (*domain.PurchaseRequisition, error) {
	// Check if PR exists and is pending
	existing, err := s.prRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase requisition not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot reject PR with status: %s", existing.Status)
	}

	// Update status to rejected
	err = s.prRepo.UpdateStatus(id, "rejected", nil, &req.RejectionReason)
	if err != nil {
		return nil, fmt.Errorf("failed to reject purchase requisition: %w", err)
	}

	// Get updated PR
	rejectedPR, err := s.GetPRByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get rejected PR: %w", err)
	}

	return rejectedPR, nil
}

func (s *purchaseRequisitionService) ClosePR(id uuid.UUID, userID uuid.UUID) (*domain.PurchaseRequisition, error) {
	// Check if PR exists and is approved
	existing, err := s.prRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase requisition not found: %w", err)
	}

	if existing.Status != "approved" {
		return nil, fmt.Errorf("can only close approved PR (current status: %s)", existing.Status)
	}

	// Update status to closed
	err = s.prRepo.UpdateStatus(id, "closed", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to close purchase requisition: %w", err)
	}

	// Get updated PR
	closedPR, err := s.GetPRByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get closed PR: %w", err)
	}

	return closedPR, nil
}
