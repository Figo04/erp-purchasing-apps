package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type lpbRepository struct {
	db *sqlx.DB
}

func NewLPBRepository(db *sqlx.DB) domain.LPBRepository {
	return &lpbRepository{db: db}
}

func (r *lpbRepository) GetAll(filter domain.LPBFilter) ([]domain.LPB, error) {
	var lpbs []domain.LPB
	query := `
        SELECT
            l.id, l.lpb_number, l.po_id, l.shipment_id, l.receipt_date,
            l.received_by, l.status, l.notes, l.created_at, l.updated_at,
            l.invoice_number, l.invoice_amount,  
            l.payment_status, l.payment_id,
            l.beacukai_doc, l.beacukai_tgl, l.beacukai_no, l.beacukai_no_aju,
            po.po_number, po.supplier_id,
            s.supplier_code, s.name as supplier_name,
            sh.shipment_number,
            u.full_name as received_by_name
        FROM lpb l
        LEFT JOIN purchase_order po ON l.po_id = po.id
        LEFT JOIN suppliers s ON po.supplier_id = s.id
        LEFT JOIN shipment sh ON l.shipment_id = sh.id
        LEFT JOIN users u ON l.received_by = u.id
        WHERE 1=1
    `

	args := []interface{}{}
	argCount := 1

	if filter.POID != nil {
		query += fmt.Sprintf(" AND l.po_id = $%d", argCount)
		args = append(args, *filter.POID)
		argCount++
	}

	if filter.SupplierID != nil {
		query += fmt.Sprintf(" AND po.supplier_id = $%d", argCount)
		args = append(args, *filter.SupplierID)
		argCount++
	}

	if filter.ReceivedBy != nil {
		query += fmt.Sprintf(" AND l.received_by = $%d", argCount)
		args = append(args, *filter.ReceivedBy)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND l.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND LOWER(l.lpb_number) LIKE $%d", argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND l.receipt_date >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND l.receipt_date <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	if filter.BeacukaiNo != nil && *filter.BeacukaiNo != "" {
		query += fmt.Sprintf(" AND l.beacukai_no ILIKE $%d", argCount)
		args = append(args, "%"+*filter.BeacukaiNo+"%")
		argCount++
	}

	if filter.BeacukaiNoAju != nil && *filter.BeacukaiNoAju != "" {
		query += fmt.Sprintf(" AND l.beacukai_no_aju ILIKE $%d", argCount)
		args = append(args, "%"+*filter.BeacukaiNoAju+"%")
		argCount++
	}

	if filter.BeacukaiFrom != nil {
		query += fmt.Sprintf(" AND l.beacukai_tgl >= $%d", argCount)
		args = append(args, *filter.BeacukaiFrom)
		argCount++
	}

	if filter.BeacukaiTo != nil {
		query += fmt.Sprintf(" AND l.beacukai_tgl <= $%d", argCount)
		args = append(args, *filter.BeacukaiTo)
		argCount++
	}

	query += " ORDER BY l.created_at DESC"

	err := r.db.Select(&lpbs, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPBs: %w", err)
	}

	return lpbs, nil
}

func (r *lpbRepository) GetByID(id uuid.UUID) (*domain.LPB, error) {
	var lpb domain.LPB
	query := `
		SELECT
			l.id, l.lpb_number, l.po_id, l.shipment_id, l.receipt_date,
			l.received_by, l.status, l.notes, l.created_at, l.updated_at,
			l.invoice_number, l.invoice_amount,     
			l.payment_status, l.payment_id,
			l.beacukai_doc, l.beacukai_tgl, l.beacukai_no, l.beacukai_no_aju,
			po.po_number, po.supplier_id,
			s.supplier_code, s.name as supplier_name,
			sh.shipment_number,
			u.full_name as received_by_name
		FROM lpb l
		LEFT JOIN purchase_order po ON l.po_id = po.id
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN shipment sh ON l.shipment_id = sh.id
		LEFT JOIN users u ON l.received_by = u.id
		WHERE l.id = $1
	`
	err := r.db.Get(&lpb, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPB by id: %w", err)
	}
	return &lpb, nil
}

func (r *lpbRepository) GetByLPBNumber(lpbNumber string) (*domain.LPB, error) {
	var lpb domain.LPB
	query := `
		SELECT
			l.id, l.lpb_number, l.po_id, l.shipment_id, l.receipt_date,
			l.received_by, l.status, l.notes, l.created_at, l.updated_at,
			l.invoice_number, l.invoice_amount,     
			l.payment_status, l.payment_id,
			l.beacukai_doc, l.beacukai_tgl, l.beacukai_no, l.beacukai_no_aju,
			po.po_number, po.supplier_id,
			s.supplier_code, s.name as supplier_name,
			sh.shipment_number,
			u.full_name as received_by_name
		FROM lpb l
		LEFT JOIN purchase_order po ON l.po_id = po.id
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN shipment sh ON l.shipment_id = sh.id
		LEFT JOIN users u ON l.received_by = u.id
		WHERE l.lpb_number = $1
	`
	err := r.db.Get(&lpb, query, lpbNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPB by number: %w", err)
	}
	return &lpb, nil
}

func (r *lpbRepository) GetByPOID(poID uuid.UUID) ([]domain.LPB, error) {
	var lpbs []domain.LPB
	query := `
		SELECT
			l.id, l.lpb_number, l.po_id, l.shipment_id, l.receipt_date,
			l.received_by, l.status, l.notes, l.created_at, l.updated_at,
			l.invoice_number, l.invoice_amount,    
			l.payment_status, l.payment_id,
			l.beacukai_doc, l.beacukai_tgl, l.beacukai_no, l.beacukai_no_aju,
			po.po_number, po.supplier_id,
			s.supplier_code, s.name as supplier_name,
			sh.shipment_number,
			u.full_name as received_by_name
		FROM lpb l
		LEFT JOIN purchase_order po ON l.po_id = po.id
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN shipment sh ON l.shipment_id = sh.id
		LEFT JOIN users u ON l.received_by = u.id
		WHERE l.po_id = $1
		ORDER BY l.created_at DESC
	`
	err := r.db.Select(&lpbs, query, poID)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPBs by PO ID: %w", err)
	}
	return lpbs, nil
}

func (r *lpbRepository) GetByShipmentID(shipmentID uuid.UUID) (*domain.LPB, error) {
	var lpb domain.LPB
	query := `
		SELECT
			l.id, l.lpb_number, l.po_id, l.shipment_id, l.receipt_date,
			l.received_by, l.status, l.notes, l.created_at, l.updated_at,
			l.invoice_number, l.invoice_amount,     
			l.payment_status, l.payment_id,
			l.beacukai_doc, l.beacukai_tgl, l.beacukai_no, l.beacukai_no_aju,
			po.po_number, po.supplier_id,
			s.supplier_code, s.name as supplier_name,
			sh.shipment_number,
			u.full_name as received_by_name
		FROM lpb l
		LEFT JOIN purchase_order po ON l.po_id = po.id
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN shipment sh ON l.shipment_id = sh.id
		LEFT JOIN users u ON l.received_by = u.id
		WHERE l.shipment_id = $1
	`
	err := r.db.Get(&lpb, query, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPB by shipment ID: %w", err)
	}
	return &lpb, nil
}

func (r *lpbRepository) Create(lpb *domain.LPB) error {
	query := `
		INSERT INTO lpb
            (lpb_number, po_id, shipment_id, receipt_date, received_by, 
             status, notes, invoice_number, invoice_amount, payment_status,
             beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
        RETURNING id, created_at, updated_at, 
                  invoice_number, invoice_amount, payment_status,
                  beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju
	`

	err := r.db.QueryRow(
		query,
		lpb.LPBNumber,
		lpb.POID,
		lpb.ShipmentID,
		lpb.ReceiptDate,
		lpb.ReceivedBy,
		lpb.Status,
		lpb.Notes,
		lpb.InvoiceNumber,
		lpb.InvoiceAmount,
		lpb.PaymentStatus,
		lpb.BeacukaiDoc,
		lpb.BeacukaiTgl,
		lpb.BeacukaiNo,
		lpb.BeacukaiNoAju,
	).Scan(
		&lpb.ID,
		&lpb.CreatedAt,
		&lpb.UpdatedAt,
		&lpb.InvoiceNumber,
		&lpb.InvoiceAmount,
		&lpb.PaymentStatus,
		&lpb.BeacukaiDoc,
		&lpb.BeacukaiTgl,
		&lpb.BeacukaiNo,
		&lpb.BeacukaiNoAju,
	)

	if err != nil {
		return fmt.Errorf("failed to create LPB: %w", err)
	}
	return nil
}

func (r *lpbRepository) Update(lpb *domain.LPB) error {
	query := `
        UPDATE lpb
        SET 
            notes = $1,
            invoice_number = $2,    
            invoice_amount = $3,
            beacukai_doc = $4,
            beacukai_tgl = $5,
            beacukai_no = $6,
            beacukai_no_aju = $7,
            updated_at = NOW()
        WHERE id = $8 AND status = 'draft'
        RETURNING updated_at, invoice_number, invoice_amount,
                  beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju
    `

	err := r.db.QueryRow(
		query,
		lpb.Notes,
		lpb.InvoiceNumber,
		lpb.InvoiceAmount,
		lpb.BeacukaiDoc,
		lpb.BeacukaiTgl,
		lpb.BeacukaiNo,
		lpb.BeacukaiNoAju,
		lpb.ID,
	).Scan(
		&lpb.UpdatedAt,
		&lpb.InvoiceNumber,
		&lpb.InvoiceAmount,
		&lpb.BeacukaiDoc,
		&lpb.BeacukaiTgl,
		&lpb.BeacukaiNo,
		&lpb.BeacukaiNoAju,
	)

	if err != nil {
		return fmt.Errorf("failed to update LPB: %w", err)
	}
	return nil
}

func (r *lpbRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM lpb WHERE id = $1 AND status = 'draft'`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete LPB: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("LPB not found or cannot be deleted")
	}

	return nil
}

func (r *lpbRepository) UpdateStatus(id uuid.UUID, status string) error {
	query := `
		UPDATE lpb
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update LPB status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("LPB not found")
	}

	return nil
}

func (r *lpbRepository) GetItemsByLPBID(lpbID uuid.UUID) ([]domain.LPBItem, error) {
	var items []domain.LPBItem
	query := `
		SELECT
			li.id, li.lpb_id, li.po_item_id, li.item_name,
			li.quantity_ordered, li.quantity_received, li.unit, li.notes,
			li.created_at,
			li.beacukai_doc, li.beacukai_tgl, li.beacukai_no, li.beacukai_no_aju,
			poi.product_id,
			p.product_code,
			p.category_id,
			c.name as category_name
		FROM lpb_item li
		LEFT JOIN purchase_order_item poi ON li.po_item_id = poi.id
		LEFT JOIN master_product p ON poi.product_id = p.id
		LEFT JOIN master_category c ON p.category_id = c.id
		WHERE li.lpb_id = $1
		ORDER BY li.created_at ASC
	`
	err := r.db.Select(&items, query, lpbID)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPB items: %w", err)
	}
	return items, nil
}

func (r *lpbRepository) CreateItem(item *domain.LPBItem) error {
	query := `
		INSERT INTO lpb_item
			(lpb_id, po_item_id, item_name, quantity_ordered, quantity_received, unit, notes,
			 beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		item.LPBID,
		item.POItemID,
		item.ItemName,
		item.QuantityOrdered,
		item.QuantityReceived,
		item.Unit,
		item.Notes,
		item.BeacukaiDoc,
		item.BeacukaiTgl,
		item.BeacukaiNo,
		item.BeacukaiNoAju,
	).Scan(&item.ID, &item.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create LPB item: %w", err)
	}
	return nil
}

func (r *lpbRepository) DeleteItemsByLPBID(lpbID uuid.UUID) error {
	query := `DELETE FROM lpb_item WHERE lpb_id = $1`
	_, err := r.db.Exec(query, lpbID)
	if err != nil {
		return fmt.Errorf("failed to delete LPB items: %w", err)
	}
	return nil
}

func (r *lpbRepository) GetLastLPBNumber(year int, month int) (string, error) {
	var lpbNumber string
	query := `
		SELECT lpb_number
		FROM lpb
		WHERE lpb_number LIKE $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	pattern := fmt.Sprintf("LPB-%d%02d-%%", year, month)
	err := r.db.Get(&lpbNumber, query, pattern)
	if err != nil {
		return "", nil
	}
	return lpbNumber, nil
}

func (r *lpbRepository) GetTotalReceivedByPOItemID(poItemID uuid.UUID) (int, error) {
	var total int
	query := `
		SELECT COALESCE(SUM(quantity_received), 0)
		FROM lpb_item
		WHERE po_item_id = $1
	`
	err := r.db.Get(&total, query, poItemID)
	if err != nil {
		return 0, fmt.Errorf("failed to get total received: %w", err)
	}
	return total, nil
}

func (r *lpbRepository) UpdatePaymentStatus(lpbID uuid.UUID, paymentStatus string, paymentID *uuid.UUID) error {
	query := `
		UPDATE lpb
		SET 
			payment_status = $1,
			payment_id = $2,
			updated_at = NOW()
		WHERE id = $3
	`
	result, err := r.db.Exec(query, paymentStatus, paymentID, lpbID)
	if err != nil {
		return fmt.Errorf("failed to update LPB payment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("LPB not found")
	}

	return nil
}

func (r *lpbRepository) SearchByBeacukai(beacukaiNo *string, beacukaiAju *string, fromDate *time.Time, toDate *time.Time) ([]domain.LPB, error) {
	var lpbs []domain.LPB

	query := `
		SELECT
			l.id, l.lpb_number, l.po_id, l.shipment_id, l.receipt_date,
			l.received_by, l.status, l.notes, l.created_at, l.updated_at,
			l.invoice_number, l.invoice_amount,
			l.payment_status, l.payment_id,
			l.beacukai_doc, l.beacukai_tgl, l.beacukai_no, l.beacukai_no_aju,
			po.po_number, po.supplier_id,
			s.supplier_code, s.name as supplier_name,
			sh.shipment_number,
			u.full_name as received_by_name
		FROM lpb l
		LEFT JOIN purchase_order po ON l.po_id = po.id
		LEFT JOIN suppliers s ON po.supplier_id = s.id
		LEFT JOIN shipment sh ON l.shipment_id = sh.id
		LEFT JOIN users u ON l.received_by = u.id
		WHERE l.beacukai_no IS NOT NULL
	`

	args := []interface{}{}
	argCount := 1

	if beacukaiNo != nil && *beacukaiNo != "" {
		query += fmt.Sprintf(" AND l.beacukai_no ILIKE $%d", argCount)
		args = append(args, "%"+*beacukaiNo+"%")
		argCount++
	}

	if beacukaiAju != nil && *beacukaiAju != "" {
		query += fmt.Sprintf(" AND l.beacukai_no_aju ILIKE $%d", argCount)
		args = append(args, "%"+*beacukaiAju+"%")
		argCount++
	}

	if fromDate != nil {
		query += fmt.Sprintf(" AND l.beacukai_tgl >= $%d", argCount)
		args = append(args, *fromDate)
		argCount++
	}

	if toDate != nil {
		query += fmt.Sprintf(" AND l.beacukai_tgl <= $%d", argCount)
		args = append(args, *toDate)
		argCount++
	}

	query += " ORDER BY l.beacukai_tgl DESC NULLS LAST, l.created_at DESC"

	err := r.db.Select(&lpbs, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to search LPB by beacukai: %w", err)
	}

	return lpbs, nil
}