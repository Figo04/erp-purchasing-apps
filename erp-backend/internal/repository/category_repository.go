package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type categoryRepository struct {
	db *sqlx.DB
}

func NewCategoryRepository(db *sqlx.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) GetAll(filter domain.CategoryFilter) ([]domain.Category, error) {
	var categories []domain.Category
		query := `
		SELECT 
			c.id, c.parent_id, c.code, c.name, c.description, 
			c.is_active, c.created_at, c.updated_at,
			p.code as parent_code, p.name as parent_name
		FROM master_category c
		LEFT JOIN master_category p ON c.parent_id = p.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.ParentID != nil {
		query += fmt.Sprintf(" AND c.parent_id = $%d", argCount)
		args = append(args, *filter.ParentID)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(c.name) LIKE $%d OR LOWER(c.code) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND c.is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
		argCount++
	}

	query += " ORDER BY c.code ASC"

	err := r.db.Select(&categories, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	return categories, nil
}

func (r *categoryRepository) GetByID(id uuid.UUID) (*domain.Category, error) {
	var category domain.Category
	query := `
		SELECT 
			c.id, c.parent_id, c.code, c.name, c.description, 
			c.is_active, c.created_at, c.updated_at,
			p.code as parent_code, p.name as parent_name
		FROM master_category c
		LEFT JOIN master_category p ON c.parent_id = p.id
		WHERE c.id = $1
	`
	err := r.db.Get(&category, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category by id: %w", err)
	}
	return &category, nil
}

func (r *categoryRepository) GetByCode(code string) (*domain.Category, error) {
	var category domain.Category
	query := `
		SELECT 
			c.id, c.parent_id, c.code, c.name, c.description, 
			c.is_active, c.created_at, c.updated_at,
			p.code as parent_code, p.name as parent_name
		FROM master_category c
		LEFT JOIN master_category p ON c.parent_id = p.id
		WHERE c.code = $1
	`
	err := r.db.Get(&category, query, code)
	if err != nil {
		return nil, fmt.Errorf("failed to get category by code: %w", err)
	}
	return &category, nil
}

func (r *categoryRepository) GetMainCategoires() ([]domain.Category, error) {
	var categories []domain.Category
	query := `
		SELECT 
			id, parent_id, code, name, description, 
			is_active, created_at, updated_at
		FROM master_category
		WHERE parent_id IS NULL
		ORDER BY code ASC
	`
	err := r.db.Select(&categories, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get main categories: %w", err)
	}
	return categories, nil
}

func (r *categoryRepository) GetSubCategories(parentID uuid.UUID) ([]domain.Category, error) {
	var categories []domain.Category
	query := `
		SELECT 
			id, parent_id, code, name, description, 
			is_active, created_at, updated_at
		FROM master_category
		WHERE parent_id = $1
		ORDER BY code ASC
	`
	err := r.db.Select(&categories, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get sub categories: %w", err)
	}
	return categories, nil
}

func (r *categoryRepository) Create(category *domain.Category) error {
	query := `
		INSERT INTO master_category (parent_id, code, name, description, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		category.ParentID,
		category.Code,
		category.Name,
		category.Description,
		category.Description,
		category.IsActive,
	).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}
	return nil
}

func (r *categoryRepository) Update(category *domain.Category) error {
	query := `
		UPDATE master_category
		SET 
			parent_id = $1,
			name = $2, 
			description = $3, 
			is_active = $4, 
			updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`
	err := r.db.QueryRow(
		query,
		category.ParentID,
		category.Name,
		category.Description,
		category.IsActive,
		category.ID,
	).Scan(&category.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}
	return nil
}

func (r *categoryRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE master_category
		SET is_active = false, updated_at = NOW()
		WHERE id = $1
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("falied to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("category not found")
	}

	return nil
}
