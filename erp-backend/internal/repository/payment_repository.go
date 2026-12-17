package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type paymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) domain.PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) GetAll(filter domain.PaymentFilter) ([]domain.Payment, error) {
	payments := make([]domain.Payment, 0)

	query := `
		SELECT
			p.id, p.payment_number, p.supplier_id, p.amount,
			p.due_date, p.payment_date, p.status, p.method,
			p.reference_number, p.paid_by, p.verified_by, p.verified_at,
			p.notes, p.created_at, p.updated_at,
			s.name as supplier_name,
			u1.full_name as paid_by_name,
			u2.full_name as verified_by_name
		FROM payment p
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN users u1 ON p.paid_by = u1.id
		LEFT JOIN users u2 ON p.verified_by = u2.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.SupplierID != nil {
		query += fmt.Sprintf(" AND p.supplier_id = $%d", argCount)
		args = append(args, *filter.SupplierID)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND p.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.PaidBy != nil {
		query += fmt.Sprintf(" AND p.paid_by = $%d", argCount)
		args = append(args, *filter.PaidBy)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(p.payment_number) LIKE $%d OR LOWER(p.reference_number) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND p.payment_date >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND p.payment_date <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	query += " ORDER BY p.created_at DESC"

	err := r.db.Select(&payments, query, args...)
	if err != nil {
		return payments, fmt.Errorf("failed to get payments: %w", err)
	}

	return payments, nil
}

func (r *paymentRepository) GetByID(id uuid.UUID) (*domain.Payment, error) {
	var payment domain.Payment
	query := `
		SELECT
			p.id, p.payment_number, p.supplier_id, p.amount,
			p.due_date, p.payment_date, p.status, p.method,
			p.reference_number, p.paid_by, p.verified_by, p.verified_at,
			p.notes, p.created_at, p.updated_at,
			s.name as supplier_name,
			u1.full_name as paid_by_name,
			u2.full_name as verified_by_name
		FROM payment p
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN users u1 ON p.paid_by = u1.id
		LEFT JOIN users u2 ON p.verified_by = u2.id
		WHERE p.id = $1
	`
	err := r.db.Get(&payment, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment by id: %w", err)
	}
	return &payment, nil
}

func (r *paymentRepository) GetByPaymentNumber(paymentNumber string) (*domain.Payment, error) {
	var payment domain.Payment
	query := `
		SELECT
			p.id, p.payment_number, p.supplier_id, p.amount,
			p.due_date, p.payment_date, p.status, p.method,
			p.reference_number, p.paid_by, p.verified_by, p.verified_at,
			p.notes, p.created_at, p.updated_at,
			s.name as supplier_name,
			u1.full_name as paid_by_name,
			u2.full_name as verified_by_name
		FROM payment p
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN users u1 ON p.paid_by = u1.id
		LEFT JOIN users u2 ON p.verified_by = u2.id
		WHERE p.payment_number = $1
	`
	err := r.db.Get(&payment, query, paymentNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment by number: %w", err)
	}
	return &payment, nil
}

func (r *paymentRepository) Create(payment *domain.Payment) error {
	query := `
		INSERT INTO payment
			(payment_number, supplier_id, amount, due_date, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		payment.PaymentNumber,
		payment.SupplierID,
		payment.Amount,
		payment.DueDate,
		payment.Status,
		payment.Notes,
	).Scan(&payment.ID, &payment.CreatedAt, &payment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}
	return nil
}

func (r *paymentRepository) Update(payment *domain.Payment) error {
	query := `
		UPDATE payment
		SET 
			due_date = $1,
			method = $2,
			reference_number = $3,
			notes = $4,
			updated_at = NOW()
		WHERE id = $5 AND status = 'pending'
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		payment.DueDate,
		payment.Method,
		payment.ReferenceNumber,
		payment.Notes,
		payment.ID,
	).Scan(&payment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}
	return nil
}

func (r *paymentRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM payment WHERE id = $1 AND status = 'pending'`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete payment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment not found or cannot be deleted")
	}

	return nil
}

func (r *paymentRepository) UpdateStatus(id uuid.UUID, status string, paidBy, verifiedBy *uuid.UUID) error {
	query := `
		UPDATE payment
		SET 
			status = $1,
			paid_by = COALESCE($2, paid_by),
			verified_by = COALESCE($3, verified_by),
			verified_at = CASE WHEN $3 IS NOT NULL THEN NOW() ELSE verified_at END,
			updated_at = NOW()
		WHERE id = $4
	`

	result, err := r.db.Exec(query, status, paidBy, verifiedBy, id)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment not found")
	}

	return nil
}

func (r *paymentRepository) CreatePaymentLPBMapping(mapping *domain.PaymentLPBMapping) error {
	query := `
		INSERT INTO payment_lpb_mapping (payment_id, lpb_id)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(query, mapping.PaymentID, mapping.LPBID).Scan(&mapping.ID, &mapping.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create payment-LPB mapping: %w", err)
	}
	return nil
}

func (r *paymentRepository) GetLPBsByPaymentID(paymentID uuid.UUID) ([]domain.LPBPaymentInfo, error) {
	lpbs := make([]domain.LPBPaymentInfo, 0)

	query := `
		SELECT
			l.id as lpb_id,
			l.lpb_number,
			COALESCE(l.invoice_number, '') as invoice_number,
			COALESCE(l.invoice_amount, 0) as amount
		FROM payment_lpb_mapping plm
		JOIN lpb l ON plm.lpb_id = l.id
		WHERE plm.payment_id = $1
		ORDER BY l.created_at ASC
	`
	err := r.db.Select(&lpbs, query, paymentID)
	if err != nil {
		return lpbs, fmt.Errorf("failed to get LPBs by payment ID: %w", err)
	}
	return lpbs, nil
}

func (r *paymentRepository) GetPaymentByLPBID(lpbID uuid.UUID) (*domain.Payment, error) {
	var payment domain.Payment
	query := `
		SELECT
			p.id, p.payment_number, p.supplier_id, p.amount,
			p.due_date, p.payment_date, p.status, p.method,
			p.reference_number, p.paid_by, p.verified_by, p.verified_at,
			p.notes, p.created_at, p.updated_at,
			s.name as supplier_name
		FROM payment_lpb_mapping plm
		JOIN payment p ON plm.payment_id = p.id
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		WHERE plm.lpb_id = $1
	`
	err := r.db.Get(&payment, query, lpbID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment by LPB ID: %w", err)
	}
	return &payment, nil
}

func (r *paymentRepository) GetLastPaymentNumber(year int, month int) (string, error) {
	var paymentNumber string
	query := `
		SELECT payment_number
		FROM payment
		WHERE payment_number LIKE $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	pattern := fmt.Sprintf("PAY-%d%02d-%%", year, month)
	err := r.db.Get(&paymentNumber, query, pattern)
	if err != nil {
		return "", nil
	}
	return paymentNumber, nil
}

func (r *paymentRepository) GetUnpaidLPBsBySupplier(supplierID uuid.UUID) ([]domain.UnpaidLPBInfo, error) {
	lpbs := make([]domain.UnpaidLPBInfo, 0)

	query := `
		SELECT
			l.id as lpb_id,
			l.lpb_number,
			COALESCE(po.po_number, '') as po_number,
			l.invoice_number,
			COALESCE(l.invoice_amount, 0) as amount,
			po.expected_delivery_date as due_date,
			l.receipt_date
		FROM lpb l
		JOIN purchase_order po ON l.po_id = po.id
		WHERE po.supplier_id = $1
		  AND l.payment_status = 'unpaid'
		  AND l.status = 'completed'
		ORDER BY l.receipt_date ASC
	`

	err := r.db.Select(&lpbs, query, supplierID)
	if err != nil {
		return lpbs, fmt.Errorf("failed to get unpaid LPBs by supplier: %w", err)
	}

	fmt.Printf("DEBUG: Found %d unpaid LPBs for supplier %s\n", len(lpbs), supplierID)
	for _, lpb := range lpbs {
		invoiceNum := "No Invoice"
		if lpb.InvoiceNumber != nil && *lpb.InvoiceNumber != "" {
			invoiceNum = *lpb.InvoiceNumber
		}
		fmt.Printf("  - LPB: %s, Invoice: %s, Amount: %.2f\n", lpb.LPBNumber, invoiceNum, lpb.Amount)
	}

	return lpbs, nil
}

func (r *paymentRepository) GetUnpaidLPBsGroupedBySupplier() ([]domain.SupplierPaymentSummary, error) {
	query := `
		SELECT
			s.id as supplier_id,
			s.name as supplier_name,
			COUNT(l.id) as lpb_count,
			COALESCE(SUM(l.invoice_amount), 0) as total_amount
		FROM suppliers s
		JOIN purchase_order po ON s.id = po.supplier_id
		JOIN lpb l ON po.id = l.po_id
		WHERE l.payment_status = 'unpaid'
		  AND l.status = 'completed'
		GROUP BY s.id, s.name
		ORDER BY s.name ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get unpaid LPBs grouped by supplier: %w", err)
	}
	defer rows.Close()

	summaries := make([]domain.SupplierPaymentSummary, 0)

	for rows.Next() {
		var summary domain.SupplierPaymentSummary
		err := rows.Scan(&summary.SupplierID, &summary.SupplierName, &summary.LPBCount, &summary.TotalAmount)
		if err != nil {
			return summaries, fmt.Errorf("failed to scan row: %w", err)
		}

		// Get LPBs for this supplier
		lpbs, err := r.GetUnpaidLPBsBySupplier(summary.SupplierID)
		if err != nil {
			return summaries, err
		}
		summary.LPBs = lpbs

		summaries = append(summaries, summary)
	}

	return summaries, nil
}
