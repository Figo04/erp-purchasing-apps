package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	AuthID     uuid.UUID  `db:"auth_id" json:"auth_id"`
	Username   string     `db:"username" json:"username"`
	Email      string     `db:"email" json:"email"`
	FullName   *string    `db:"full_name" json:"full_name,omitempty"`
	Role       string     `db:"role" json:"role"`
	DivisionID *uuid.UUID `db:"division_id" json:"division_id,omitempty"`
	IsActive   bool       `db:"is_active" json:"is_active"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at" json:"updated_at"`
}

type UserWithDivision struct {
	User
	DivisionName *string `db:"division_name" json:"division_name,omitempty"`
}

type CreateUserRequest struct {
	Username   string     `json:"username" binding:"required"`
	Email      string     `json:"email" binding:"required,email"`
	Password   string     `json:"password" binding:"required,min=6"`
	FullName   *string    `json:"full_name"`
	Role       string     `json:"role" binding:"required"`
	DivisionID *uuid.UUID `json:"division_id"`
}

type UpdateUserRequest struct {
	FullName   *string    `json:"full_name"`
	Role       string     `json:"role" binding:"required"`
	DivisionID *uuid.UUID `json:"division_id"`
	IsActive   bool       `json:"is_active"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// ✅ UPDATED: Support both User and Supplier login
type LoginResponse struct {
	Token    string    `json:"token"`
	User     *User     `json:"user,omitempty"`     
	Supplier *Supplier `json:"supplier,omitempty"` 
	Role     string    `json:"role"`               
}

type UserFilter struct {
	Role       *string
	DivisionID *uuid.UUID
	Search     *string
	IsActive   *bool
}

type UserRepository interface {
	GetAll(filter UserFilter) ([]UserWithDivision, error)
	GetByID(id uuid.UUID) (*UserWithDivision, error)
	GetByEmail(email string) (*User, error)
	GetByUsername(username string) (*User, error)
	GetByAuthID(authID uuid.UUID) (*User, error)
	Create(user *User) error
	Update(user *User) error
	Delete(id uuid.UUID) error
}

type UserService interface {
	GetAllUsers(filter UserFilter) ([]UserWithDivision, error)
	GetUserByID(id uuid.UUID) (*UserWithDivision, error)
	CreateUser(req *CreateUserRequest) (*User, error)
	UpdateUser(id uuid.UUID, req *UpdateUserRequest) (*User, error)
	DeleteUser(id uuid.UUID) error
}