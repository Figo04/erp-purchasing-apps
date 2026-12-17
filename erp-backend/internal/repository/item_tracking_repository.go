package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type itemTrackingRepository struct {
	db *sqlx.DB
}

func NewItemTrackingRepository(db *sqlx.DB) domain.ItemTrackingRepository {
	return &itemTrackingRepository{db: db}
}

func (r *itemTrackingRepository) GetAll(filter domain.ItemTrackingFilter) ([]domain.ItemTracking, error) {
	trackings := make([]domain.ItemTracking, 0)

	query := `
		SELECT
			it.id, it.pr_item_id, it.po_item_id, it.shipment_item_id,
			it.lpb_item_id, it.inventory_id, it.asset_id,
			it.product_id, it.product_code, it.item_name,
			it.category_id, it.quantity_requested, it.quantity_ordered,
			it.quantity_shipped, it.quantity_received, it.quantity_in_stock,
			it.unit, it.current_stage, it.is_complete,
			it.created_at, it.updated_at,
			c.name as category_name
		FROM item_tracking it
		LEFT JOIN master_category c ON it.category_id = c.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.ProductID != nil {
		query += fmt.Sprintf(" AND it.product_id = $%d", argCount)
		args = append(args, *filter.ProductID)
		argCount++
	}

	if filter.CategoryID != nil {
		query += fmt.Sprintf(" AND it.category_id = $%d", argCount)
		args = append(args, *filter.CategoryID)
		argCount++
	}

	if filter.CurrentStage != nil && *filter.CurrentStage != "" {
		query += fmt.Sprintf(" AND it.current_stage = $%d", argCount)
		args = append(args, *filter.CurrentStage)
		argCount++
	}

	if filter.IsComplete != nil {
		query += fmt.Sprintf(" AND it.is_complete = $%d", argCount)
		args = append(args, *filter.IsComplete)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(it.item_name) LIKE $%d OR LOWER(it.product_code) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	query += " ORDER BY it.created_at DESC"

	err := r.db.Select(&trackings, query, args...)
	if err != nil {
		return trackings, fmt.Errorf("failed to get item tracking: %w", err)
	}

	return trackings, nil
}

func (r *itemTrackingRepository) GetByID(id uuid.UUID) (*domain.ItemTracking, error) {
	var tracking domain.ItemTracking
	query := `
		SELECT
			it.id, it.pr_item_id, it.po_item_id, it.shipment_item_id,
			it.lpb_item_id, it.inventory_id, it.asset_id,
			it.product_id, it.product_code, it.item_name,
			it.category_id, it.quantity_requested, it.quantity_ordered,
			it.quantity_shipped, it.quantity_received, it.quantity_in_stock,
			it.unit, it.current_stage, it.is_complete,
			it.created_at, it.updated_at,
			c.name as category_name
		FROM item_tracking it
		LEFT JOIN master_category c ON it.category_id = c.id
		WHERE it.id = $1
	`
	err := r.db.Get(&tracking, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get item tracking by id: %w", err)
	}
	return &tracking, nil
}

func (r *itemTrackingRepository) GetByPRItemID(prItemID uuid.UUID) (*domain.ItemTracking, error) {
	var tracking domain.ItemTracking
	query := `
		SELECT
			it.id, it.pr_item_id, it.po_item_id, it.shipment_item_id,
			it.lpb_item_id, it.inventory_id, it.asset_id,
			it.product_id, it.product_code, it.item_name,
			it.category_id, it.quantity_requested, it.quantity_ordered,
			it.quantity_shipped, it.quantity_received, it.quantity_in_stock,
			it.unit, it.current_stage, it.is_complete,
			it.created_at, it.updated_at,
			c.name as category_name
		FROM item_tracking it
		LEFT JOIN master_category c ON it.category_id = c.id
		WHERE it.pr_item_id = $1
	`
	err := r.db.Get(&tracking, query, prItemID)
	if err != nil {
		return nil, fmt.Errorf("failed to get item tracking by PR item ID: %w", err)
	}
	return &tracking, nil
}

func (r *itemTrackingRepository) GetByProductID(productID uuid.UUID) ([]domain.ItemTracking, error) {
	trackings := make([]domain.ItemTracking, 0)

	query := `
		SELECT
			it.id, it.pr_item_id, it.po_item_id, it.shipment_item_id,
			it.lpb_item_id, it.inventory_id, it.asset_id,
			it.product_id, it.product_code, it.item_name,
			it.category_id, it.quantity_requested, it.quantity_ordered,
			it.quantity_shipped, it.quantity_received, it.quantity_in_stock,
			it.unit, it.current_stage, it.is_complete,
			it.created_at, it.updated_at,
			c.name as category_name
		FROM item_tracking it
		LEFT JOIN master_category c ON it.category_id = c.id
		WHERE it.product_id = $1
		ORDER BY it.created_at DESC
	`
	err := r.db.Select(&trackings, query, productID)
	if err != nil {
		return trackings, fmt.Errorf("failed to get item tracking by product ID: %w", err)
	}
	return trackings, nil
}

func (r *itemTrackingRepository) Create(tracking *domain.ItemTracking) error {
	query := `
		INSERT INTO item_tracking
			(pr_item_id, po_item_id, shipment_item_id, lpb_item_id,
			 inventory_id, asset_id, product_id, product_code, item_name,
			 category_id, quantity_requested, quantity_ordered, quantity_shipped,
			 quantity_received, quantity_in_stock, unit, current_stage, is_complete)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		tracking.PRItemID,
		tracking.POItemID,
		tracking.ShipmentItemID,
		tracking.LPBItemID,
		tracking.InventoryID,
		tracking.AssetID,
		tracking.ProductID,
		tracking.ProductCode,
		tracking.ItemName,
		tracking.CategoryID,
		tracking.QuantityRequested,
		tracking.QuantityOrdered,
		tracking.QuantityShipped,
		tracking.QuantityReceived,
		tracking.QuantityInStock,
		tracking.Unit,
		tracking.CurrentStage,
		tracking.IsComplete,
	).Scan(&tracking.ID, &tracking.CreatedAt, &tracking.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create item tracking: %w", err)
	}
	return nil
}

func (r *itemTrackingRepository) Update(tracking *domain.ItemTracking) error {
	query := `
		UPDATE item_tracking
		SET 
			po_item_id = $1,
			shipment_item_id = $2,
			lpb_item_id = $3,
			inventory_id = $4,
			asset_id = $5,
			quantity_ordered = $6,
			quantity_shipped = $7,
			quantity_received = $8,
			quantity_in_stock = $9,
			current_stage = $10,
			is_complete = $11,
			updated_at = NOW()
		WHERE id = $12
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		tracking.POItemID,
		tracking.ShipmentItemID,
		tracking.LPBItemID,
		tracking.InventoryID,
		tracking.AssetID,
		tracking.QuantityOrdered,
		tracking.QuantityShipped,
		tracking.QuantityReceived,
		tracking.QuantityInStock,
		tracking.CurrentStage,
		tracking.IsComplete,
		tracking.ID,
	).Scan(&tracking.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update item tracking: %w", err)
	}
	return nil
}

func (r *itemTrackingRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM item_tracking WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete item tracking: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("item tracking not found")
	}

	return nil
}
