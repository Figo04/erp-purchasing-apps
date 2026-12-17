package repository

import (
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetAll(filter domain.UserFilter) ([]domain.UserWithDivision, error) {
	var users []domain.UserWithDivision

	query := `
		SELECT 
			u.id, u.auth_id, u.username, u.email, u.full_name, u.role, 
			u.division_id, u.is_active, u.created_at, u.updated_at,
			d.name as division_name
		FROM users u
		LEFT JOIN divisions d ON u.division_id = d.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.Role != nil && *filter.Role != "" {
		query += fmt.Sprintf(" AND u.role = $%d", argCount)
		args = append(args, *filter.Role)
		argCount++
	}

	if filter.DivisionID != nil {
		query += fmt.Sprintf(" AND u.division_id = $%d", argCount)
		args = append(args, *filter.DivisionID)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(u.username) LIKE $%d OR LOWER(u.email) LIKE $%d OR LOWER(u.full_name) LIKE $%d)", argCount, argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND u.is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
		argCount++
	}

	query += " ORDER BY u.username ASC"

	err := r.db.Select(&users, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get users:%w", err)
	}

	return users, nil
}

func (r *userRepository) GetByID(id uuid.UUID) (*domain.UserWithDivision, error) {
	var user domain.UserWithDivision
	query := `
		SELECT 
			u.id, u.auth_id, u.username, u.email, u.full_name, u.role, 
			u.division_id, u.is_active, u.created_at, u.updated_at,
			d.name as division_name
		FROM users u
		LEFT JOIN divisions d ON u.division_id = d.id
		WHERE u.id = $1
	`
	err := r.db.Get(&user, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	var user domain.User
	query := `
		SELECT id, auth_id, username, email, full_name, role, division_id, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	err := r.db.Get(&user, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

func (r *userRepository) GetByUsername(username string) (*domain.User, error) {
	var user domain.User
	query := `
		SELECT id, auth_id, username, email, full_name, role, division_id, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`
	err := r.db.Get(&user, query, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	return &user, nil
}

func (r *userRepository) GetByAuthID(authID uuid.UUID) (*domain.User, error) {
	var user domain.User
	query := `
		SELECT id, auth_id, username, email, full_name, role, division_id, is_active, created_at, updated_at
		FROM users
		WHERE auth_id = $1
	`
	err := r.db.Get(&user, query, authID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by auth_id: %w", err)
	}
	return &user, nil
}

func (r *userRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (auth_id, username, email, full_name, role, division_id, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		user.AuthID,
		user.Username,
		user.Email,
		user.FullName,
		user.Role,
		user.DivisionID,
		user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *userRepository) Update(user *domain.User) error {
	query := `
		UPDATE users
		SET full_name = $1, role = $2, division_id = $3, is_active = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`
	err := r.db.QueryRow(
		query,
		user.FullName,
		user.Role,
		user.DivisionID,
		user.IsActive,
		user.ID,
	).Scan(&user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (r *userRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE users
		SET is_active = false, updated_at = NOW()
		WHERE id = $1
	`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}
