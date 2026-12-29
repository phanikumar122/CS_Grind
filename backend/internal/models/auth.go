package models

import (
	"time"

	"github.com/google/uuid"
)

// Role is a user's authorization role.
type Role string

const (
	RoleUser  Role = "USER"
	RoleAdmin Role = "ADMIN"
)

// User is the public account representation. It never carries a password hash.
type User struct {
	ID              uuid.UUID
	Email           string
	DisplayName     string
	Role            Role
	IsActive        bool
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// UserCredentials is used only by the authentication service during login.
type UserCredentials struct {
	User
	PasswordHash string
}

// SessionAuth is the result of resolving a session token.
type SessionAuth struct {
	SessionID uuid.UUID
	ExpiresAt time.Time
	RevokedAt *time.Time
	User      User
}
