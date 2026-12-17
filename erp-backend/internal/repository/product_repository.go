package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type productRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) GetAll(filter domain.ProductFilter) ([]domain.Product, error) {
	var products []domain.Product

	query := `
  SELECT
    p.id, p.product_code, p.name, p.category_id,
    COALESCE(c.name, '') as category_name,
    p.supplier_id, 
    COALESCE(s.supplier_code, '') as supplier_code,
    COALESCE(s.name, '') as supplier_name,
    p.division_id,
    COALESCE(d.division_code, '') as division_code,
    COALESCE(d.name, '') as division_name,
    p.unit_price, p.unit, p.description,
    p.specifications, p.is_active, p.created_at, p.updated_at
  FROM master_product p
  LEFT JOIN master_category c ON p.category_id = c.id
  LEFT JOIN suppliers s ON p.supplier_id = s.id
  LEFT JOIN divisions d ON p.division_id = d.id
  WHERE 1=1
`

	args := []interface{}{}
	argCount := 1

	// Apply filters
	if filter.CategoryID != nil {
		query += fmt.Sprintf(" AND p.category_id = $%d", argCount)
		args = append(args, *filter.CategoryID)
		argCount++
	}

	if filter.SupplierID != nil {
		query += fmt.Sprintf(" AND p.supplier_id = $%d", argCount)
		args = append(args, *filter.SupplierID)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(p.name) LIKE $%d OR LOWER(p.product_code) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND p.is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
		argCount++
	}

	query += " ORDER BY p.name ASC"

	err := r.db.Select(&products, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}

	if products == nil {
		return []domain.Product{}, nil
	}

	return products, nil
}

func (r *productRepository) GetByID(id uuid.UUID) (*domain.Product, error) {
	var product domain.Product
	query := `
		SELECT
			p.id, p.product_code, p.name, p.category_id,
			COALESCE(c.name, '') as category_name,
			p.supplier_id, 
			COALESCE(s.supplier_code, '') as supplier_code, 
			COALESCE(s.name, '') as supplier_name,
			p.division_id,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name,
			p.unit_price, p.unit, p.description,
			p.specifications, p.is_active, p.created_at, p.updated_at
		FROM master_product p
		LEFT JOIN master_category c ON p.category_id = c.id
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN divisions d ON p.division_id = d.id
		WHERE p.id = $1
	`
	err := r.db.Get(&product, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product by id: %w", err)
	}
	return &product, nil
}

func (r *productRepository) GetByCode(code string) (*domain.Product, error) {
	var product domain.Product
	query := `
		SELECT 
			p.id, p.product_code, p.name, p.category_id, 
			COALESCE(c.name, '') as category_name,
			p.supplier_id, 
			COALESCE(s.supplier_code, '') as supplier_code, 
			COALESCE(s.name, '') as supplier_name,
			p.division_id,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name,
			p.unit_price, p.unit, p.description, 
			p.specifications, p.is_active, p.created_at, p.updated_at
		FROM master_product p
		LEFT JOIN master_category c ON p.category_id = c.id
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN divisions d ON p.division_id = d.id
		WHERE p.product_code = $1
			AND p.is_active = true
	`
	err := r.db.Get(&product, query, code)
	if err != nil {
		return nil, fmt.Errorf("failed to get product by code: %w", err)
	}
	return &product, nil
}

func (r *productRepository) GetLastProductByCategory(categoryID uuid.UUID) (*domain.Product, error) {
	var product domain.Product

	query := `
		SELECT 
			p.id, p.product_code, p.name, p.category_id, p.unit,
			p.supplier_id, p.unit_price, p.division_id,
			p.description, p.specifications, p.is_active,
			p.created_at, p.updated_at,
			COALESCE(c.name, '') as category_name,
			COALESCE(s.supplier_code, '') as supplier_code, 
			COALESCE(s.name, '') as supplier_name,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name
		FROM master_product p
		LEFT JOIN master_category c ON p.category_id = c.id
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN divisions d ON p.division_id = d.id
		WHERE p.category_id = $1
		ORDER BY p.created_at DESC
		LIMIT 1
	`

	err := r.db.Get(&product, query, categoryID)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get last product by category: %w", err)
	}

	return &product, nil
}

func (r *productRepository) GetBySupplier(supplierID uuid.UUID) ([]domain.Product, error) {
	var products []domain.Product
	query := `
		SELECT
			p.id, p.product_code, p.name, p.category_id,
			COALESCE(c.name, '') as category_name,
			p.supplier_id, 
			COALESCE(s.supplier_code, '') as supplier_code, 
			COALESCE(s.name, '') as supplier_name,
			p.division_id,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name,
			p.unit_price, p.unit, p.description,
			p.specifications, p.is_active, p.created_at, p.updated_at
		FROM master_product p
		LEFT JOIN master_category c ON p.category_id = c.id
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN divisions d ON p.division_id = d.id
		WHERE p.supplier_id = $1 AND p.is_active = true
		ORDER BY p.name ASC
	`
	err := r.db.Select(&products, query, supplierID)
	if err != nil {
		return nil, fmt.Errorf("failed to get products by supplier: %w", err)
	}
	return products, nil
}

func (r *productRepository) Create(product *domain.Product) error {
	query := `
		INSERT INTO master_product 
			(product_code, name, category_id, supplier_id, division_id, unit_price, unit, description, specifications, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		product.ProductCode,
		product.Name,
		product.CategoryID,
		product.SupplierID,
		product.DivisionID,
		product.UnitPrice,
		product.Unit,
		product.Description,
		product.Specifications,
		product.IsActive,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

func (r *productRepository) Update(product *domain.Product) error {
	query := `
		UPDATE master_product
		SET 
			name = $1, 
			category_id = $2,
			supplier_id = $3,
			division_id = $4,
			unit_price = $5,
			unit = $6, 
			description = $7, 
			specifications = $8, 
			is_active = $9, 
			updated_at = NOW()
		WHERE id = $10
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		query,
		product.Name,
		product.CategoryID,
		product.SupplierID,
		product.DivisionID,
		product.UnitPrice,
		product.Unit,
		product.Description,
		product.Specifications,
		product.IsActive,
		product.ID,
	).Scan(&product.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}
	return nil
}

func (r *productRepository) Delete(id uuid.UUID) error {
	query := `
		DELETE FROM master_product
		WHERE id = $1
	`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

func (r *productRepository) GetByName(name string) (*domain.Product, error) {
	var product domain.Product
	query := `
		SELECT
			p.id, p.product_code, p.name, p.category_id,
			COALESCE(c.name, '') as category_name,
			p.supplier_id, 
			COALESCE(s.supplier_code, '') as supplier_code, 
			COALESCE(s.name, '') as supplier_name,
			p.division_id,
			COALESCE(d.division_code, '') as division_code,
			COALESCE(d.name, '') as division_name,
			p.unit_price, p.unit, p.description,
			p.specifications, p.is_active, p.created_at, p.updated_at
		FROM master_product p
		LEFT JOIN master_category c ON p.category_id = c.id
		LEFT JOIN suppliers s ON p.supplier_id = s.id
		LEFT JOIN divisions d ON p.division_id = d.id
		WHERE LOWER(p.name) = LOWER($1)
			AND p.is_active = true
		LIMIT 1
	`
	err := r.db.Get(&product, query, name)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get product by name: %w", err)
	}
	return &product, nil
}

// Check if product has LPB history
func (r *productRepository) HasLPBHistory(productID uuid.UUID) (bool, error) {
	var count int

	// Check if product is referenced in any completed LPB
	query := `
		SELECT COUNT(DISTINCT li.lpb_id)
		FROM lpb_item li
		INNER JOIN lpb l ON li.lpb_id = l.id
		WHERE li.po_item_id IN (
			SELECT id 
			FROM purchase_order_item 
			WHERE product_id = $1
		)
		AND l.status = 'completed'
	`

	err := r.db.Get(&count, query, productID)
	if err != nil {
		return false, fmt.Errorf("failed to check LPB history: %w", err)
	}

	return count > 0, nil
}

func (r *productRepository) GetLastSequenceByCombo(categoryID, divisionID uuid.UUID) (int, error) {
	var products []domain.Product

	query := `
		SELECT product_code
		FROM master_product
		WHERE category_id = $1
		ORDER BY created_at DESC
		LIMIT 200
	`

	err := r.db.Select(&products, query, categoryID)
	if err != nil {
		return 0, nil
	}

	var division struct {
		DivisionCode string `db:"division_code"`
	}
	divQuery := `SELECT division_code FROM divisions WHERE id = $1`
	err = r.db.Get(&division, divQuery, divisionID)
	if err != nil {
		return 0, fmt.Errorf("failed to get division: %w", err)
	}

	maxSeq := 0
	for _, p := range products {
		parts := strings.Split(p.ProductCode, "-")
		if len(parts) >= 4 {
			if parts[2] == division.DivisionCode {
				seq, err := strconv.Atoi(parts[len(parts)-1])
				if err == nil && seq > maxSeq {
					maxSeq = seq
				}
			}
		}
	}

	return maxSeq, nil
}
