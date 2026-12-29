package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// ProgressRepository owns completions, streak cache, and progress reads.
type ProgressRepository struct {
	q *sqlc.Queries
}

// Progress returns progress queries bound to this store.
func (s *Store) Progress() *ProgressRepository { return &ProgressRepository{q: s.q} }

func mapCompletion(row sqlc.DailyCompletion) models.Completion {
	return models.Completion{
		ID:              row.ID,
		UserID:          row.UserID,
		ScheduleDate:    civilDate(row.ScheduleDate.Time),
		DSACompletedAt:  timestampPtr(row.DsaCompletedAt),
		CoreCompletedAt: timestampPtr(row.CoreCompletedAt),
		CompletedAt:     timestampPtr(row.CompletedAt),
		CreatedAt:       row.CreatedAt.Time,
		UpdatedAt:       row.UpdatedAt.Time,
	}
}

// GetCompletion returns a user's completion row for a date, or pgx.ErrNoRows.
func (r *ProgressRepository) GetCompletion(ctx context.Context, userID uuid.UUID, date time.Time) (models.Completion, error) {
	row, err := r.q.GetDailyCompletion(ctx, sqlc.GetDailyCompletionParams{
		UserID:       userID,
		ScheduleDate: dateParam(date),
	})
	if err != nil {
		return models.Completion{}, fmt.Errorf("get daily completion: %w", err)
	}
	return mapCompletion(row), nil
}

// SetCompletion atomically applies the desired booleans for both tasks.
func (r *ProgressRepository) SetCompletion(ctx context.Context, userID uuid.UUID, date time.Time, dsaCompleted, coreCompleted bool) (models.Completion, error) {
	row, err := r.q.SetDailyCompletion(ctx, sqlc.SetDailyCompletionParams{
		UserID:        userID,
		ScheduleDate:  dateParam(date),
		DsaCompleted:  dsaCompleted,
		CoreCompleted: coreCompleted,
	})
	if err != nil {
		return models.Completion{}, fmt.Errorf("set daily completion: %w", err)
	}
	return mapCompletion(row), nil
}

// ListCompletedDates returns dates where both tasks were complete, ascending.
func (r *ProgressRepository) ListCompletedDates(ctx context.Context, userID uuid.UUID) ([]time.Time, error) {
	rows, err := r.q.ListCompletedDatesByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list completed dates: %w", err)
	}
	dates := make([]time.Time, 0, len(rows))
	for _, row := range rows {
		if !row.Valid {
			continue
		}
		dates = append(dates, civilDate(row.Time))
	}
	return dates, nil
}

// UpsertStreak writes the recomputed streak summary.
func (r *ProgressRepository) UpsertStreak(ctx context.Context, userID uuid.UUID, s models.Streak) error {
	err := r.q.UpsertStreak(ctx, sqlc.UpsertStreakParams{
		UserID:             userID,
		CurrentStreak:      int32(s.CurrentStreak),
		LongestStreak:      int32(s.LongestStreak),
		TotalCompletedDays: int32(s.TotalCompletedDays),
		LastCompletedDate:  dateParamPtr(s.LastCompletedDate),
	})
	if err != nil {
		return fmt.Errorf("upsert streak: %w", err)
	}
	return nil
}

// GetStreak returns the cached streak, or pgx.ErrNoRows.
func (r *ProgressRepository) GetStreak(ctx context.Context, userID uuid.UUID) (models.Streak, error) {
	row, err := r.q.GetStreakByUser(ctx, userID)
	if err != nil {
		return models.Streak{}, fmt.Errorf("get streak: %w", err)
	}
	return models.Streak{
		UserID:             row.UserID,
		CurrentStreak:      int(row.CurrentStreak),
		LongestStreak:      int(row.LongestStreak),
		TotalCompletedDays: int(row.TotalCompletedDays),
		LastCompletedDate:  datePtr(row.LastCompletedDate),
	}, nil
}

// GetCounts returns DSA/Core/complete-day counts for a user.
func (r *ProgressRepository) GetCounts(ctx context.Context, userID uuid.UUID, year int) (models.ProgressCounts, error) {
	row, err := r.q.GetProgressCountsByUser(ctx, sqlc.GetProgressCountsByUserParams{UserID: userID, YearStart: dateParam(calendar.YearStart(year)), NextYearStart: dateParam(calendar.YearStart(year + 1))})
	if err != nil {
		return models.ProgressCounts{}, fmt.Errorf("get progress counts: %w", err)
	}
	return models.ProgressCounts{
		DSACompletedDays:    int(row.DsaCompletedDays),
		CoreCSCompletedDays: int(row.CoreCsCompletedDays),
		CompletedDays:       int(row.CompletedDays),
	}, nil
}

// ListCalendar returns every completion row for a user, ordered by date.
func (r *ProgressRepository) ListCalendar(ctx context.Context, userID uuid.UUID, year int) ([]models.CalendarEntry, error) {
	rows, err := r.q.ListCompletionCalendarByUser(ctx, sqlc.ListCompletionCalendarByUserParams{UserID: userID, YearStart: dateParam(calendar.YearStart(year)), NextYearStart: dateParam(calendar.YearStart(year + 1))})
	if err != nil {
		return nil, fmt.Errorf("list completion calendar: %w", err)
	}
	entries := make([]models.CalendarEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, models.CalendarEntry{
			ScheduleDate:    civilDate(row.ScheduleDate.Time),
			DSACompletedAt:  timestampPtr(row.DsaCompletedAt),
			CoreCompletedAt: timestampPtr(row.CoreCompletedAt),
			CompletedAt:     timestampPtr(row.CompletedAt),
		})
	}
	return entries, nil
}
