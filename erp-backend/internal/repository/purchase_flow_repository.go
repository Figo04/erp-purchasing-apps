package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)


type purchaseFlowRepository struct {
	db *sqlx.DB
}

func NewPurchaseFlowRepository(db *sqlx.DB) domain.PurchaseFlowRepository {
	return &purchaseFlowRepository{db: db}
}

func (r *purchaseFlowRepository) GetSummary(filter domain.PurchaseFlowFilter) ([]domain.PurchaseFlowSummary, error) {
	summaries := make([]domain.PurchaseFlowSummary, 0)

	query := `
		SELECT
			pr_id, pr_number, division_id, division_code, division_name,
			processing_type, pr_status, pr_created_at,
			po_id, po_number, po_status, shipment_status, po_created_at,
			shipment_id, shipment_number, shipment_status as shipment_status_field, shipment_created_at,
			lpb_id, lpb_number, lpb_status, payment_status, lpb_created_at,
			days_since_pr, overall_status
		FROM purchase_flow_summary
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.DivisionID != nil {
		query += fmt.Sprintf(" AND division_id = $%d", argCount)
		args = append(args, *filter.DivisionID)
		argCount++
	}

	if filter.ProcessingType != nil && *filter.ProcessingType != "" {
		query += fmt.Sprintf(" AND processing_type = $%d", argCount)
		args = append(args, *filter.ProcessingType)
		argCount++
	}

	if filter.OverallStatus != nil && *filter.OverallStatus != "" {
		query += fmt.Sprintf(" AND overall_status = $%d", argCount)
		args = append(args, *filter.OverallStatus)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND pr_created_at >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND pr_created_at <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(pr_number) LIKE $%d OR LOWER(po_number) LIKE $%d OR LOWER(lpb_number) LIKE $%d)", argCount, argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	query += " ORDER BY pr_created_at DESC LIMIT 500"

	err := r.db.Select(&summaries, query, args...)
	if err != nil {
		return summaries, fmt.Errorf("failed to get purchase flow summary: %w", err)
	}

	return summaries, nil
}

func (r *purchaseFlowRepository) GetByPRID(prID uuid.UUID) (*domain.PurchaseFlowSummary, error) {
	var summary domain.PurchaseFlowSummary
	query := `
		SELECT
			pr_id, pr_number, division_id, division_code, division_name,
			processing_type, pr_status, pr_created_at,
			po_id, po_number, po_status, shipment_status, po_created_at,
			shipment_id, shipment_number, shipment_status as shipment_status_field, shipment_created_at,
			lpb_id, lpb_number, lpb_status, payment_status, lpb_created_at,
			days_since_pr, overall_status
		FROM purchase_flow_summary
		WHERE pr_id = $1
		LIMIT 1
	`
	err := r.db.Get(&summary, query, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase flow by PR ID: %w", err)
	}
	return &summary, nil
}