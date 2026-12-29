package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// ReminderRepository owns reminder preferences, candidates, and logs.
type ReminderRepository struct {
	q *sqlc.Queries
}

// Reminders returns reminder queries bound to this store.
func (s *Store) Reminders() *ReminderRepository { return &ReminderRepository{q: s.q} }

// GetPreference returns a user's reminder preference, or pgx.ErrNoRows if absent.
func (r *ReminderRepository) GetPreference(ctx context.Context, userID uuid.UUID) (models.ReminderPreference, error) {
	row, err := r.q.GetReminderPreference(ctx, userID)
	if err != nil {
		return models.ReminderPreference{}, fmt.Errorf("get reminder preference: %w", err)
	}
	return models.ReminderPreference{Enabled: row.Enabled, UpdatedAt: timestampPtr(row.UpdatedAt)}, nil
}

// UpsertPreference sets enabled and returns the stored preference.
func (r *ReminderRepository) UpsertPreference(ctx context.Context, userID uuid.UUID, enabled bool) (models.ReminderPreference, error) {
	row, err := r.q.UpsertReminderPreference(ctx, sqlc.UpsertReminderPreferenceParams{UserID: userID, Enabled: enabled})
	if err != nil {
		return models.ReminderPreference{}, fmt.Errorf("upsert reminder preference: %w", err)
	}
	return models.ReminderPreference{Enabled: row.Enabled, UpdatedAt: timestampPtr(row.UpdatedAt)}, nil
}

// ListCandidates returns active users with reminders enabled for a date.
func (r *ReminderRepository) ListCandidates(ctx context.Context, date time.Time) ([]models.ReminderCandidate, error) {
	rows, err := r.q.ListReminderCandidates(ctx, dateParam(date))
	if err != nil {
		return nil, fmt.Errorf("list reminder candidates: %w", err)
	}
	candidates := make([]models.ReminderCandidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, models.ReminderCandidate{
			UserID:       row.ID,
			Email:        row.Email,
			DisplayName:  row.DisplayName,
			DayCompleted: row.DayCompleted,
		})
	}
	return candidates, nil
}

// SkipCompleted records a completed-day skip without duplicating an existing log.
func (r *ReminderRepository) SkipCompleted(ctx context.Context, userID uuid.UUID, date time.Time, idempotencyKey string, scheduledFor time.Time) error {
	err := r.q.SkipCompletedReminder(ctx, sqlc.SkipCompletedReminderParams{
		UserID:         userID,
		ReminderDate:   dateParam(date),
		IdempotencyKey: idempotencyKey,
		ScheduledFor:   timestampParam(scheduledFor),
	})
	if err != nil {
		return fmt.Errorf("skip completed reminder: %w", err)
	}
	return nil
}

// Claim atomically takes ownership of a new or retryable reminder row.
// It returns pgx.ErrNoRows when the reminder was already sent/skipped or is
// currently leased by another worker.
func (r *ReminderRepository) Claim(ctx context.Context, userID uuid.UUID, date time.Time, idempotencyKey string, scheduledFor time.Time) (models.ClaimedReminder, error) {
	row, err := r.q.ClaimReminder(ctx, sqlc.ClaimReminderParams{
		UserID:         userID,
		ReminderDate:   dateParam(date),
		IdempotencyKey: idempotencyKey,
		ScheduledFor:   timestampParam(scheduledFor),
	})
	if err != nil {
		return models.ClaimedReminder{}, fmt.Errorf("claim reminder: %w", err)
	}
	return models.ClaimedReminder{ID: row.ID, AttemptCount: int(row.AttemptCount), IdempotencyKey: row.IdempotencyKey}, nil
}

// MarkSent records a successful provider send.
func (r *ReminderRepository) MarkSent(ctx context.Context, id uuid.UUID, providerMessageID string) error {
	var providerID *string
	if providerMessageID != "" {
		providerID = &providerMessageID
	}
	n, err := r.q.MarkReminderSent(ctx, sqlc.MarkReminderSentParams{ID: id, ProviderMessageID: providerID})
	if err != nil {
		return fmt.Errorf("mark reminder sent: %w", err)
	}
	if n != 1 {
		return fmt.Errorf("mark reminder sent: updated %d rows, want 1", n)
	}
	return nil
}

// MarkFailed records a failed send attempt.
func (r *ReminderRepository) MarkFailed(ctx context.Context, id uuid.UUID, errorMessage string) error {
	n, err := r.q.MarkReminderFailed(ctx, sqlc.MarkReminderFailedParams{ID: id, ErrorMessage: &errorMessage})
	if err != nil {
		return fmt.Errorf("mark reminder failed: %w", err)
	}
	if n != 1 {
		return fmt.Errorf("mark reminder failed: updated %d rows, want 1", n)
	}
	return nil
}
