package domain

import "github.com/google/uuid"

// AuthUser represents authentication user in auth.users table
type AuthUser struct {
	ID           uuid.UUID `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"encrypted_password"`
}

// niceee youuuu

type AuthRepository interface {
	CreateAuthUser(email, passwordHash string) (uuid.UUID, error)
	GetAuthUserByEmail(email string) (*AuthUser, error)
	ValidatePassword(hashedPassword, plainPassword string) error
}

type AuthService interface {
	Register(req *CreateUserRequest) (*LoginResponse, error)
	Login(req *LoginRequest) (*LoginResponse, error)
	ValidateToken(token string) (*User, error)
}
