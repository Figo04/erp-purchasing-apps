package domain

import (
	"time"

	"github.com/google/uuid"
)

type Division struct {
	ID           uuid.UUID `db:"id" json:"id"`
	DivisionCode string    `db:"division_code" json:"division_code"`
	Name         string    `db:"name" json:"name"`
	Description  *string   `db:"description" json:"description,omitempty"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type CreateDivisionRequest struct {
	DivisionCode string  `json:"division_code" binding:"required"`
	Name         string  `json:"name" binding:"required"`
	Description  *string `json:"description"`
}

type UpdateDivisionRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

type DivisionFilter struct {
	Search   *string
	IsActive *bool
}

type DivisionRepository interface {
	GetAll(filter DivisionFilter) ([]Division, error)
	GetByID(id uuid.UUID) (*Division, error)
	GetByCode(code string) (*Division, error)
	Create(division *Division) error
	Update(division *Division) error
	Delete(id uuid.UUID) error
}

type DivisionService interface {
	GetAllDivisions(filter DivisionFilter) ([]Division, error)
	GetDivisionByID(id uuid.UUID) (*Division, error)
	GetDivisionByCode(code string) (*Division, error)
	CreateDivision(req *CreateDivisionRequest) (*Division, error)
	UpdateDivision(id uuid.UUID, req *UpdateDivisionRequest) (*Division, error)
	DeleteDivision(id uuid.UUID) error
}