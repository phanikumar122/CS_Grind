package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/email"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

// AuthSession is the result of a successful register or login.
type AuthSession struct {
	User      models.User
	Token     string
	CSRFToken string
	ExpiresAt time.Time
}

// RegisterInput is the registration request payload.
type RegisterInput struct {
	DisplayName      string
	Email            string
	Password         string
	RemindersEnabled bool
}

// LoginInput is the login request payload.
type LoginInput struct {
	Email    string
	Password string
}

// AuthService implements registration, login, sessions, profile, and passwords.
type AuthService struct {
	sender     email.Sender
	emailFrom  string
	baseURL    string
	store      *repositories.Store
	sessionTTL time.Duration
	now        func() time.Time
}

// AuthOption customizes an AuthService.
type AuthOption func(*AuthService)

// WithAuthClock overrides the service clock (used by tests).
func WithAuthClock(now func() time.Time) AuthOption {
	return func(s *AuthService) {
		if now != nil {
			s.now = now
		}
	}
}

// NewAuthService creates an AuthService.
func NewAuthService(store *repositories.Store, sessionTTL time.Duration, opts ...AuthOption) *AuthService {
	s := &AuthService{store: store, sessionTTL: sessionTTL, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Register creates a user, optionally enables reminders, and starts a session.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (AuthSession, error) {
	fields := map[string]string{}
	displayName, err := auth.NormalizeDisplayName(in.DisplayName)
	if err != nil {
		fields["display_name"] = err.Error()
	}
	email, err := auth.NormalizeEmail(in.Email)
	if err != nil {
		fields["email"] = err.Error()
	}
	if err := auth.ValidatePassword(in.Password); err != nil {
		fields["password"] = err.Error()
	}
	if len(fields) > 0 {
		return AuthSession{}, apperr.Validation(fields)
	}

	passwordHash, err := auth.HashPassword(in.Password)
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	token, err := auth.NewToken()
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	csrfToken, err := auth.NewToken()
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	expiresAt := s.now().UTC().Add(s.sessionTTL)

	var user models.User
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		created, err := tx.Auth().CreateUser(ctx, email, passwordHash, displayName, models.RoleUser)
		if err != nil {
			if repositories.IsUniqueViolation(err) {
				return apperr.EmailInUse()
			}
			return err
		}
		user = created
		if in.RemindersEnabled {
			if _, err := tx.Reminders().UpsertPreference(ctx, user.ID, true); err != nil {
				return err
			}
		}
		if _, err := tx.Auth().CreateSession(ctx, user.ID, auth.HashToken(token), expiresAt); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		var appErr *apperr.Error
		if errors.As(err, &appErr) {
			return AuthSession{}, appErr
		}
		return AuthSession{}, apperr.Internal(err)
	}

	return AuthSession{User: user, Token: token, CSRFToken: csrfToken, ExpiresAt: expiresAt}, nil
}

// Login verifies credentials and starts a session.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (AuthSession, error) {
	email, err := auth.NormalizeEmail(in.Email)
	if err != nil {
		auth.VerifyDummyPassword(in.Password)
		return AuthSession{}, apperr.InvalidCredentials()
	}

	creds, err := s.store.Auth().GetCredentialsByEmail(ctx, email)
	if err != nil {
		if repositories.IsNoRows(err) {
			auth.VerifyDummyPassword(in.Password)
			return AuthSession{}, apperr.InvalidCredentials()
		}
		return AuthSession{}, apperr.Internal(err)
	}

	if creds.PasswordHash == "" {
		auth.VerifyDummyPassword(in.Password)
		return AuthSession{}, apperr.InvalidCredentials()
	}
	ok, err := auth.VerifyPassword(in.Password, creds.PasswordHash)
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	if !ok || !creds.IsActive {
		return AuthSession{}, apperr.InvalidCredentials()
	}

	token, err := auth.NewToken()
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	csrfToken, err := auth.NewToken()
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	expiresAt := s.now().UTC().Add(s.sessionTTL)

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Auth().CreateSession(ctx, creds.ID, auth.HashToken(token), expiresAt); err != nil {
			return err
		}
		return tx.Auth().MarkLogin(ctx, creds.ID)
	})
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}

	return AuthSession{User: creds.User, Token: token, CSRFToken: csrfToken, ExpiresAt: expiresAt}, nil
}

// Authenticate resolves a session token to a principal.
func (s *AuthService) Authenticate(ctx context.Context, token string) (auth.Principal, error) {
	if token == "" {
		return auth.Principal{}, apperr.Unauthorized("Sign in to continue.")
	}

	session, err := s.store.Auth().GetSessionAuth(ctx, auth.HashToken(token))
	if err != nil {
		if repositories.IsNoRows(err) {
			return auth.Principal{}, apperr.Unauthorized("Your session is invalid or has expired. Sign in again.")
		}
		return auth.Principal{}, apperr.Internal(err)
	}

	now := s.now().UTC()
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) || !session.User.IsActive {
		return auth.Principal{}, apperr.Unauthorized("Your session is invalid or has expired. Sign in again.")
	}

	_ = s.store.Auth().TouchSession(ctx, session.SessionID)

	return auth.Principal{User: session.User, SessionID: session.SessionID}, nil
}

// Logout revokes the current session.
func (s *AuthService) Logout(ctx context.Context, sessionID uuid.UUID) error {
	if err := s.store.Auth().RevokeSession(ctx, sessionID); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// UpdateProfile updates the display name.
func (s *AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, rawDisplayName string) (models.User, error) {
	displayName, err := auth.NormalizeDisplayName(rawDisplayName)
	if err != nil {
		return models.User{}, apperr.Validation(map[string]string{"display_name": err.Error()})
	}
	user, err := s.store.Auth().UpdateProfile(ctx, userID, displayName)
	if err != nil {
		return models.User{}, apperr.Internal(err)
	}
	return user, nil
}

// ChangePassword verifies the current password, stores the new hash, and
// revokes every other session for the user.
func (s *AuthService) ChangePassword(ctx context.Context, principal auth.Principal, currentPassword, newPassword string) error {
	fields := map[string]string{}
	if currentPassword == "" {
		fields["current_password"] = "current password is required"
	}
	if err := auth.ValidatePassword(newPassword); err != nil {
		fields["new_password"] = err.Error()
	}
	if len(fields) > 0 {
		return apperr.Validation(fields)
	}

	creds, err := s.store.Auth().GetCredentialsByEmail(ctx, principal.User.Email)
	if err != nil {
		return apperr.Internal(err)
	}
	if creds.PasswordHash == "" {
		return apperr.Validation(map[string]string{"current_password": "This account uses a connected provider. Manage your password with Google or GitHub."})
	}
	ok, err := auth.VerifyPassword(currentPassword, creds.PasswordHash)
	if err != nil {
		return apperr.Internal(err)
	}
	if !ok {
		return apperr.Validation(map[string]string{"current_password": "current password is incorrect"})
	}

	newHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return apperr.Internal(err)
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if err := tx.Auth().UpdatePassword(ctx, principal.User.ID, newHash); err != nil {
			return err
		}
		if err := tx.Auth().DeleteResetTokens(ctx, principal.User.ID); err != nil {
			return err
		}
		return tx.Auth().RevokeOtherSessions(ctx, principal.User.ID, principal.SessionID)
	})
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}
