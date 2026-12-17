package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type productAssessmentRepository struct {
	db *sqlx.DB
}

func NewProductAssessmentRepository(db *sqlx.DB) domain.ProductAssessmentRepository {
	return &productAssessmentRepository{db: db}
}

func (r *productAssessmentRepository) GetAll(filter domain.ProductAssessmentFilter) ([]domain.ProductAssessment, error) {
	var assessments []domain.ProductAssessment

	query := `
		SELECT
			pa.id, pa.product_name, pa.category_id, pa.unit,
			pa.description, pa.specifications, pa.requester_id,
			pa.status, pa.verified_by, pa.verified_at,
			pa.approved_by, pa.approved_at, pa.rejection_reason,
			pa.notes, pa.created_at, pa.updated_at,
			COALESCE(c.name, '') as category_name,
			COALESCE(c.code, '') as category_code,
			pa.supplier_id,
			COALESCE(s.name, '') as supplier_name,
			pa.unit_price,
			pa.division_id,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name,
			COALESCE(u1.full_name, '') as requester_name,
			COALESCE(u2.full_name, '') as verified_by_name,
			COALESCE(u3.full_name, '') as approved_by_name
		FROM product_assessment pa
		LEFT JOIN master_category c ON pa.category_id = c.id
		LEFT JOIN suppliers s ON pa.supplier_id = s.id
		LEFT JOIN divisions d ON pa.division_id = d.id
		LEFT JOIN users u1 ON pa.requester_id = u1.id
		LEFT JOIN users u2 ON pa.verified_by = u2.id
		LEFT JOIN users u3 ON pa.approved_by = u3.id
		
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(" AND pa.status = $%d", argCount)
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.CategoryID != nil {
		query += fmt.Sprintf(" AND pa.category_id = $%d", argCount)
		args = append(args, *filter.CategoryID)
		argCount++
	}

	if filter.RequesterID != nil {
		query += fmt.Sprintf(" AND pa.requester_id = $%d", argCount)
		args = append(args, *filter.RequesterID)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND LOWER(pa.product_name) LIKE $%d", argCount)
		args = append(args, searchPattern)
		argCount++
	}

	query += " ORDER BY pa.created_at DESC"

	err := r.db.Select(&assessments, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get product assessments: %w", err)
	}

	if assessments == nil {
		return []domain.ProductAssessment{}, nil
	}

	return assessments, nil
}

func (r *productAssessmentRepository) GetByID(id uuid.UUID) (*domain.ProductAssessment, error) {
	var assessment domain.ProductAssessment
	query := `
		SELECT
			pa.id, pa.product_name, pa.category_id, pa.unit,
			pa.description, pa.specifications, pa.supplier_id, 
			COALESCE(s.name, '') as supplier_name, 
			pa.unit_price, pa.requester_id,
			pa.status, pa.verified_by, pa.verified_at,
			pa.approved_by, pa.approved_at, pa.rejection_reason,
			pa.notes, pa.created_at, pa.updated_at,
			COALESCE(c.name, '') as category_name,
			COALESCE(c.code, '') as category_code,
			pa.division_id,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name,
			COALESCE(u1.full_name, '') as requester_name,
			COALESCE(u2.full_name, '') as verified_by_name,
			COALESCE(u3.full_name, '') as approved_by_name
		FROM product_assessment pa
		LEFT JOIN master_category c ON pa.category_id = c.id
		LEFT JOIN suppliers s ON pa.supplier_id = s.id
		LEFT JOIN divisions d ON pa.division_id = d.id
		LEFT JOIN users u1 ON pa.requester_id = u1.id
		LEFT JOIN users u2 ON pa.verified_by = u2.id
		LEFT JOIN users u3 ON pa.approved_by = u3.id
		WHERE pa.id = $1
	`
	err := r.db.Get(&assessment, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product assessment by id: %w", err)
	}
	return &assessment, nil
}

func (r *productAssessmentRepository) Create(assessment *domain.ProductAssessment) error {
	query := `
		INSERT INTO product_assessment 
			(product_name, category_id, division_id, unit, description, specifications, 
			supplier_id, unit_price, requester_id, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		assessment.ProductName,
		assessment.CategoryID,
		assessment.DivisionID,
		assessment.Unit,
		assessment.Description,
		assessment.Specifications,
		assessment.SupplierID,
		assessment.UnitPrice,
		assessment.RequesterID,
		assessment.Status,
		assessment.Notes,
	).Scan(&assessment.ID, &assessment.CreatedAt, &assessment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create product assessment: %w", err)
	}
	return nil
}

func (r *productAssessmentRepository) Update(assessment *domain.ProductAssessment) error {
	query := `
		UPDATE product_assessment
		SET 
			product_name = $1,
			category_id = $2,
			division_id = $3,
			unit = $4,
			description = $5,
			specifications = $6,
			notes = $7,
			updated_at = NOW()
		WHERE id = $8 AND status = 'pending'
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		assessment.ProductName,
		assessment.CategoryID,
		assessment.DivisionID,
		assessment.Unit,
		assessment.Description,
		assessment.Specifications,
		assessment.Notes,
		assessment.ID,
	).Scan(&assessment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update product assessment: %w", err)
	}
	return nil
}

func (r *productAssessmentRepository) Delete(id uuid.UUID) error {
	query := `
		DELETE FROM product_assessment
		WHERE id = $1 AND status = 'pending'
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product assessment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product assessment not found or cannot be deleted")
	}

	return nil
}

func (r *productAssessmentRepository) UpdateStatus(
	id uuid.UUID,
	status string,
	verifiedBy, approvedBy *uuid.UUID,
	rejectionReason *string,
) error {
	query := `
		UPDATE product_assessment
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
		return fmt.Errorf("failed to update product assessment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product assessment not found")
	}

	return nil
}
