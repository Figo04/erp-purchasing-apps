package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type supplierRepository struct {
	db *sqlx.DB
}

func NewSupplierRepository(db *sqlx.DB) domain.SupplierRepository {
	return &supplierRepository{db: db}
}

func (r *supplierRepository) GetAll(filter domain.SupplierFilter) ([]domain.Supplier, error) {
	var suppliers []domain.Supplier

	query := `
		SELECT
			id, supplier_code, name, contact_name, phone, email,
			address, auth_email, password_hash, can_login, is_active, created_at, updated_at
		FROM suppliers
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	// Apply filters
	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(name) LIKE $%d OR LOWER(supplier_code) LIKE $%d OR LOWER(contact_name) LIKE $%d)", argCount, argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
		argCount++
	}

	if filter.CanLogin != nil {
		query += fmt.Sprintf(" AND can_login = $%d", argCount)
		args = append(args, *filter.CanLogin)
		argCount++
	}

	query += " ORDER BY name ASC"

	err := r.db.Select(&suppliers, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get suppliers: %w", err)
	}

	return suppliers, nil
}

func (r *supplierRepository) GetByID(id uuid.UUID) (*domain.Supplier, error) {
	var supplier domain.Supplier
	query := `
		SELECT 
			id, supplier_code, name, contact_name, phone, email, 
			address, auth_email, password_hash, can_login, is_active, created_at, updated_at
		FROM suppliers
		WHERE id = $1
	`
	err := r.db.Get(&supplier, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get supplier by id: %w", err)
	}
	return &supplier, nil
}

func (r *supplierRepository) GetByCode(code string) (*domain.Supplier, error) {
	var supplier domain.Supplier
	query := `
		SELECT 
			id, supplier_code, name, contact_name, phone, email, 
			address, auth_email, password_hash, can_login, is_active, created_at, updated_at
		FROM suppliers
		WHERE supplier_code = $1
	`
	err := r.db.Get(&supplier, query, code)
	if err != nil {
		return nil, fmt.Errorf("failed to get supplier by code: %w", err)
	}
	return &supplier, nil
}

func (r *supplierRepository) GetByAuthEmail(email string) (*domain.Supplier, error) {
	var supplier domain.Supplier
	query := `
		SELECT 
			id, supplier_code, name, contact_name, phone, email, 
			address, auth_email, password_hash, can_login, is_active, created_at, updated_at
		FROM suppliers
		WHERE auth_email = $1
	`
	err := r.db.Get(&supplier, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get supplier by auth email: %w", err)
	}
	return &supplier, nil
}

func (r *supplierRepository) Create(supplier *domain.Supplier) error {
	query := `
		INSERT INTO suppliers 
			(supplier_code, name, contact_name, phone, email, address, auth_email, password_hash, can_login, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		supplier.SupplierCode,
		supplier.Name,
		supplier.ContactName,
		supplier.Phone,
		supplier.Email,
		supplier.Address,
		supplier.AuthEmail,
		supplier.PasswordHash, 
		supplier.CanLogin,
		supplier.IsActive,
	).Scan(&supplier.ID, &supplier.CreatedAt, &supplier.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create supplier: %w", err)
	}
	return nil
}

func (r *supplierRepository) Update(supplier *domain.Supplier) error {
	query := `
		UPDATE suppliers
		SET 
			name = $1, 
			contact_name = $2, 
			phone = $3, 
			email = $4, 
			address = $5, 
			auth_email = $6, 
			password_hash = $7, 
			can_login = $8, 
			is_active = $9, 
			updated_at = NOW()
		WHERE id = $10
		RETURNING updated_at
	`
	err := r.db.QueryRow(
		query,
		supplier.Name,
		supplier.ContactName,
		supplier.Phone,
		supplier.Email,
		supplier.Address,
		supplier.AuthEmail,
		supplier.PasswordHash,
		supplier.CanLogin,
		supplier.IsActive,
		supplier.ID,
	).Scan(&supplier.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update supplier: %w", err)
	}
	return nil
}

func (r *supplierRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE suppliers
		SET is_active = false, updated_at = NOW()
		WHERE id = $1
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete supplier: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("supplier not found")
	}

	return nil
}