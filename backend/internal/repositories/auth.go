package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// AuthRepository owns user and session persistence.
type AuthRepository struct {
	q *sqlc.Queries
}

// Auth returns auth queries bound to this store (pool or tx).
func (s *Store) Auth() *AuthRepository { return &AuthRepository{q: s.q} }

func mapUserRow(id uuid.UUID, email, displayName string, role sqlc.UserRole, active bool, verifiedAt, lastLogin *time.Time, createdAt, updatedAt time.Time) models.User {
	return models.User{
		ID:              id,
		Email:           email,
		DisplayName:     displayName,
		Role:            models.Role(role),
		IsActive:        active,
		EmailVerifiedAt: verifiedAt,
		LastLoginAt:     lastLogin,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
}

// CreateUser inserts a new user and returns the public representation.
func (r *AuthRepository) CreateUser(ctx context.Context, email, passwordHash, displayName string, role models.Role) (models.User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        email,
		PasswordHash: &passwordHash,
		DisplayName:  displayName,
		Role:         sqlc.UserRole(role),
	})
	if err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}
	return mapUserRow(row.ID, row.Email, row.DisplayName, row.Role, row.IsActive,
		timestampPtr(row.EmailVerifiedAt), timestampPtr(row.LastLoginAt), row.CreatedAt.Time, row.UpdatedAt.Time), nil
}

// GetCredentialsByEmail returns the login record for an email.
func (r *AuthRepository) GetCredentialsByEmail(ctx context.Context, email string) (models.UserCredentials, error) {
	row, err := r.q.GetUserCredentialsByEmail(ctx, email)
	if err != nil {
		return models.UserCredentials{}, fmt.Errorf("get user credentials: %w", err)
	}
	return models.UserCredentials{
		User:         mapUserRow(row.ID, row.Email, row.DisplayName, row.Role, row.IsActive, timestampPtr(row.EmailVerifiedAt), nil, row.CreatedAt.Time, row.UpdatedAt.Time),
		PasswordHash: row.PasswordHash,
	}, nil
}

// GetUserByID returns a user's public representation.
func (r *AuthRepository) GetUserByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return models.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return mapUserRow(row.ID, row.Email, row.DisplayName, row.Role, row.IsActive,
		timestampPtr(row.EmailVerifiedAt), timestampPtr(row.LastLoginAt), row.CreatedAt.Time, row.UpdatedAt.Time), nil
}

// UpdateProfile updates the display name.
func (r *AuthRepository) UpdateProfile(ctx context.Context, id uuid.UUID, displayName string) (models.User, error) {
	row, err := r.q.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{ID: id, DisplayName: displayName})
	if err != nil {
		return models.User{}, fmt.Errorf("update user profile: %w", err)
	}
	return mapUserRow(row.ID, row.Email, row.DisplayName, row.Role, row.IsActive,
		timestampPtr(row.EmailVerifiedAt), timestampPtr(row.LastLoginAt), row.CreatedAt.Time, row.UpdatedAt.Time), nil
}

// UpdatePassword replaces a user's password hash.
func (r *AuthRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	if err := r.q.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{ID: id, PasswordHash: &passwordHash}); err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	return nil
}

// MarkLogin records the last login time.
func (r *AuthRepository) MarkLogin(ctx context.Context, id uuid.UUID) error {
	if err := r.q.MarkUserLogin(ctx, id); err != nil {
		return fmt.Errorf("mark user login: %w", err)
	}
	return nil
}

// CreateSession inserts a session row.
func (r *AuthRepository) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) (uuid.UUID, error) {
	row, err := r.q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: timestampParam(expiresAt),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create session: %w", err)
	}
	return row.ID, nil
}

// GetSessionAuth resolves a token hash to a session and its user.
func (r *AuthRepository) GetSessionAuth(ctx context.Context, tokenHash []byte) (models.SessionAuth, error) {
	row, err := r.q.GetSessionAuth(ctx, tokenHash)
	if err != nil {
		return models.SessionAuth{}, fmt.Errorf("get session auth: %w", err)
	}
	return models.SessionAuth{
		SessionID: row.SessionID,
		ExpiresAt: row.ExpiresAt.Time,
		RevokedAt: timestampPtr(row.RevokedAt),
		User: mapUserRow(row.UserID, row.Email, row.DisplayName, row.Role, row.IsActive,
			timestampPtr(row.EmailVerifiedAt), nil, row.UserCreatedAt.Time, row.UserCreatedAt.Time),
	}, nil
}

// TouchSession updates last_seen_at at most once per five minutes.
func (r *AuthRepository) TouchSession(ctx context.Context, sessionID uuid.UUID) error {
	if err := r.q.TouchSession(ctx, sessionID); err != nil {
		return fmt.Errorf("touch session: %w", err)
	}
	return nil
}

// RevokeSession revokes one session.
func (r *AuthRepository) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
	if err := r.q.RevokeSession(ctx, sessionID); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

// RevokeOtherSessions revokes every session for a user except keepSessionID.
func (r *AuthRepository) RevokeOtherSessions(ctx context.Context, userID, keepSessionID uuid.UUID) error {
	if err := r.q.RevokeOtherSessions(ctx, sqlc.RevokeOtherSessionsParams{UserID: userID, ID: keepSessionID}); err != nil {
		return fmt.Errorf("revoke other sessions: %w", err)
	}
	return nil
}
