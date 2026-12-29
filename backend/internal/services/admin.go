package services

import (
	"context"
	"errors"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

// AdminService handles privileged account provisioning.
type AdminService struct {
	store *repositories.Store
}

// NewAdminService creates an AdminService.
func NewAdminService(store *repositories.Store) *AdminService {
	return &AdminService{store: store}
}

// CreateAdmin creates an ADMIN account. There is no HTTP endpoint for this.
func (s *AdminService) CreateAdmin(ctx context.Context, displayName, email, password string) (models.User, error) {
	fields := map[string]string{}
	name, err := auth.NormalizeDisplayName(displayName)
	if err != nil {
		fields["display_name"] = err.Error()
	}
	normalizedEmail, err := auth.NormalizeEmail(email)
	if err != nil {
		fields["email"] = err.Error()
	}
	if err := auth.ValidatePassword(password); err != nil {
		fields["password"] = err.Error()
	}
	if len(fields) > 0 {
		return models.User{}, apperr.Validation(fields)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return models.User{}, apperr.Internal(err)
	}
	user, err := s.store.Auth().CreateUser(ctx, normalizedEmail, hash, name, models.RoleAdmin)
	if err != nil {
		if repositories.IsUniqueViolation(err) {
			return models.User{}, apperr.EmailInUse()
		}
		return models.User{}, apperr.Internal(err)
	}
	return user, nil
}

// AsAppError converts any error into an *apperr.Error, wrapping unknown errors.
func AsAppError(err error) *apperr.Error {
	if err == nil {
		return nil
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return apperr.Internal(err)
}
