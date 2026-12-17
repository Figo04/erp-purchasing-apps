package domain

import (
	"time"

	"github.com/google/uuid"
)

// Category represents master_category table with hierarchical support
type Category struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	ParentID    *uuid.UUID `db:"parent_id" json:"parent_id,omitempty"`
	Code        string     `db:"code" json:"code"`
	Name        string     `db:"name" json:"name"`
	Description *string    `db:"description" json:"description,omitempty"`
	IsActive    bool       `db:"is_active" json:"is_active"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`

	// For hierarchy display
	ParentCode *string    `db:"parent_code" json:"parent_code,omitempty"`
	ParentName *string    `db:"parent_name" json:"parent_name,omitempty"`
	Children   []Category `json:"children,omitempty"`
}

// CreateCategoryRequest for creating new category
type CreateCategoryRequest struct {
	ParentID    *uuid.UUID `json:"parent_id"`
	Code        string     `json:"code" binding:"required"`
	Name        string     `json:"name" binding:"required"`
	Description *string    `json:"description"`
}

// UpdateCategoryRequest for updating existing category
type UpdateCategoryRequest struct {
	ParentID    *uuid.UUID `json:"parent_id"`
	Name        string     `json:"name" binding:"required"`
	Description *string    `json:"description"`
	IsActive    bool       `json:"is_active"`
}

// CategoryFilter for filtering categories
type CategoryFilter struct {
	ParentID     *uuid.UUID
	Search       *string
	IsActive     *bool
	IncludeChild bool // If true, return with children
}

type CategoryRepository interface {
	GetAll(filter CategoryFilter) ([]Category, error)
	GetByID(id uuid.UUID) (*Category, error)
	GetByCode(code string) (*Category, error)
	GetMainCategoires() ([]Category, error)
	GetSubCategories(parentID uuid.UUID) ([]Category, error)
	Create(category *Category) error
	Update(category *Category) error
	Delete(id uuid.UUID) error
}

// CategoryService interface
type CategoryService interface {
	GetAllCategories(filter CategoryFilter) ([]Category, error)
	GetCategoryByID(id uuid.UUID) (*Category, error)
	GetCategoryByCode(code string) (*Category, error)
	GetCategoryTree() ([]Category, error) // Return hierarchical structure
	CreateCategory(req *CreateCategoryRequest) (*Category, error)
	UpdateCategory(id uuid.UUID, req *UpdateCategoryRequest) (*Category, error)
	DeleteCategory(id uuid.UUID) error
}
