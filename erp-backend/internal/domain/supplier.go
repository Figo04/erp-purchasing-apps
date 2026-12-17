package domain

import (
	"time"

	"github.com/google/uuid"
)

type Supplier struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	SupplierCode string     `db:"supplier_code" json:"supplier_code"`
	Name         string     `db:"name" json:"name"`
	ContactName  *string    `db:"contact_name" json:"contact_name,omitempty"`
	Phone        *string    `db:"phone" json:"phone,omitempty"`
	Email        *string    `db:"email" json:"email,omitempty"`
	Address      *string    `db:"address" json:"address,omitempty"`
	AuthEmail    *string    `db:"auth_email" json:"auth_email,omitempty"`
	PasswordHash *string    `db:"password_hash" json:"-"` 
	CanLogin     bool       `db:"can_login" json:"can_login"`
	IsActive     bool       `db:"is_active" json:"is_active"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

type SupplierFilter struct {
	Search   *string
	IsActive *bool
	CanLogin *bool
}

type SupplierRepository interface {
	GetAll(filter SupplierFilter) ([]Supplier, error)
	GetByID(id uuid.UUID) (*Supplier, error)
	GetByCode(code string) (*Supplier, error)
	GetByAuthEmail(email string) (*Supplier, error)
	Create(supplier *Supplier) error
	Update(supplier *Supplier) error
	Delete(id uuid.UUID) error
}

type SupplierService interface {
	GetAllSuppliers(filter SupplierFilter) ([]Supplier, error)
	GetSupplierByID(id uuid.UUID) (*Supplier, error)
	CreateSupplier(req *CreateSupplierRequest) (*Supplier, error)
	UpdateSupplier(id uuid.UUID, req *UpdateSupplierRequest) (*Supplier, error)
	DeleteSupplier(id uuid.UUID) error
}

type CreateSupplierRequest struct {
	SupplierCode string  `json:"supplier_code" binding:"required"`
	Name         string  `json:"name" binding:"required"`
	ContactName  *string `json:"contact_name"`
	Phone        *string `json:"phone"`
	Email        *string `json:"email"`
	Address      *string `json:"address"`
	AuthEmail    *string `json:"auth_email"`
	Password     *string `json:"password"` 
	CanLogin     bool    `json:"can_login"`
}

type UpdateSupplierRequest struct {
	Name        string  `json:"name" binding:"required"`
	ContactName *string `json:"contact_name"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Address     *string `json:"address"`
	AuthEmail   *string `json:"auth_email"`
	Password    *string `json:"password"` 
	CanLogin    bool    `json:"can_login"`
	IsActive    bool    `json:"is_active"`
}