package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type purchaseOrderService struct {
	poRepo       domain.PurchaseOrderRepository
	prRepo       domain.PurchaseRequisitionRepository
	productRepo  domain.ProductRepository
	supplierRepo domain.SupplierRepository
	categoryRepo domain.CategoryRepository
}

func NewPurchaseOrderService(
	poRepo domain.PurchaseOrderRepository,
	prRepo domain.PurchaseRequisitionRepository,
	productRepo domain.ProductRepository,
	supplierRepo domain.SupplierRepository,
	categoryRepo domain.CategoryRepository,
) domain.PurchaseOrderService {
	return &purchaseOrderService{
		poRepo:       poRepo,
		prRepo:       prRepo,
		productRepo:  productRepo,
		supplierRepo: supplierRepo,
		categoryRepo: categoryRepo,
	}
}

// ============================================
// HELPER: Generate PO prefix from category
// ============================================

func (s *purchaseOrderService) getPOPrefixFromCategory(categoryCode string) (string, error) {
	var prefix string
	if strings.Contains(categoryCode, ".") {
		prefix = strings.Split(categoryCode, ".")[0]
	} else {
		prefix = categoryCode
	}

	switch prefix {
	case "1":
		return "MAT", nil
	case "2":
		return "AST", nil
	case "3", "4":
		return "LOG", nil
	default:
		return "", fmt.Errorf("unknown category prefix: %s", prefix)
	}
}

// ============================================
// HELPER: Generate PO Number
// ============================================

func (s *purchaseOrderService) generatePONumber(categoryCode string, year int) (string, error) {
	prefix, err := s.getPOPrefixFromCategory(categoryCode)
	if err != nil {
		return "", err
	}

	lastPONumber, err := s.poRepo.GetLastPONumber(prefix, year)

	var sequence int
	if err != nil || lastPONumber == "" {
		sequence = 1
	} else {
		parts := strings.Split(lastPONumber, "-")
		if len(parts) != 3 {
			return "", fmt.Errorf("invalid PO number format: %s", lastPONumber)
		}

		lastSeq, err := strconv.Atoi(parts[2])
		if err != nil {
			return "", fmt.Errorf("failed to parse sequence number: %w", err)
		}
		sequence = lastSeq + 1
	}

	poNumber := fmt.Sprintf("%s-%d-%03d", prefix, year, sequence)
	return poNumber, nil
}

// ============================================
// Validate Items Same SUPPLIER (not category)
// ============================================

func (s *purchaseOrderService) validateItemsSameSupplier(items []domain.CreatePOItemRequest, supplierID uuid.UUID) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("items cannot be empty")
	}

	var categoryCode string

	for i, item := range items {
		if item.ProductID == nil {
			return "", fmt.Errorf("item %d: product_id is required", i+1)
		}

		product, err := s.productRepo.GetByID(*item.ProductID)
		if err != nil {
			return "", fmt.Errorf("product not found for item %d", i+1)
		}

		if product.SupplierID != supplierID {
			return "", fmt.Errorf("item %d: product '%s' is not from the selected supplier", i+1, product.Name)
		}

		// Get category code for PO number generation (use first item's category)
		if i == 0 {
			category, err := s.categoryRepo.GetByID(product.CategoryID)
			if err != nil {
				return "", fmt.Errorf("category not found")
			}
			categoryCode = category.Code
		}
	}

	return categoryCode, nil
}

// ============================================
// SERVICE METHODS
// ============================================

func (s *purchaseOrderService) GetAllPOs(filter domain.POFilter) ([]domain.PurchaseOrder, error) {
	pos, err := s.poRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase orders: %w", err)
	}

	for i := range pos {
		items, err := s.poRepo.GetItemsByPOID(pos[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for PO %s: %w", pos[i].PONumber, err)
		}
		pos[i].Items = items

		prNumbers, err := s.poRepo.GetPRsByPOID(pos[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get PRs for PO %s: %w", pos[i].PONumber, err)
		}
		pos[i].PRs = prNumbers
	}

	return pos, nil
}

func (s *purchaseOrderService) GetPOByID(id uuid.UUID) (*domain.PurchaseOrder, error) {
	po, err := s.poRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase order not found: %w", err)
	}

	items, err := s.poRepo.GetItemsByPOID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get po items: %w", err)
	}
	po.Items = items

	prNumbers, err := s.poRepo.GetPRsByPOID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs: %w", err)
	}
	po.PRs = prNumbers

	return po, nil
}

func (s *purchaseOrderService) CreatePO(req *domain.CreatePORequest, createdBy uuid.UUID) (*domain.PurchaseOrder, error) {
	// Validate supplier exists
	_, err := s.supplierRepo.GetByID(req.SupplierID)
	if err != nil {
		return nil, fmt.Errorf("supplier not found")
	}

	categoryCode, err := s.validateItemsSameSupplier(req.Items, req.SupplierID)
	if err != nil {
		return nil, err
	}

	// Generate PO Number
	currentYear := time.Now().Year()
	poNumber, err := s.generatePONumber(categoryCode, currentYear)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PO number: %w", err)
	}

	// Calculate total amount
	var totalAmount float64
	for _, item := range req.Items {
		totalAmount += float64(item.Quantity) * item.UnitPrice
	}

	// Create PO
	po := &domain.PurchaseOrder{
		PONumber:             poNumber,
		SupplierID:           req.SupplierID,
		OrderDate:            time.Now(),
		ExpectedDeliveryDate: req.ExpectedDeliveryDate,
		TotalAmount:          totalAmount,
		Status:               "pending",
		ShipmentStatus:       "not_shipped",
		TotalShipped:         0,
		CreatedBy:            createdBy,
		Notes:                req.Notes,
	}

	err = s.poRepo.Create(po)
	if err != nil {
		return nil, fmt.Errorf("failed to create purchase order: %w", err)
	}

	// Create PO Items
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(*itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}

		item := &domain.PurchaseOrderItem{
			POID:       po.ID,
			ProductID:  itemReq.ProductID,
			ItemName:   product.Name,
			CategoryID: product.CategoryID, 
			Quantity:   itemReq.Quantity,
			Unit:       product.Unit,
			UnitPrice:  itemReq.UnitPrice,
		}

		err = s.poRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create PO item: %w", err)
		}
	}

	// Create PO-PR mappings if PRIDs provided
	if len(req.PRIDs) > 0 {
		for _, prID := range req.PRIDs {
			mapping := &domain.POPRMapping{
				POID: po.ID,
				PRID: prID,
			}
			err = s.poRepo.CreatePOPRMapping(mapping)
			if err != nil {
				return nil, fmt.Errorf("failed to create PO-PR mapping: %w", err)
			}

			// Close the PR
			err = s.prRepo.UpdateStatus(prID, "closed", nil, nil)
			if err != nil {
				return nil, fmt.Errorf("failed to close PR: %w", err)
			}
		}
	}

	// Get created PO
	createdPO, err := s.GetPOByID(po.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created PO: %w", err)
	}

	return createdPO, nil
}

func (s *purchaseOrderService) UpdatePO(id uuid.UUID, req *domain.UpdatePORequest, userID uuid.UUID) (*domain.PurchaseOrder, error) {
	existing, err := s.poRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase order not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot update PO with status: %s", existing.Status)
	}

	if existing.CreatedBy != userID {
		return nil, fmt.Errorf("only creator can update this PO")
	}

	_, err = s.validateItemsSameSupplier(req.Items, existing.SupplierID)
	if err != nil {
		return nil, err
	}

	// Calculate total
	var totalAmount float64
	for _, item := range req.Items {
		totalAmount += float64(item.Quantity) * item.UnitPrice
	}

	po := &domain.PurchaseOrder{
		ID:                   id,
		ExpectedDeliveryDate: req.ExpectedDeliveryDate,
		TotalAmount:          totalAmount,
		Notes:                req.Notes,
	}

	err = s.poRepo.Update(po)
	if err != nil {
		return nil, fmt.Errorf("failed to update purchase order: %w", err)
	}

	// Delete old items
	err = s.poRepo.DeleteItemsByPOID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete old items: %w", err)
	}

	// Create new items
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(*itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}

		item := &domain.PurchaseOrderItem{
			POID:       id,
			ProductID:  itemReq.ProductID,
			ItemName:   product.Name,
			CategoryID: product.CategoryID,
			Quantity:   itemReq.Quantity,
			Unit:       product.Unit,
			UnitPrice:  itemReq.UnitPrice,
		}

		err = s.poRepo.CreateItem(item)
		if err != nil {
			return nil, fmt.Errorf("failed to create PO item: %w", err)
		}
	}

	updatedPO, err := s.GetPOByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated PO: %w", err)
	}

	return updatedPO, nil
}

func (s *purchaseOrderService) DeletePO(id uuid.UUID, userID uuid.UUID) error {
	existing, err := s.poRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("purchase order not found: %w", err)
	}

	if existing.Status != "pending" {
		return fmt.Errorf("cannot delete PO with status: %s", existing.Status)
	}

	if existing.CreatedBy != userID {
		return fmt.Errorf("only creator can delete this PO")
	}

	err = s.poRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete purchase order: %w", err)
	}

	return nil
}

func (s *purchaseOrderService) ApprovePO(id uuid.UUID, approverID uuid.UUID, req *domain.ApprovePORequest) (*domain.PurchaseOrder, error) {
	existing, err := s.poRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase order not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot approve PO with status: %s", existing.Status)
	}

	err = s.poRepo.UpdateStatus(id, "approved", &approverID)
	if err != nil {
		return nil, fmt.Errorf("failed to approve purchase order: %w", err)
	}

	approvedPO, err := s.GetPOByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get approved PO: %w", err)
	}

	return approvedPO, nil
}

func (s *purchaseOrderService) CancelPO(id uuid.UUID, userID uuid.UUID, req *domain.RejectPORequest) (*domain.PurchaseOrder, error) {
	existing, err := s.poRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("purchase order not found: %w", err)
	}

	if existing.Status == "received" || existing.Status == "cancelled" {
		return nil, fmt.Errorf("cannot cancel PO with status: %s", existing.Status)
	}

	err = s.poRepo.UpdateStatus(id, "cancelled", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel purchase order: %w", err)
	}

	cancelledPO, err := s.GetPOByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get cancelled PO: %w", err)
	}

	return cancelledPO, nil
}

func (s *purchaseOrderService) GetPRGroupingsBySupplier() ([]domain.PRSupplierGroup, error) {
	// Get all approved PRs
	statusApproved := "approved"
	filter := domain.PRFilter{
		Status: &statusApproved,
	}

	prs, err := s.prRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get approved PRs: %w", err)
	}

	// Group by SUPPLIER
	groupMap := make(map[uuid.UUID]*domain.PRSupplierGroup)

	for _, pr := range prs {
		// Get PR items to determine supplier
		items, err := s.prRepo.GetItemsByPRID(pr.ID)
		if err != nil || len(items) == 0 {
			continue
		}

		// All items in a PR have same supplier (validated at PR creation)
		supplierID := items[0].SupplierID
		supplierName := items[0].SupplierName

		// Create or update group
		if _, exists := groupMap[supplierID]; !exists {
			supplier, _ := s.supplierRepo.GetByID(supplierID)
			supplierCode := ""
			if supplier != nil {
				supplierCode = supplier.SupplierCode
			}

			groupMap[supplierID] = &domain.PRSupplierGroup{
				SupplierID:   supplierID,
				SupplierName: supplierName,
				SupplierCode: supplierCode,
				TotalPRs:     0,
				PRs:          []domain.PRWithItems{},
			}
		}

		groupMap[supplierID].PRs = append(groupMap[supplierID].PRs, domain.PRWithItems{
			PR:    pr,
			Items: items,
		})
		groupMap[supplierID].TotalPRs++
	}

	// Convert map to slice
	groups := []domain.PRSupplierGroup{}
	for _, group := range groupMap {
		groups = append(groups, *group)
	}

	return groups, nil
}