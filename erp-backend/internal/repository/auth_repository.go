package repository

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

type authRepository struct {
	db *sqlx.DB
}

func NewAuthRepository(db *sqlx.DB) domain.AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) CreateAuthUser(email, passwordHash string) (uuid.UUID, error) {
	var authID uuid.UUID
	query := `
		INSERT INTO auth.users (email, encrypted_password)
		VALUES ($1, $2)
		RETURNING id
	`
	err := r.db.QueryRow(query, email, passwordHash).Scan(&authID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create auth user: %w", err)
	}
	return authID, nil
}

func (r *authRepository) GetAuthUserByEmail(email string) (*domain.AuthUser, error) {
	var authUser domain.AuthUser
	query := `
		SELECT id, email, encrypted_password
		FROM auth.users
		WHERE email = $1
	`
	err := r.db.Get(&authUser, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth user: %w", err)
	}
	return &authUser, nil
}

func (r *authRepository) ValidatePassword(hashedPassword, plainPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
}
