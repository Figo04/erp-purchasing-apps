package repository

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type documentTrackingRepository struct {
	db *sqlx.DB
}

func NewDocumentTrackingRepository(db *sqlx.DB) domain.DocumentTrackingRepository {
	return &documentTrackingRepository{db: db}
}

func (r *documentTrackingRepository) GetAll(filter domain.DocumentTrackingFilter) ([]domain.DocumentTracking, error) {
	trackings := make([]domain.DocumentTracking, 0)

	query := `
		SELECT
			dt.id, dt.pr_id, dt.po_id, dt.shipment_id, dt.lpb_id,
			dt.document_type, dt.document_number, dt.current_status,
			dt.previous_status, dt.changed_by, dt.changed_at,
			dt.notes, dt.created_at,
			u.full_name as changed_by_name
		FROM document_tracking dt
		LEFT JOIN users u ON dt.changed_by = u.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.PRID != nil {
		query += fmt.Sprintf(" AND dt.pr_id = $%d", argCount)
		args = append(args, *filter.PRID)
		argCount++
	}

	if filter.POID != nil {
		query += fmt.Sprintf(" AND dt.po_id = $%d", argCount)
		args = append(args, *filter.POID)
		argCount++
	}

	if filter.ShipmentID != nil {
		query += fmt.Sprintf(" AND dt.shipment_id = $%d", argCount)
		args = append(args, *filter.ShipmentID)
		argCount++
	}

	if filter.LPBID != nil {
		query += fmt.Sprintf(" AND dt.lpb_id = $%d", argCount)
		args = append(args, *filter.LPBID)
		argCount++
	}

	if filter.DocumentType != nil && *filter.DocumentType != "" {
		query += fmt.Sprintf(" AND dt.document_type = $%d", argCount)
		args = append(args, *filter.DocumentType)
		argCount++
	}

	if filter.CurrentStatus != nil && *filter.CurrentStatus != "" {
		query += fmt.Sprintf(" AND dt.current_status = $%d", argCount)
		args = append(args, *filter.CurrentStatus)
		argCount++
	}

	if filter.ChangedBy != nil {
		query += fmt.Sprintf(" AND dt.changed_by = $%d", argCount)
		args = append(args, *filter.ChangedBy)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND dt.changed_at >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND dt.changed_at <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	query += " ORDER BY dt.changed_at DESC"

	err := r.db.Select(&trackings, query, args...)
	if err != nil {
		return trackings, fmt.Errorf("failed to get document tracking: %w", err)
	}

	return trackings, nil
}

func (r *documentTrackingRepository) GetByID(id uuid.UUID) (*domain.DocumentTracking, error) {
	var tracking domain.DocumentTracking
	query := `
		SELECT
			dt.id, dt.pr_id, dt.po_id, dt.shipment_id, dt.lpb_id,
			dt.document_type, dt.document_number, dt.current_status,
			dt.previous_status, dt.changed_by, dt.changed_at,
			dt.notes, dt.created_at,
			u.full_name as changed_by_name
		FROM document_tracking dt
		LEFT JOIN users u ON dt.changed_by = u.id
		WHERE dt.id = $1
	`
	err := r.db.Get(&tracking, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get document tracking by id: %w", err)
	}
	return &tracking, nil
}

func (r *documentTrackingRepository) GetByPRID(prID uuid.UUID) ([]domain.DocumentTracking, error) {
	trackings := make([]domain.DocumentTracking, 0)
	
	query := `
		SELECT
			dt.id, dt.pr_id, dt.po_id, dt.shipment_id, dt.lpb_id,
			dt.document_type, dt.document_number, dt.current_status,
			dt.previous_status, dt.changed_by, dt.changed_at,
			dt.notes, dt.created_at,
			u.full_name as changed_by_name
		FROM document_tracking dt
		LEFT JOIN users u ON dt.changed_by = u.id
		WHERE dt.pr_id = $1 OR 
			dt.po_id IN (SELECT po_id FROM po_pr_mapping WHERE pr_id = $1) OR
			dt.shipment_id IN (SELECT s.id FROM shipment s 
							   JOIN po_pr_mapping ppm ON s.po_id = ppm.po_id 
							   WHERE ppm.pr_id = $1) OR
			dt.lpb_id IN (SELECT l.id FROM lpb l 
						  JOIN po_pr_mapping ppm ON l.po_id = ppm.po_id 
						  WHERE ppm.pr_id = $1)
		ORDER BY dt.changed_at ASC
	`
	err := r.db.Select(&trackings, query, prID)
	if err != nil {
		return trackings, fmt.Errorf("failed to get document tracking by PR ID: %w", err)
	}
	return trackings, nil
}

func (r *documentTrackingRepository) GetByPOID(poID uuid.UUID) ([]domain.DocumentTracking, error) {

	trackings := make([]domain.DocumentTracking, 0)
	
	query := `
		SELECT
			dt.id, dt.pr_id, dt.po_id, dt.shipment_id, dt.lpb_id,
			dt.document_type, dt.document_number, dt.current_status,
			dt.previous_status, dt.changed_by, dt.changed_at,
			dt.notes, dt.created_at,
			u.full_name as changed_by_name
		FROM document_tracking dt
		LEFT JOIN users u ON dt.changed_by = u.id
		WHERE dt.po_id = $1 OR 
			dt.shipment_id IN (SELECT id FROM shipment WHERE po_id = $1) OR
			dt.lpb_id IN (SELECT id FROM lpb WHERE po_id = $1)
		ORDER BY dt.changed_at ASC
	`
	err := r.db.Select(&trackings, query, poID)
	if err != nil {
		return trackings, fmt.Errorf("failed to get document tracking by PO ID: %w", err)
	}
	return trackings, nil
}

func (r *documentTrackingRepository) GetTimeLine(prID uuid.UUID) ([]domain.TrackingTimeline, error) {

	timeline := make([]domain.TrackingTimeline, 0)
	
	query := `SELECT * FROM get_tracking_timeline($1)`
	err := r.db.Select(&timeline, query, prID)
	if err != nil {
		return timeline, fmt.Errorf("failed to get tracking timeline: %w", err)
	}
	return timeline, nil
}

func (r *documentTrackingRepository) Create(tracking *domain.DocumentTracking) error {
	query := `
		INSERT INTO document_tracking
			(pr_id, po_id, shipment_id, lpb_id, document_type,
			 document_number, current_status, previous_status,
			 changed_by, changed_at, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		tracking.PRID,
		tracking.POID,
		tracking.ShipmentID,
		tracking.LPBID,
		tracking.DocumentType,
		tracking.DocumentNumber,
		tracking.CurrentStatus,
		tracking.PreviousStatus,
		tracking.ChangedBy,
		tracking.ChangedAt,
		tracking.Notes,
	).Scan(&tracking.ID, &tracking.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create document tracking: %w", err)
	}
	return nil
}

func (r *documentTrackingRepository) Delete(id uuid.UUID) error {	
	query := `DELETE FROM document_tracking WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document tracking: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("document tracking not found")
	}

	return nil
}