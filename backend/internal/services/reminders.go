package services

import (
	"context"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

// ReminderService exposes reminder preferences to the API. Delivery runs in
// the worker via internal/scheduler.
type ReminderService struct {
	store *repositories.Store
}

// NewReminderService creates a ReminderService.
func NewReminderService(store *repositories.Store) *ReminderService {
	return &ReminderService{store: store}
}

// Preference returns the user's reminder setting; absence means disabled.
func (s *ReminderService) Preference(ctx context.Context, userID uuid.UUID) (models.ReminderPreference, error) {
	pref, err := s.store.Reminders().GetPreference(ctx, userID)
	if err != nil {
		if repositories.IsNoRows(err) {
			return models.ReminderPreference{Enabled: false}, nil
		}
		return models.ReminderPreference{}, apperr.Internal(err)
	}
	return pref, nil
}

// SetPreference enables or disables daily reminders.
func (s *ReminderService) SetPreference(ctx context.Context, userID uuid.UUID, enabled bool) (models.ReminderPreference, error) {
	pref, err := s.store.Reminders().UpsertPreference(ctx, userID, enabled)
	if err != nil {
		return models.ReminderPreference{}, apperr.Internal(err)
	}
	return pref, nil
}
