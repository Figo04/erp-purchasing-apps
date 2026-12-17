package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type assetRepository struct {
	db *sqlx.DB
}

func NewAssetRepository(db *sqlx.DB) domain.AssetRepository {
	return &assetRepository{db: db}
}

// ============================================
// GET ALL ASSETS
// ============================================

func (r *assetRepository) GetAll(filter domain.AssetFilter) ([]domain.Asset, error) {
	assets := make([]domain.Asset, 0)

	query := `
		SELECT
			a.id, a.asset_code, a.product_id, a.name, a.category_id,
			a.ownership, a.status, a.asset_type, a.source_type,
			a.quantity, a.division_id, a.purchase_price,
			a.assigned_to, a.assigned_date, a.notes,
			a.created_at, a.updated_at,
			a.beacukai_doc_in, a.beacukai_tgl_in, a.beacukai_no_in, a.beacukai_no_aju_in,
			a.beacukai_doc_out, a.beacukai_tgl_out, a.beacukai_no_out, a.beacukai_no_aju_out,
			a.lpb_id,
			p.product_code,
			c.name as category_name,
			d.name as division_name,
			d.division_code,
			u.full_name as assigned_to_name
		FROM asset a
		LEFT JOIN master_product p ON a.product_id = p.id
		LEFT JOIN master_category c ON a.category_id = c.id
		LEFT JOIN divisions d ON a.division_id = d.id
		LEFT JOIN users u ON a.assigned_to = u.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.ProductID != nil {
		query += fmt.Sprintf(" AND a.product_id = $%d", argCount)
		args = append(args, *filter.ProductID)
		argCount++
	}

	if filter.CategoryID != nil {
		query += fmt.Sprintf(" AND a.category_id = $%d", argCount)
		args = append(args, *filter.CategoryID)
		argCount++
	}

	if filter.Ownership != nil && *filter.Ownership != "" {
		query += fmt.Sprintf(" AND a.ownership = $%d", argCount)
		args = append(args, *filter.Ownership)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND a.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.AssetType != nil && *filter.AssetType != "" {
		query += fmt.Sprintf(" AND a.asset_type = $%d", argCount)
		args = append(args, *filter.AssetType)
		argCount++
	}

	if filter.SourceType != nil && *filter.SourceType != "" {
		query += fmt.Sprintf(" AND a.source_type = $%d", argCount)
		args = append(args, *filter.SourceType)
		argCount++
	}

	if filter.DivisionID != nil {
		query += fmt.Sprintf(" AND a.division_id = $%d", argCount)
		args = append(args, *filter.DivisionID)
		argCount++
	}

	if filter.AssignedTo != nil {
		query += fmt.Sprintf(" AND a.assigned_to = $%d", argCount)
		args = append(args, *filter.AssignedTo)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(a.name) LIKE $%d OR LOWER(a.asset_code) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.BeacukaiNo != nil && *filter.BeacukaiNo != "" {
		query += fmt.Sprintf(" AND (a.beacukai_no_in ILIKE $%d OR a.beacukai_no_out ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+*filter.BeacukaiNo+"%")
		argCount++
	}

	if filter.BeacukaiNoAju != nil && *filter.BeacukaiNoAju != "" {
		query += fmt.Sprintf(" AND (a.beacukai_no_aju_in ILIKE $%d OR a.beacukai_no_aju_out ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+*filter.BeacukaiNoAju+"%")
		argCount++
	}

	query += " ORDER BY a.created_at DESC"

	err := r.db.Select(&assets, query, args...)
	if err != nil {
		return assets, fmt.Errorf("failed to get assets: %w", err)
	}

	return assets, nil
}

// ============================================
// GET BY ID
// ============================================

func (r *assetRepository) GetByID(id uuid.UUID) (*domain.Asset, error) {
	var asset domain.Asset
	query := `
		SELECT
			a.id, a.asset_code, a.product_id, a.name, a.category_id,
			a.ownership, a.status, a.asset_type, a.source_type,
			a.quantity, a.division_id, a.purchase_price,
			a.assigned_to, a.assigned_date, a.notes,
			a.created_at, a.updated_at,
			a.beacukai_doc_in, a.beacukai_tgl_in, a.beacukai_no_in, a.beacukai_no_aju_in,
			a.beacukai_doc_out, a.beacukai_tgl_out, a.beacukai_no_out, a.beacukai_no_aju_out,
			a.lpb_id,
			p.product_code,
			c.name as category_name,
			d.name as division_name,
			d.division_code,
			u.full_name as assigned_to_name
		FROM asset a
		LEFT JOIN master_product p ON a.product_id = p.id
		LEFT JOIN master_category c ON a.category_id = c.id
		LEFT JOIN divisions d ON a.division_id = d.id
		LEFT JOIN users u ON a.assigned_to = u.id
		WHERE a.id = $1
	`
	err := r.db.Get(&asset, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset by id: %w", err)
	}
	return &asset, nil
}

// ============================================
// GET BY ASSET CODE
// ============================================

func (r *assetRepository) GetByAssetCode(assetCode string) (*domain.Asset, error) {
	var asset domain.Asset
	query := `
		SELECT
			a.id, a.asset_code, a.product_id, a.name, a.category_id,
			a.ownership, a.status, a.asset_type, a.source_type,
			a.quantity, a.division_id, a.purchase_price,
			a.assigned_to, a.assigned_date, a.notes,
			a.created_at, a.updated_at,
			a.beacukai_doc_in, a.beacukai_tgl_in, a.beacukai_no_in, a.beacukai_no_aju_in,
			a.beacukai_doc_out, a.beacukai_tgl_out, a.beacukai_no_out, a.beacukai_no_aju_out,
			a.lpb_id,
			p.product_code,
			c.name as category_name,
			d.name as division_name,
			d.division_code,
			u.full_name as assigned_to_name
		FROM asset a
		LEFT JOIN master_product p ON a.product_id = p.id
		LEFT JOIN master_category c ON a.category_id = c.id
		LEFT JOIN divisions d ON a.division_id = d.id
		LEFT JOIN users u ON a.assigned_to = u.id
		WHERE a.asset_code = $1
	`
	err := r.db.Get(&asset, query, assetCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset by code: %w", err)
	}
	return &asset, nil
}

// ============================================
// CREATE ASSET
// ============================================

func (r *assetRepository) Create(asset *domain.Asset) error {
	query := `
		INSERT INTO asset
			(asset_code, product_id, name, category_id, 
			 ownership, status, asset_type, source_type,
			 quantity, division_id, purchase_price, notes,
			 beacukai_doc_in, beacukai_tgl_in, beacukai_no_in, beacukai_no_aju_in,
			 lpb_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		asset.AssetCode,
		asset.ProductID,
		asset.Name,
		asset.CategoryID,
		asset.Ownership,
		asset.Status,
		asset.AssetType,
		asset.SourceType,
		asset.Quantity,
		asset.DivisionID,
		asset.PurchasePrice,
		asset.Notes,
		asset.BeacukaiDocIn,
		asset.BeacukaiTglIn,
		asset.BeacukaiNoIn,
		asset.BeacukaiNoAjuIn,
		asset.LPBID,
	).Scan(&asset.ID, &asset.CreatedAt, &asset.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create asset: %w", err)
	}
	return nil
}

// ============================================
// UPDATE ASSET
// ============================================

func (r *assetRepository) Update(asset *domain.Asset) error {
	query := `
		UPDATE asset
		SET 
			name = $1,
			status = $2,
			asset_type = $3,
			quantity = $4,
			division_id = $5,
			purchase_price = $6,
			assigned_to = $7,
			assigned_date = $8,
			notes = $9,
			beacukai_doc_out = $10,
			beacukai_tgl_out = $11,
			beacukai_no_out = $12,
			beacukai_no_aju_out = $13,
			updated_at = NOW()
		WHERE id = $14
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		asset.Name,
		asset.Status,
		asset.AssetType,
		asset.Quantity,
		asset.DivisionID,
		asset.PurchasePrice,
		asset.AssignedTo,
		asset.AssignedDate,
		asset.Notes,
		asset.BeacukaiDocOut,
		asset.BeacukaiTglOut,
		asset.BeacukaiNoOut,
		asset.BeacukaiNoAjuOut,
		asset.ID,
	).Scan(&asset.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update asset: %w", err)
	}
	return nil
}

// ============================================
// DELETE ASSET
// ============================================

func (r *assetRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM asset WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete asset: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("asset not found")
	}

	return nil
}

// ============================================
// TRANSACTION METHODS
// ============================================

func (r *assetRepository) CreateTransaction(transaction *domain.InventoryTransaction) error {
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
		return fmt.Errorf("failed to create asset transaction: %w", err)
	}
	return nil
}

func (r *assetRepository) GetTransactionsByAssetID(assetID uuid.UUID) ([]domain.InventoryTransaction, error) {
	transactions := make([]domain.InventoryTransaction, 0)
	
	query := `
		SELECT
			it.id, it.inventory_id, it.asset_id, it.transaction_type,
			it.quantity, it.from_location, it.to_location,
			it.reference_type, it.reference_id, it.performed_by,
			it.notes, it.created_at,
			u.full_name as performed_by_name
		FROM inventory_transaction it
		LEFT JOIN users u ON it.performed_by = u.id
		WHERE it.asset_id = $1
		ORDER BY it.created_at DESC
	`
	err := r.db.Select(&transactions, query, assetID)
	if err != nil {
		return transactions, fmt.Errorf("failed to get transactions: %w", err)
	}
	return transactions, nil
}