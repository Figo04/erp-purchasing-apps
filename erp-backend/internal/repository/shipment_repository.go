package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type shipmentRepository struct {
	db *sqlx.DB
}

func NewShipmentRepository(db *sqlx.DB) domain.ShipmentRepository {
	return &shipmentRepository{db: db}
}

// ============================================
// SHIPMENT METHODS
// ============================================

func (r *shipmentRepository) GetAll(filter domain.ShipmentFilter) ([]domain.Shipment, error) {
	var shipments []domain.Shipment

	query := `
		SELECT
			s.id, s.shipment_number, s.po_id, s.supplier_id,
			s.delivery_note_number, s.shipment_date, s.qr_code_data,
			s.status, s.notes, s.created_at, s.updated_at,
			s.invoice_number, s.invoice_amount,
			s.beacukai_doc, s.beacukai_tgl, s.beacukai_no, s.beacukai_no_aju,
			po.po_number,
			sup.name as supplier_name
		FROM shipment s
		LEFT JOIN purchase_order po ON s.po_id = po.id
		LEFT JOIN suppliers sup ON s.supplier_id = sup.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.POID != nil {
		query += fmt.Sprintf(" AND s.po_id = $%d", argCount)
		args = append(args, *filter.POID)
		argCount++
	}

	if filter.SupplierID != nil {
		query += fmt.Sprintf(" AND s.supplier_id = $%d", argCount)
		args = append(args, *filter.SupplierID)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND s.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(s.shipment_number) LIKE $%d OR LOWER(s.delivery_note_number) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND s.shipment_date >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND s.shipment_date <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	if filter.BeacukaiNo != nil && *filter.BeacukaiNo != "" {
		query += fmt.Sprintf(" AND s.beacukai_no ILIKE $%d", argCount)
		args = append(args, "%"+*filter.BeacukaiNo+"%")
		argCount++
	}

	if filter.BeacukaiNoAju != nil && *filter.BeacukaiNoAju != "" {
		query += fmt.Sprintf(" AND s.beacukai_no_aju ILIKE $%d", argCount)
		args = append(args, "%"+*filter.BeacukaiNoAju+"%")
		argCount++
	}

	query += " ORDER BY s.created_at DESC"

	err := r.db.Select(&shipments, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipments: %w", err)
	}

	return shipments, nil
}

func (r *shipmentRepository) GetByID(id uuid.UUID) (*domain.Shipment, error) {
	var shipment domain.Shipment
	query := `
		SELECT
			s.id, s.shipment_number, s.po_id, s.supplier_id,
			s.delivery_note_number, s.shipment_date, s.qr_code_data,
			s.status, s.notes, s.created_at, s.updated_at,
			s.invoice_number, s.invoice_amount,
			s.beacukai_doc, s.beacukai_tgl, s.beacukai_no, s.beacukai_no_aju,
			po.po_number,
			sup.name as supplier_name
		FROM shipment s
		LEFT JOIN purchase_order po ON s.po_id = po.id
		LEFT JOIN suppliers sup ON s.supplier_id = sup.id
		WHERE s.id = $1
	`
	err := r.db.Get(&shipment, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment by id: %w", err)
	}
	return &shipment, nil
}

func (r *shipmentRepository) GetByShipmentNumber(shipmentNumber string) (*domain.Shipment, error) {
	var shipment domain.Shipment
	query := `
		SELECT
			s.id, s.shipment_number, s.po_id, s.supplier_id,
			s.delivery_note_number, s.shipment_date, s.qr_code_data,
			s.status, s.notes, s.created_at, s.updated_at,
			s.invoice_number, s.invoice_amount,
			s.beacukai_doc, s.beacukai_tgl, s.beacukai_no, s.beacukai_no_aju,
			po.po_number,
			sup.name as supplier_name
		FROM shipment s
		LEFT JOIN purchase_order po ON s.po_id = po.id
		LEFT JOIN suppliers sup ON s.supplier_id = sup.id
		WHERE s.shipment_number = $1
	`
	err := r.db.Get(&shipment, query, shipmentNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment by number: %w", err)
	}
	return &shipment, nil
}

func (r *shipmentRepository) GetByQRCode(qrCodeData string) (*domain.Shipment, error) {
	var shipment domain.Shipment
	query := `
		SELECT
			s.id, s.shipment_number, s.po_id, s.supplier_id,
			s.delivery_note_number, s.shipment_date, s.qr_code_data,
			s.status, s.notes, s.created_at, s.updated_at,
			s.invoice_number, s.invoice_amount,
			s.beacukai_doc, s.beacukai_tgl, s.beacukai_no, s.beacukai_no_aju,
			po.po_number,
			sup.name as supplier_name
		FROM shipment s
		LEFT JOIN purchase_order po ON s.po_id = po.id
		LEFT JOIN suppliers sup ON s.supplier_id = sup.id
		WHERE s.qr_code_data = $1
	`
	err := r.db.Get(&shipment, query, qrCodeData)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment by QR code: %w", err)
	}
	return &shipment, nil
}

func (r *shipmentRepository) GetByPOID(poID uuid.UUID) ([]domain.Shipment, error) {
	var shipments []domain.Shipment
	query := `
		SELECT
			s.id, s.shipment_number, s.po_id, s.supplier_id,
			s.delivery_note_number, s.shipment_date, s.qr_code_data,
			s.status, s.notes, s.created_at, s.updated_at,
			s.invoice_number, s.invoice_amount,
			s.beacukai_doc, s.beacukai_tgl, s.beacukai_no, s.beacukai_no_aju,
			po.po_number,
			sup.name as supplier_name
		FROM shipment s
		LEFT JOIN purchase_order po ON s.po_id = po.id
		LEFT JOIN suppliers sup ON s.supplier_id = sup.id
		WHERE s.po_id = $1
		ORDER BY s.created_at DESC
	`
	err := r.db.Select(&shipments, query, poID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipments by PO ID: %w", err)
	}
	return shipments, nil
}

// ✅ FIX BUG #1: Hapus prefix 's.' yang salah di query INSERT
func (r *shipmentRepository) Create(shipment *domain.Shipment) error {
	query := `
		INSERT INTO shipment
			(shipment_number, po_id, supplier_id, delivery_note_number,
			 shipment_date, qr_code_data, status, notes, 
			 invoice_number, invoice_amount,
			 beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		shipment.ShipmentNumber,
		shipment.POID,
		shipment.SupplierID,
		shipment.DeliveryNoteNumber,
		shipment.ShipmentDate,
		shipment.QRCodeData,
		shipment.Status,
		shipment.Notes,
		shipment.InvoiceNumber,
		shipment.InvoiceAmount,
		shipment.BeacukaiDoc,
		shipment.BeacukaiTgl,
		shipment.BeacukaiNo,
		shipment.BeacukaiNoAju,
	).Scan(&shipment.ID, &shipment.CreatedAt, &shipment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create shipment: %w", err)
	}
	return nil
}

func (r *shipmentRepository) Update(shipment *domain.Shipment) error {
	query := `
		UPDATE shipment
		SET
			delivery_note_number = $1,
			shipment_date = $2,
			notes = $3,
			invoice_number = $4,
			invoice_amount = $5,
			beacukai_doc = $6,
			beacukai_tgl = $7,
			beacukai_no = $8,
			beacukai_no_aju = $9,
			updated_at = NOW()
		WHERE id = $10 AND status = 'pending'
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		shipment.DeliveryNoteNumber,
		shipment.ShipmentDate,
		shipment.Notes,
		shipment.InvoiceNumber,
		shipment.InvoiceAmount,
		shipment.BeacukaiDoc,
		shipment.BeacukaiTgl,
		shipment.BeacukaiNo,
		shipment.BeacukaiNoAju,
		shipment.ID,
	).Scan(&shipment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update shipment: %w", err)
	}
	return nil
}

func (r *shipmentRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM shipment WHERE id = $1 AND status = 'pending'`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete shipment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("shipment not found or cannot be deleted")
	}

	return nil
}

func (r *shipmentRepository) UpdateStatus(id uuid.UUID, status string) error {
	query := `
		UPDATE shipment
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update shipment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("shipment not found")
	}

	return nil
}

// ============================================
// SHIPMENT ITEMS METHODS
// ============================================

func (r *shipmentRepository) GetItemsByShipmentID(shipmentID uuid.UUID) ([]domain.ShipmentItem, error) {
	var items []domain.ShipmentItem
	query := `
		SELECT
			si.id, si.shipment_id, si.po_item_id, si.item_name,
			poi.quantity as quantity_ordered,  
			si.quantity_shipped, si.unit,
			poi.unit_price,
			(si.quantity_shipped * poi.unit_price) as subtotal,
			si.notes, si.created_at,
			poi.product_id,
			p.product_code, p.category_id,
			c.name as category_name
		FROM shipment_item si
		LEFT JOIN purchase_order_item poi ON si.po_item_id = poi.id
		LEFT JOIN master_product p ON poi.product_id = p.id
		LEFT JOIN master_category c ON p.category_id = c.id
		WHERE si.shipment_id = $1
		ORDER BY si.created_at ASC
	`
	err := r.db.Select(&items, query, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shipment items: %w", err)
	}
	return items, nil
}

func (r *shipmentRepository) CreateItem(item *domain.ShipmentItem) error {
	query := `
		INSERT INTO shipment_item
			(shipment_id, po_item_id, item_name, quantity_shipped, unit, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		item.ShipmentID,
		item.POItemID,
		item.ItemName,
		item.QuantityShipped,
		item.Unit,
		item.Notes,
	).Scan(&item.ID, &item.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create shipment item: %w", err)
	}
	return nil
}

func (r *shipmentRepository) DeleteItemsByShipmentID(shipmentID uuid.UUID) error {
	query := `DELETE FROM shipment_item WHERE shipment_id = $1`
	_, err := r.db.Exec(query, shipmentID)
	if err != nil {
		return fmt.Errorf("failed to delete shipment items: %w", err)
	}
	return nil
}

// ============================================
// SHIPMENT NUMBER GENERATION
// ============================================

func (r *shipmentRepository) GetLastShipmentNumber(year int) (string, error) {
	var shipmentNumber string
	query := `
		SELECT shipment_number
		FROM shipment
		WHERE shipment_number LIKE $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	pattern := fmt.Sprintf("SHP-%d-%%", year)
	err := r.db.Get(&shipmentNumber, query, pattern)
	if err != nil {
		return "", nil
	}
	return shipmentNumber, nil
}

// ============================================
// HELPER: Check Shipped Quantity
// ============================================

func (r *shipmentRepository) GetShippedQuantityByPOItem(poItemID uuid.UUID) (int, error) {
	var totalShipped int
	query := `
		SELECT COALESCE(SUM(quantity_shipped), 0)
		FROM shipment_item
		WHERE po_item_id = $1
	`
	err := r.db.Get(&totalShipped, query, poItemID)
	if err != nil {
		return 0, fmt.Errorf("failed to get shipped quantity: %w", err)
	}
	return totalShipped, nil
}

// Update QR Code
func (r *shipmentRepository) UpdateQRCode(id uuid.UUID, qrCodeData string) error {
	query := `UPDATE shipment SET qr_code_data = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(query, qrCodeData, id)
	if err != nil {
		return fmt.Errorf("failed to update QR code: %w", err)
	}
	return nil
}
