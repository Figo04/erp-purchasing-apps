package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type supplierAssessmentRepository struct {
	db *sqlx.DB
}

func NewSupplierAssessmentRepository(db *sqlx.DB) domain.SupplierAssessmentRepository {
	return &supplierAssessmentRepository{db: db}
}

func (r *supplierAssessmentRepository) GetAll(filter domain.SupplierAssessmentFilter) ([]domain.SupplierAssessment, error) {
	var assessments []domain.SupplierAssessment

	query := `
		SELECT
			sa.id, sa.supplier_name, sa.contact_name, sa.phone,
			sa.email, sa.address, sa.requester_id, sa.status,
			sa.verified_by, sa.verified_at, sa.approved_by,
			sa.approved_at, sa.rejection_reason, sa.notes,
			sa.created_at, sa.updated_at,
			u1.full_name as requester_name,
			u2.full_name as verified_by_name,
			u3.full_name as approved_by_name
		FROM supplier_assessment sa
		LEFT JOIN users u1 ON sa.requester_id = u1.id
		LEFT JOIN users u2 ON sa.verified_by = u2.id
		LEFT JOIN users u3 ON sa.approved_by = u3.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	// Apply filters
	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND sa.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.RequesterID != nil {
		query += fmt.Sprintf(" AND sa.requester_id = $%d", argCount)
		args = append(args, *filter.RequesterID)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(sa.supplier_name) LIKE $%d OR LOWER(sa.contact_name) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	query += " ORDER BY sa.created_at DESC"

	err := r.db.Select(&assessments, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get supplier assessments: %w", err)
	}

	return assessments, nil
}

func (r *supplierAssessmentRepository) GetByID(id uuid.UUID) (*domain.SupplierAssessment, error) {
	var assessment domain.SupplierAssessment
	query := `
		SELECT
			sa.id, sa.supplier_name, sa.contact_name, sa.phone,
			sa.email, sa.address, sa.requester_id, sa.status,
			sa.verified_by, sa.verified_at, sa.approved_by,
			sa.approved_at, sa.rejection_reason, sa.notes,
			sa.created_at, sa.updated_at,
			u1.full_name as requester_name,
			u2.full_name as verified_by_name,
			u3.full_name as approved_by_name
		FROM supplier_assessment sa
		LEFT JOIN users u1 ON sa.requester_id = u1.id
		LEFT JOIN users u2 ON sa.verified_by = u2.id
		LEFT JOIN users u3 ON sa.approved_by = u3.id
		WHERE sa.id = $1
	`
	err := r.db.Get(&assessment, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get supplier assessment by id: %w", err)
	}
	return &assessment, nil
}

func (r *supplierAssessmentRepository) Create(assessment *domain.SupplierAssessment) error {
	query := `
		INSERT INTO supplier_assessment 
			(supplier_name, contact_name, phone, email, address,
			 requester_id, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		assessment.SupplierName,
		assessment.ContactName,
		assessment.Phone,
		assessment.Email,
		assessment.Address,
		assessment.RequesterID,
		assessment.Status,
		assessment.Notes,
	).Scan(&assessment.ID, &assessment.CreatedAt, &assessment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create supplier assessment: %w", err)
	}
	return nil
}

func (r *supplierAssessmentRepository) Update(assessment *domain.SupplierAssessment) error {
	query := `
		UPDATE supplier_assessment
		SET 
			supplier_name = $1,
			contact_name = $2,
			phone = $3,
			email = $4,
			address = $5,
			notes = $6,
			updated_at = NOW()
		WHERE id = $7 AND status = 'pending'
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		assessment.SupplierName,
		assessment.ContactName,
		assessment.Phone,
		assessment.Email,
		assessment.Address,
		assessment.Notes,
		assessment.ID,
	).Scan(&assessment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update supplier assessment: %w", err)
	}
	return nil
}

func (r *supplierAssessmentRepository) Delete(id uuid.UUID) error {
	query := `
		DELETE FROM supplier_assessment
		WHERE id = $1 AND status = 'pending'
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete supplier assessment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("supplier assessment not found or cannot be deleted")
	}

	return nil
}

func (r *supplierAssessmentRepository) UpdateStatus(
	id uuid.UUID,
	status string,
	verifiedBy, approvedBy *uuid.UUID,
	rejectionReason *string,
) error {
	query := `
		UPDATE supplier_assessment
		SET 
			status = $1,
			verified_by = COALESCE($2, verified_by),
			verified_at = CASE WHEN $2 IS NOT NULL THEN NOW() ELSE verified_at END,
			approved_by = COALESCE($3, approved_by),
			approved_at = CASE WHEN $3 IS NOT NULL THEN NOW() ELSE approved_at END,
			rejection_reason = $4,
			updated_at = NOW()
		WHERE id = $5
	`

	result, err := r.db.Exec(query, status, verifiedBy, approvedBy, rejectionReason, id)
	if err != nil {
		return fmt.Errorf("failed to update supplier assessment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("supplier assessment not found")
	}

	return nil
}