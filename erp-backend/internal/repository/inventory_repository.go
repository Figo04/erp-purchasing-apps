package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type inventoryRepository struct {
	db *sqlx.DB
}

func NewInventoryRepository(db *sqlx.DB) domain.InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) GetAll(filter domain.InventoryFilter) ([]domain.Inventory, error) {
	inventories := make([]domain.Inventory, 0)

	query := `
		SELECT
			i.id, i.product_id, i.category_id, i.po_item_id, i.lpb_item_id,
			i.item_name, i.quantity, i.unit, i.location,
			i.status, i.received_date, i.notes, i.created_at, i.updated_at,
			i.beacukai_doc, i.beacukai_tgl, i.beacukai_no, i.beacukai_no_aju, i.lpb_id,
			p.product_code,
			p.name as product_name,
			c.name as category_name
		FROM inventory i
		LEFT JOIN master_product p ON i.product_id = p.id
		LEFT JOIN master_category c ON i.category_id = c.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.ProductID != nil {
		query += fmt.Sprintf(" AND i.product_id = $%d", argCount)
		args = append(args, *filter.ProductID)
		argCount++
	}

	if filter.CategoryID != nil {
		query += fmt.Sprintf(" AND i.category_id = $%d", argCount)
		args = append(args, *filter.CategoryID)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND i.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.Location != nil && *filter.Location != "" {
		query += fmt.Sprintf(" AND i.location = $%d", argCount)
		args = append(args, *filter.Location)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(i.item_name) LIKE $%d OR LOWER(p.product_code) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.BeacukaiNo != nil && *filter.BeacukaiNo != "" {
		query += fmt.Sprintf(" AND i.beacukai_no ILIKE $%d", argCount)
		args = append(args, "%"+*filter.BeacukaiNo+"%")
		argCount++
	}

	if filter.BeacukaiNoAju != nil && *filter.BeacukaiNoAju != "" {
		query += fmt.Sprintf(" AND i.beacukai_no_aju ILIKE $%d", argCount)
		args = append(args, "%"+*filter.BeacukaiNoAju+"%")
		argCount++
	}

	if filter.BeacukaiFrom != nil {
		query += fmt.Sprintf(" AND i.beacukai_tgl >= $%d", argCount)
		args = append(args, *filter.BeacukaiFrom)
		argCount++
	}

	if filter.BeacukaiTo != nil {
		query += fmt.Sprintf(" AND i.beacukai_tgl <= $%d", argCount)
		args = append(args, *filter.BeacukaiTo)
		argCount++
	}

	query += " ORDER BY i.created_at DESC"

	err := r.db.Select(&inventories, query, args...)
	if err != nil {
		return inventories, fmt.Errorf("failed to get inventory: %w", err)
	}

	return inventories, nil
}

func (r *inventoryRepository) GetByID(id uuid.UUID) (*domain.Inventory, error) {
	var inventory domain.Inventory
	query := `
		SELECT
			i.id, i.product_id, i.category_id, i.po_item_id, i.lpb_item_id,
			i.item_name, i.quantity, i.unit, i.location,
			i.status, i.received_date, i.notes, i.created_at, i.updated_at,
			i.beacukai_doc, i.beacukai_tgl, i.beacukai_no, i.beacukai_no_aju, i.lpb_id,
			p.product_code,
			p.name as product_name,
			c.name as category_name
		FROM inventory i
		LEFT JOIN master_product p ON i.product_id = p.id
		LEFT JOIN master_category c ON i.category_id = c.id
		WHERE i.id = $1
	`
	err := r.db.Get(&inventory, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory by id: %w", err)
	}
	return &inventory, nil
}

func (r *inventoryRepository) GetByProductID(productID uuid.UUID) (*domain.Inventory, error) {
	var inventory domain.Inventory
	query := `
		SELECT
			i.id, i.product_id, i.category_id, i.po_item_id, i.lpb_item_id,
			i.item_name, i.quantity, i.unit, i.location,
			i.status, i.received_date, i.notes, i.created_at, i.updated_at,
			i.beacukai_doc, i.beacukai_tgl, i.beacukai_no, i.beacukai_no_aju, i.lpb_id,
			p.product_code,
			p.name as product_name,
			c.name as category_name
		FROM inventory i
		LEFT JOIN master_product p ON i.product_id = p.id
		LEFT JOIN master_category c ON i.category_id = c.id
		WHERE i.product_id = $1 AND i.status = 'available'
		LIMIT 1
	`
	err := r.db.Get(&inventory, query, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory by product id: %w", err)
	}
	return &inventory, nil
}

func (r *inventoryRepository) Create(inventory *domain.Inventory) error {
	query := `
		INSERT INTO inventory
			(product_id, category_id, po_item_id, lpb_item_id, item_name, 
			 quantity, unit, location, status, received_date, notes,
			 beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju, lpb_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		inventory.ProductID,
		inventory.CategoryID,
		inventory.POItemID,
		inventory.LPBItemID,
		inventory.ProductName,
		inventory.Quantity,
		inventory.Unit,
		inventory.Location,
		inventory.Status,
		inventory.ReceivedDate,
		inventory.Notes,
		inventory.BeacukaiDoc,
		inventory.BeacukaiTgl,
		inventory.BeacukaiNo,
		inventory.BeacukaiNoAju,
		inventory.LPBID,
	).Scan(&inventory.ID, &inventory.CreatedAt, &inventory.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create inventory: %w", err)
	}
	return nil
}

func (r *inventoryRepository) Update(inventory *domain.Inventory) error {
	query := `
		UPDATE inventory
		SET 
			quantity = $1,
			location = $2,
			status = $3,
			notes = $4,
			updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		inventory.Quantity,
		inventory.Location,
		inventory.Status,
		inventory.Notes,
		inventory.ID,
	).Scan(&inventory.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update inventory: %w", err)
	}
	return nil
}

func (r *inventoryRepository) UpdateQuantity(id uuid.UUID, quantity int) error {
	query := `
		UPDATE inventory
		SET quantity = $1, updated_at = NOW()
		WHERE id = $2
	`
	result, err := r.db.Exec(query, quantity, id)
	if err != nil {
		return fmt.Errorf("failed to update inventory quantity: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory not found")
	}

	return nil
}

func (r *inventoryRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM inventory WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory not found")
	}

	return nil
}

func (r *inventoryRepository) CreateTransaction(transaction *domain.InventoryTransaction) error {
	query := `
		INSERT INTO inventory_transaction
			(inventory_id, asset_id, transaction_type, quantity, 
			 from_location, to_location, reference_type, reference_id,
			 performed_by, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		transaction.InventoryID,
		transaction.AssetID,
		transaction.TransactionType,
		transaction.Quantity,
		transaction.FromLocation,
		transaction.ToLocation,
		transaction.ReferenceType,
		transaction.ReferenceID,
		transaction.PerformedBy,
		transaction.Notes,
	).Scan(&transaction.ID, &transaction.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create inventory transaction: %w", err)
	}
	return nil
}

func (r *inventoryRepository) GetTransactionsByInventoryID(inventoryID uuid.UUID) ([]domain.InventoryTransaction, error) {
	transaction := make([]domain.InventoryTransaction, 0)
	
	query := `
		SELECT
			it.id, it.inventory_id, it.asset_id, it.transaction_type,
			it.quantity, it.from_location, it.to_location,
			it.reference_type, it.reference_id, it.performed_by,
			it.notes, it.created_at,
			u.full_name as performed_by_name
		FROM inventory_transaction it
		LEFT JOIN users u ON it.performed_by = u.id
		WHERE it.inventory_id = $1
		ORDER BY it.created_at DESC
	`
	err := r.db.Select(&transaction, query, inventoryID)
	if err != nil {
		return transaction, fmt.Errorf("failed to get transaction: %w", err)
	}
	return transaction, nil
}

func (r *inventoryRepository) GetAllTransactions(filter domain.TransactionFilter) ([]domain.InventoryTransaction, error) {
	transaction := make([]domain.InventoryTransaction, 0)

	query := `
		SELECT
			it.id, it.inventory_id, it.asset_id, it.transaction_type,
			it.quantity, it.from_location, it.to_location,
			it.reference_type, it.reference_id, it.performed_by,
			it.notes, it.created_at,
			u.full_name as performed_by_name
		FROM inventory_transaction it
		LEFT JOIN users u ON it.performed_by = u.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.InventoryID != nil {
		query += fmt.Sprintf(" AND it.inventory_id = $%d", argCount)
		args = append(args, *filter.InventoryID)
		argCount++
	}

	if filter.AssetID != nil {
		query += fmt.Sprintf(" AND it.asset_id = $%d", argCount)
		args = append(args, *filter.AssetID)
		argCount++
	}

	if filter.TransactionType != nil && *filter.TransactionType != "" {
		query += fmt.Sprintf(" AND it.transaction_type = $%d", argCount)
		args = append(args, *filter.TransactionType)
		argCount++
	}

	if filter.PerformedBy != nil {
		query += fmt.Sprintf(" AND it.performed_by = $%d", argCount)
		args = append(args, *filter.PerformedBy)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND it.created_at >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND it.created_at <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	query += " ORDER BY it.created_at DESC"

	err := r.db.Select(&transaction, query, args...)
	if err != nil {
		return transaction, fmt.Errorf("failed to get transaction: %w", err)
	}

	return transaction, nil
}

func (r *inventoryRepository) SearchByBeacukai(beacukaiNo *string, beacukaiAju *string, fromDate *time.Time, toDate *time.Time) ([]domain.Inventory, error) {
	inventories := make([]domain.Inventory, 0)

	query := `
		SELECT
			i.id, i.product_id, i.category_id, i.po_item_id, i.lpb_item_id,
			i.item_name, i.quantity, i.unit, i.location,
			i.status, i.received_date, i.notes, i.created_at, i.updated_at,
			i.beacukai_doc, i.beacukai_tgl, i.beacukai_no, i.beacukai_no_aju, i.lpb_id,
			p.product_code,
			p.name as product_name,
			c.name as category_name
		FROM inventory i
		LEFT JOIN master_product p ON i.product_id = p.id
		LEFT JOIN master_category c ON i.category_id = c.id
		WHERE i.beacukai_no IS NOT NULL
	`

	args := []interface{}{}
	argCount := 1

	if beacukaiNo != nil && *beacukaiNo != "" {
		query += fmt.Sprintf(" AND i.beacukai_no ILIKE $%d", argCount)
		args = append(args, "%"+*beacukaiNo+"%")
		argCount++
	}

	if beacukaiAju != nil && *beacukaiAju != "" {
		query += fmt.Sprintf(" AND i.beacukai_no_aju ILIKE $%d", argCount)
		args = append(args, "%"+*beacukaiAju+"%")
		argCount++
	}

	if fromDate != nil {
		query += fmt.Sprintf(" AND i.beacukai_tgl >= $%d", argCount)
		args = append(args, *fromDate)
		argCount++
	}

	if toDate != nil {
		query += fmt.Sprintf(" AND i.beacukai_tgl <= $%d", argCount)
		args = append(args, *toDate)
		argCount++
	}

	query += " ORDER BY i.beacukai_tgl DESC NULLS LAST, i.created_at DESC"

	err := r.db.Select(&inventories, query, args...)
	if err != nil {
		return inventories, fmt.Errorf("failed to search inventory by beacukai: %w", err)
	}

	return inventories, nil
}