package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type purchaseOrderRepository struct {
	db *sqlx.DB
}

func NewPurchaseOrderRepository(db *sqlx.DB) domain.PurchaseOrderRepository {
	return &purchaseOrderRepository{db: db}
}

// ============================================
// PO METHODS
// ============================================

func (r *purchaseOrderRepository) GetAll(filter domain.POFilter) ([]domain.PurchaseOrder, error) {
	var pos []domain.PurchaseOrder

	query := `
		SELECT
			po.id, po.po_number, po.supplier_id, po.order_date,
			po.expected_delivery_date, po.total_amount, po.status,
			po.shipment_status, po.total_shipped, po.created_by,
			po.approved_by, po.approved_at, po.notes,
			po.created_at, po.updated_at,
			s.supplier_code, s.name as supplier_name,
			u1.full_name as created_by_name,
			u2.full_name as approved_by_name
		FROM purchase_order po
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN users u1 ON po.created_by = u1.id
		LEFT JOIN users u2 ON po.approved_by = u2.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.SupplierID != nil {
		query += fmt.Sprintf(" AND po.supplier_id = $%d", argCount)
		args = append(args, *filter.SupplierID)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND po.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.ShipmentStatus != nil && *filter.ShipmentStatus != "" {
		query += fmt.Sprintf(" AND po.shipment_status = $%d", argCount)
		args = append(args, *filter.ShipmentStatus)
		argCount++
	}

	if filter.CreatedBy != nil {
		query += fmt.Sprintf(" AND po.created_by = $%d", argCount)
		args = append(args, *filter.CreatedBy)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND LOWER(po.po_number) LIKE $%d", argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND po.order_date >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND po.order_date <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	query += " ORDER BY po.created_at DESC"

	err := r.db.Select(&pos, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase orders: %w", err)
	}

	if pos == nil {
		return []domain.PurchaseOrder{}, nil
	}

	return pos, nil
}

func (r *purchaseOrderRepository) GetByID(id uuid.UUID) (*domain.PurchaseOrder, error) {
	var po domain.PurchaseOrder
	query := `
    	SELECT
    	    po.id, po.po_number, po.supplier_id, po.order_date,
    	    po.expected_delivery_date, po.total_amount, po.status,
    	    po.shipment_status, po.total_shipped, po.created_by,
    	    po.approved_by, po.approved_at, po.notes,  
    	    po.created_at, po.updated_at,
    	    s.supplier_code, s.name as supplier_name,
    	    u1.full_name as created_by_name,
    	    u2.full_name as approved_by_name
    	FROM purchase_order po
    	LEFT JOIN suppliers s ON po.supplier_id = s.id
    	LEFT JOIN users u1 ON po.created_by = u1.id
    	LEFT JOIN users u2 ON po.approved_by = u2.id
    	WHERE po.id = $1
	`
	err := r.db.Get(&po, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase order by id: %w", err)
	}
	return &po, nil
}

func (r *purchaseOrderRepository) GetByPONumber(poNumber string) (*domain.PurchaseOrder, error) {
	var po domain.PurchaseOrder
	query := `
		SELECT
			po.id, po.po_number, po.supplier_id, po.order_date,
			po.expected_delivery_date, po.total_amount, po.status,
			po.shipment_status, po.total_shipped, po.created_by,
			po.approved_by, po.approved_at, po.notes,
			po.created_at, po.updated_at,
			s.supplier_code, s.name as supplier_name,
			u1.full_name as created_by_name,
			u2.full_name as approved_by_name
		FROM purchase_order po
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN users u1 ON po.created_by = u1.id
		LEFT JOIN users u2 ON po.approved_by = u2.id
		WHERE po.po_number = $1
	`
	err := r.db.Get(&po, query, poNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase order by number: %w", err)
	}
	return &po, nil
}

func (r *purchaseOrderRepository) Create(po *domain.PurchaseOrder) error {
	query := `
		INSERT INTO purchase_order
			(po_number, supplier_id, order_date, expected_delivery_date,
			 total_amount, status, shipment_status, total_shipped,
			 created_by, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		po.PONumber,
		po.SupplierID,
		po.OrderDate,
		po.ExpectedDeliveryDate,
		po.TotalAmount,
		po.Status,
		po.ShipmentStatus,
		po.TotalShipped,
		po.CreatedBy,
		po.Notes,
	).Scan(&po.ID, &po.CreatedAt, &po.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create purchase order: %w", err)
	}
	return nil
}

func (r *purchaseOrderRepository) Update(po *domain.PurchaseOrder) error {
	query := `
		UPDATE purchase_order
		SET 
			expected_delivery_date = $1,
			total_amount = $2,
			notes = $3,
			updated_at = NOW()
		WHERE id = $4 AND status = 'pending'
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		po.ExpectedDeliveryDate,
		po.TotalAmount,
		po.Notes,
		po.ID,
	).Scan(&po.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update purchase order: %w", err)
	}
	return nil
}

func (r *purchaseOrderRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM purchase_order WHERE id = $1 AND status = 'pending'`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete purchase order: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("purchase order not found or cannot be deleted")
	}

	return nil
}

func (r *purchaseOrderRepository) UpdateStatus(id uuid.UUID, status string, approvedBy *uuid.UUID) error {
	query := `
		UPDATE purchase_order
		SET 
			status = $1,
			approved_by = COALESCE($2, approved_by),
			approved_at = CASE WHEN $2 IS NOT NULL THEN NOW() ELSE approved_at END,
			updated_at = NOW()
		WHERE id = $3
	`

	result, err := r.db.Exec(query, status, approvedBy, id)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("purchase order not found")
	}

	return nil
}

func (r *purchaseOrderRepository) UpdateShipmentStatus(id uuid.UUID, shipmentStatus string, totalShipped int) error {
	query := `
		UPDATE purchase_order
		SET 
			shipment_status = $1,
			total_shipped = $2,
			updated_at = NOW()
		WHERE id = $3
	`

	result, err := r.db.Exec(query, shipmentStatus, totalShipped, id)
	if err != nil {
		return fmt.Errorf("failed to update shipment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("purchase order not found")
	}

	return nil
}

// ============================================
// PO ITEMS METHODS
// ============================================

func (r *purchaseOrderRepository) GetItemsByPOID(poID uuid.UUID) ([]domain.PurchaseOrderItem, error) {
	var items []domain.PurchaseOrderItem
	query := `
		SELECT
			poi.id, poi.po_id, poi.product_id, poi.item_name,
			poi.quantity, poi.unit, poi.unit_price, poi.subtotal,
			poi.created_at,
			p.product_code,
			p.category_id,
			c.name as category_name
		FROM purchase_order_item poi
		LEFT JOIN master_product p ON poi.product_id = p.id
		LEFT JOIN master_category c ON p.category_id = c.id
		WHERE poi.po_id = $1
		ORDER BY poi.created_at ASC
	`
	err := r.db.Select(&items, query, poID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PO items: %w", err)
	}
	return items, nil
}

func (r *purchaseOrderRepository) CreateItem(item *domain.PurchaseOrderItem) error {
	query := `
		INSERT INTO purchase_order_item
			(po_id, product_id, item_name, category_id, quantity, unit, unit_price)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		item.POID,
		item.ProductID,
		item.ItemName,
		item.CategoryID,
		item.Quantity,
		item.Unit,
		item.UnitPrice,
	).Scan(&item.ID, &item.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create PO item: %w", err)
	}
	return nil
}

func (r *purchaseOrderRepository) DeleteItemsByPOID(poID uuid.UUID) error {
	query := `DELETE FROM purchase_order_item WHERE po_id = $1`
	_, err := r.db.Exec(query, poID)
	if err != nil {
		return fmt.Errorf("failed to delete PO items: %w", err)
	}
	return nil
}

// ============================================
// PO-PR MAPPING METHODS
// ============================================

func (r *purchaseOrderRepository) CreatePOPRMapping(mapping *domain.POPRMapping) error {
	query := `
		INSERT INTO po_pr_mapping (po_id, pr_id)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(query, mapping.POID, mapping.PRID).Scan(&mapping.ID, &mapping.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create PO-PR mapping: %w", err)
	}
	return nil
}

func (r *purchaseOrderRepository) GetPRsByPOID(poID uuid.UUID) ([]string, error) {
	var prNumbers []string
	query := `
		SELECT pr.pr_number
		FROM po_pr_mapping ppm
		JOIN purchase_requisition pr ON ppm.pr_id = pr.id
		WHERE ppm.po_id = $1
		ORDER BY pr.created_at ASC
	`
	err := r.db.Select(&prNumbers, query, poID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by PO ID: %w", err)
	}
	return prNumbers, nil
}

func (r *purchaseOrderRepository) GetPOsByPRID(prID uuid.UUID) ([]domain.PurchaseOrder, error) {
	var pos []domain.PurchaseOrder
	query := `
		SELECT
			po.id, po.po_number, po.supplier_id, po.order_date,
			po.expected_delivery_date, po.total_amount, po.status,
			po.shipment_status, po.total_shipped, po.created_by,
			po.notes, po.created_at, po.updated_at,
			s.supplier_code, s.name as supplier_name
		FROM po_pr_mapping ppm
		JOIN purchase_order po ON ppm.po_id = po.id
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		WHERE ppm.pr_id = $1
		ORDER BY po.created_at DESC
	`
	err := r.db.Select(&pos, query, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get POs by PR ID: %w", err)
	}
	return pos, nil
}

// ============================================
// PO NUMBER GENERATION
// ============================================

func (r *purchaseOrderRepository) GetLastPONumber(categoryPrefix string, year int) (string, error) {
	var poNumber string
	query := `
		SELECT po.po_number
		FROM purchase_order po
		WHERE po.po_number LIKE $1
		ORDER BY po.created_at DESC
		LIMIT 1
	`
	pattern := fmt.Sprintf("%s-%d-%%", categoryPrefix, year)
	err := r.db.Get(&poNumber, query, pattern)
	if err != nil {
		return "", nil
	}
	return poNumber, nil
}
