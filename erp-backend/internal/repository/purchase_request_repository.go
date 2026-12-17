package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type purchaseRequisitionRepository struct {
	db *sqlx.DB
}

func NewPurchaseRequisitionRepository(db *sqlx.DB) domain.PurchaseRequisitionRepository {
	return &purchaseRequisitionRepository{db: db}
}

// ============================================
// PR METHODS
// ============================================

func (r *purchaseRequisitionRepository) GetAll(filter domain.PRFilter) ([]domain.PurchaseRequisition, error) {
	prs := make([]domain.PurchaseRequisition, 0)

	query := `
		SELECT
			pr.id, pr.pr_number, pr.division_id, pr.processing_type,
			pr.requester_id, pr.year, pr.status, pr.approved_by,
			pr.approved_at, pr.rejection_reason, pr.notes,
			pr.created_at, pr.updated_at,
			d.division_code, d.name as division_name,
			u1.full_name as requester_name,
			u2.full_name as approved_by_name
		FROM purchase_requisition pr
		LEFT JOIN divisions d ON pr.division_id = d.id
		LEFT JOIN users u1 ON pr.requester_id = u1.id
		LEFT JOIN users u2 ON pr.approved_by = u2.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	// Apply filter
	if filter.DivisionID != nil {
		query += fmt.Sprintf(" AND pr.division_id = $%d", argCount)
		args = append(args, *filter.DivisionID)
		argCount++
	}

	if filter.RequesterID != nil {
		query += fmt.Sprintf(" AND pr.requester_id = $%d", argCount)
		args = append(args, filter.RequesterID)
		argCount++
	}

	if filter.ProcessingType != nil && *filter.ProcessingType != "" {
		query += fmt.Sprintf(" AND pr.processing_type = $%d", argCount)
		args = append(args, *filter.ProcessingType)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND pr.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.Year != nil {
		query += fmt.Sprintf(" AND pr.year = $%d", argCount)
		args = append(args, *filter.Year)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND LOWER(pr.pr_number) LIKE $%d", argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.SupplierID != nil {
		query += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM purchase_requisition_item pri
			LEFT JOIN master_product p ON pri.product_id = p.id
			WHERE pri.pr_id = pr.id AND p.supplier_id = $%d
		)`, argCount)
		args = append(args, *filter.SupplierID)
		argCount++
	}

	query += " ORDER BY pr.created_at DESC"

	err := r.db.Select(&prs, query, args...)
	if err != nil {
		return prs, fmt.Errorf("failed to get purchase requisition: %w", err)
	}

	if prs == nil {
		return []domain.PurchaseRequisition{}, nil
	}

	return prs, nil
}

func (r *purchaseRequisitionRepository) GetByID(id uuid.UUID) (*domain.PurchaseRequisition, error) {
	var pr domain.PurchaseRequisition
	query := `
		SELECT
			pr.id, pr.pr_number, pr.division_id, pr.processing_type,
			pr.requester_id, pr.year, pr.status, pr.approved_by,
			pr.approved_at, pr.rejection_reason, pr.notes,
			pr.created_at, pr.updated_at,
			d.division_code, d.name as division_name,
			u1.full_name as requester_name,
			u2.full_name as approved_by_name
		FROM purchase_requisition pr
		LEFT JOIN divisions d ON pr.division_id = d.id
		LEFT JOIN users u1 ON pr.requester_id = u1.id
		LEFT JOIN users u2 ON pr.approved_by = u2.id
		WHERE pr.id = $1
	`
	err := r.db.Get(&pr, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase requisition by id: %w", err)
	}
	return &pr, nil
}

func (r *purchaseRequisitionRepository) GetByPRNumber(prNumber string) (*domain.PurchaseRequisition, error) {
	var pr domain.PurchaseRequisition
	query := `
		SELECT
			pr.id, pr.pr_number, pr.division_id, pr.processing_type,
			pr.requester_id, pr.year, pr.status, pr.approved_by,
			pr.approved_at, pr.rejection_reason, pr.notes,
			pr.created_at, pr.updated_at,
			d.division_code, d.name as division_name,
			u1.full_name as requester_name,
			u2.full_name as approved_by_name
		FROM purchase_requisition pr
		LEFT JOIN divisions d ON pr.division_id = d.id
		LEFT JOIN users u1 ON pr.requester_id = u1.id
		LEFT JOIN users u2 ON pr.approved_by = u2.id
		WHERE pr.pr_number = $1
	`
	err := r.db.Get(&pr, query, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase requisition by number: %w", err)
	}
	return &pr, nil
}

func (r *purchaseRequisitionRepository) Create(pr *domain.PurchaseRequisition) error {
	query := `
		INSERT INTO purchase_requisition
			(pr_number, division_id, processing_type, requester_id, year, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		pr.PRNumber,
		pr.DivisionID,
		pr.ProcessingType,
		pr.RequesterID,
		pr.Year,
		pr.Status,
		pr.Notes,
	).Scan(&pr.ID, &pr.CreatedAt, &pr.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create purchase requisition: %w", err)
	}
	return nil
}

func (r *purchaseRequisitionRepository) Update(pr *domain.PurchaseRequisition) error {
	query := `
		UPDATE purchase_requisition
		SET notes = $1, updated_at = NOW()
		WHERE id = $2 AND status = 'pending'
		RETURNING updated_at
	`

	err := r.db.QueryRow(query, pr.Notes, pr.ID).Scan(&pr.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update purchase requisition: %w", err)
	}
	return nil
}

func (r *purchaseRequisitionRepository) Delete(id uuid.UUID) error {
	query := `
		DELETE FROM purchase_requisition
		WHERE id = $1 AND status = 'pending'
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete purchase requisition: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("purchase requisition not found or cannot be deleted")
	}

	return nil
}

func (r *purchaseRequisitionRepository) UpdateStatus(
	id uuid.UUID,
	status string,
	approvedBy *uuid.UUID,
	rejectionReason *string,
) error {
	query := `
		UPDATE purchase_requisition
		SET 
			status = $1,
			approved_by = COALESCE($2, approved_by),
			approved_at = CASE WHEN $2 IS NOT NULL THEN NOW() ELSE approved_at END,
			rejection_reason = $3,
			updated_at = NOW()
		WHERE id = $4
	`

	result, err := r.db.Exec(query, status, approvedBy, rejectionReason, id)
	if err != nil {
		return fmt.Errorf("failed to update purchase requisition status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("purchase requisition not found")
	}

	return nil
}

// ============================================
// PR ITEMS METHODS (UPDATED)
// ============================================

func (r *purchaseRequisitionRepository) GetItemsByPRID(prID uuid.UUID) ([]domain.PurchaseRequisitionItem, error) {
	items := make([]domain.PurchaseRequisitionItem, 0)

	query := `
		SELECT
			pri.id, 
			pri.pr_id, 
			pri.product_id, 
			pri.item_name,
			pri.quantity, 
			pri.unit, 
			COALESCE(pri.unit_price, p.unit_price, 0) as unit_price,
			COALESCE(pri.subtotal, pri.quantity * COALESCE(pri.unit_price, p.unit_price, 0), 0) as subtotal,
			pri.notes, 
			pri.created_at,
			COALESCE(p.product_code, '') as product_code,
			COALESCE(pri.category_id, p.category_id) as category_id,
			COALESCE(pri.category_name, c.name, '') as category_name,
			COALESCE(pri.supplier_id, p.supplier_id) as supplier_id,
			COALESCE(pri.supplier_name, s.name, '') as supplier_name
		FROM purchase_requisition_item pri
		LEFT JOIN master_product p ON pri.product_id = p.id
		LEFT JOIN master_category c ON COALESCE(pri.category_id, p.category_id) = c.id
		LEFT JOIN suppliers s ON COALESCE(pri.supplier_id, p.supplier_id) = s.id
		WHERE pri.pr_id = $1
		ORDER BY pri.created_at ASC
	`
	err := r.db.Select(&items, query, prID)
	if err != nil {
		return items, fmt.Errorf("failed to get PR items: %w", err)
	}
	return items, nil
}

func (r *purchaseRequisitionRepository) CreateItem(item *domain.PurchaseRequisitionItem) error {
	query := `
		INSERT INTO purchase_requisition_item
			(pr_id, product_id, item_name, category_id, supplier_id, quantity, unit, unit_price, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		item.PRID,
		item.ProductID,
		item.ItemName,
		item.CategoryID,
		item.SupplierID,
		item.Quantity,
		item.Unit,
		item.UnitPrice,
		item.Notes,
	).Scan(&item.ID, &item.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create PR item: %w", err)
	}
	return nil
}

func (r *purchaseRequisitionRepository) DeleteItemsByPRID(prID uuid.UUID) error {
	query := `DELETE FROM purchase_requisition_item WHERE pr_id = $1`
	_, err := r.db.Exec(query, prID)
	if err != nil {
		return fmt.Errorf("failed to delete PR items: %w", err)
	}
	return nil
}

// ============================================
// PR NUMBER GENERATION
// ============================================

func (r *purchaseRequisitionRepository) GetLastPRNumber(divisionCode string, year int) (string, error) {
	var prNumber string
	query := `
		SELECT pr.pr_number
		FROM purchase_requisition pr
		LEFT JOIN divisions d ON pr.division_id = d.id
		WHERE d.division_code = $1 AND pr.year = $2
		ORDER BY pr.created_at DESC
		LIMIT 1
	`
	err := r.db.Get(&prNumber, query, divisionCode, year)
	if err != nil {
		// No previous PR found, return empty string
		return "", nil
	}
	return prNumber, nil
}
