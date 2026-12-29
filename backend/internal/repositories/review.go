package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

type Catchup struct {
	Date        time.Time
	Track       models.Track
	CompletedAt time.Time
}

func (s *Store) ListCatchups(ctx context.Context, id uuid.UUID) ([]Catchup, error) {
	rows, err := s.q.ListCatchups(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]Catchup, 0, len(rows))
	for _, r := range rows {
		out = append(out, Catchup{civilDate(r.ScheduleDate.Time), models.Track(r.Track), r.CompletedAt.Time})
	}
	return out, nil
}
func (s *Store) SetCatchup(ctx context.Context, id uuid.UUID, date time.Time, track models.Track, done bool) error {
	if done {
		return s.q.SetCatchup(ctx, sqlc.SetCatchupParams{UserID: id, ScheduleDate: dateParam(date), Track: sqlc.StudyTrack(track)})
	}
	return s.q.DeleteCatchup(ctx, sqlc.DeleteCatchupParams{UserID: id, ScheduleDate: dateParam(date), Track: sqlc.StudyTrack(track)})
}
func (s *Store) WeeklyReflection(ctx context.Context, id uuid.UUID, start time.Time) (string, error) {
	text, err := s.q.GetWeeklyReflection(ctx, sqlc.GetWeeklyReflectionParams{UserID: id, WeekStart: dateParam(start)})
	if IsNoRows(err) {
		return "", nil
	}
	return text, err
}
func (s *Store) SaveReflection(ctx context.Context, id uuid.UUID, start time.Time, text string) error {
	return s.q.SaveWeeklyReflection(ctx, sqlc.SaveWeeklyReflectionParams{UserID: id, WeekStart: dateParam(start), Reflection: text})
}
