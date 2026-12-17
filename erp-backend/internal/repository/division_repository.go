package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type divisionRepository struct {
	db *sqlx.DB
}

func NweDivisionRepository(db *sqlx.DB) domain.DivisionRepository {
	return &divisionRepository{db: db}
}

func (r *divisionRepository) GetAll(filter domain.DivisionFilter) ([]domain.Division, error) {
	var divisions []domain.Division

	query := `
		SELECT id, division_code, name, description, is_active, created_at, updated_at
		FROM divisions
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(name) LIKE $%d OR LOWER(division_code) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
		argCount++
	}

	query += " ORDER BY division_code ASC"

	err := r.db.Select(&divisions, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get division: %w", err)
	}

	return divisions, nil
}

func (r *divisionRepository) GetByID(id uuid.UUID) (*domain.Division, error) {
	var division domain.Division
	query := `
		SELECT id, division_code, name, description, is_active, created_at, updated_at
		FROM divisions
		WHERE id = $1
	`
	err := r.db.Get(&division, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get division by id: %w", err)
	}
	return &division, nil
}

func (r *divisionRepository) GetByCode(code string) (*domain.Division, error) {
	var division domain.Division
	query := `
		SELECT id, division_code, name, description, is_active, created_at, updated_at
		FROM divisions
		WHERE division_code = $1
	`
	err := r.db.Get(&division, query, code)
	if err != nil {
		return nil, fmt.Errorf("failed to get division by code: %w", err)
	}
	return &division, nil
}

func (r *divisionRepository) Create(division *domain.Division) error {
	query := `
		INSERT INTO divisions (division_code, name, description, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		division.DivisionCode,
		division.Name,
		division.Description,
		division.IsActive,
	).Scan(&division.ID, &division.CreatedAt, &division.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create division: %w", err)
	}
	return nil
}

func (r *divisionRepository) Update(division *domain.Division) error {
	query := `
		UPDATE divisions
		SET name = $1, description = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at
	`
	err := r.db.QueryRow(
		query,
		division.Name,
		division.Description,
		division.IsActive,
		division.ID,
	).Scan(&division.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update division: %w", err)
	}
	return nil
}

func (r *divisionRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE divisions
		SET is_active = false, updated_at = NOW()
		WHERE id = $1
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete division: %w", err)
	}

	RowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if RowsAffected == 0 {
		return fmt.Errorf("division not found")
	}

	return nil
}
