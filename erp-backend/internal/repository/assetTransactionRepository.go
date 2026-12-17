package repository

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type assetTransactionRepository struct {
	db *sqlx.DB
}

func NewAssetTransactionRepository(db *sqlx.DB) domain.AssetTransactionRepository {
	return &assetTransactionRepository{db: db}
}

// ============================================
// CREATE TRANSACTION
// ============================================

func (r *assetTransactionRepository) CreateTransaction(tx *domain.AssetTransaction) error {
	query := `
		INSERT INTO asset_transaction
			(asset_id, transaction_type, transaction_subtype,
			 company_name, company_address,
			 receipt_number, receipt_file_url,
			 quantity, unit_price, total_amount,
			 beacukai_doc, beacukai_tgl, beacukai_no, beacukai_no_aju,
			 status, notes, performed_by, transaction_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		tx.AssetID,
		tx.TransactionType,
		tx.TransactionSubtype,
		tx.CompanyName,
		tx.CompanyAddress,
		tx.ReceiptNumber,
		tx.ReceiptFileURL,
		tx.Quantity,
		tx.UnitPrice,
		tx.TotalAmount,
		tx.BeacukaiDoc,
		tx.BeacukaiTgl,
		tx.BeacukaiNo,
		tx.BeacukaiNoAju,
		tx.Status,
		tx.Notes,
		tx.PerformedBy,
		tx.TransactionDate,
	).Scan(&tx.ID, &tx.CreatedAt, &tx.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}

// ============================================
// GET TRANSACTION BY ID
// ============================================

func (r *assetTransactionRepository) GetTransactionByID(id uuid.UUID) (*domain.AssetTransaction, error) {
	var tx domain.AssetTransaction
	query := `
		SELECT
			t.id, t.asset_id, t.transaction_type, t.transaction_subtype,
			t.company_name, t.company_address,
			t.receipt_number, t.receipt_file_url,
			t.quantity, t.unit_price, t.total_amount,
			t.beacukai_doc, t.beacukai_tgl, t.beacukai_no, t.beacukai_no_aju,
			t.status, t.notes, t.performed_by, t.transaction_date,
			t.created_at, t.updated_at,
			u.full_name as performed_by_name
		FROM asset_transaction t
		LEFT JOIN users u ON t.performed_by = u.id
		WHERE t.id = $1
	`

	err := r.db.Get(&tx, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	return &tx, nil
}

// ============================================
// GET TRANSACTIONS BY ASSET ID
// ============================================

func (r *assetTransactionRepository) GetTransactionsByAssetID(assetID uuid.UUID) ([]domain.AssetTransaction, error) {
	var transactions []domain.AssetTransaction
	query := `
		SELECT
			t.id, t.asset_id, t.transaction_type, t.transaction_subtype,
			t.company_name, t.company_address,
			t.receipt_number, t.receipt_file_url,
			t.quantity, t.unit_price, t.total_amount,
			t.beacukai_doc, t.beacukai_tgl, t.beacukai_no, t.beacukai_no_aju,
			t.status, t.notes, t.performed_by, t.transaction_date,
			t.created_at, t.updated_at,
			u.full_name as performed_by_name
		FROM asset_transaction t
		LEFT JOIN users u ON t.performed_by = u.id
		WHERE t.asset_id = $1
		ORDER BY t.transaction_date DESC
	`

	err := r.db.Select(&transactions, query, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	return transactions, nil
}

// ============================================
// GET ALL TRANSACTIONS (WITH FILTERS)
// ============================================

func (r *assetTransactionRepository) GetAllTransactions(filter domain.AssetTransactionFilter) ([]domain.AssetTransaction, error) {
	var transactions []domain.AssetTransaction

	query := `
		SELECT
			t.id, t.asset_id, t.transaction_type, t.transaction_subtype,
			t.company_name, t.company_address,
			t.receipt_number, t.receipt_file_url,
			t.quantity, t.unit_price, t.total_amount,
			t.beacukai_doc, t.beacukai_tgl, t.beacukai_no, t.beacukai_no_aju,
			t.status, t.notes, t.performed_by, t.transaction_date,
			t.created_at, t.updated_at,
			u.full_name as performed_by_name
		FROM asset_transaction t
		LEFT JOIN users u ON t.performed_by = u.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.AssetID != nil {
		query += fmt.Sprintf(" AND t.asset_id = $%d", argCount)
		args = append(args, *filter.AssetID)
		argCount++
	}

	if filter.TransactionType != nil && *filter.TransactionType != "" {
		query += fmt.Sprintf(" AND t.transaction_type = $%d", argCount)
		args = append(args, *filter.TransactionType)
		argCount++
	}

	if filter.TransactionSubtype != nil && *filter.TransactionSubtype != "" {
		query += fmt.Sprintf(" AND t.transaction_subtype = $%d", argCount)
		args = append(args, *filter.TransactionSubtype)
		argCount++
	}

	if filter.PerformedBy != nil {
		query += fmt.Sprintf(" AND t.performed_by = $%d", argCount)
		args = append(args, *filter.PerformedBy)
		argCount++
	}

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND t.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND t.transaction_date >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND t.transaction_date <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	query += " ORDER BY t.transaction_date DESC"

	err := r.db.Select(&transactions, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	return transactions, nil
}
