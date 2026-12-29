package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// CurriculumRepository contains SQL-backed curriculum and metadata operations.
type CurriculumRepository struct {
	q *sqlc.Queries
}

// UpsertSubject inserts or updates a subject by code and returns its ID.
func (r *CurriculumRepository) UpsertSubject(ctx context.Context, in models.SubjectSeed) (uuid.UUID, error) {
	id, err := r.q.UpsertSubject(ctx, sqlc.UpsertSubjectParams{
		Track:        sqlc.StudyTrack(in.Track),
		Code:         in.Code,
		Name:         in.Name,
		Slug:         in.Slug,
		Description:  in.Description,
		DisplayOrder: in.DisplayOrder,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert subject %q: %w", in.Code, err)
	}
	return id, nil
}

// UpsertTopic inserts or updates a topic by (subject, slug) and returns its ID.
func (r *CurriculumRepository) UpsertTopic(ctx context.Context, subjectID uuid.UUID, in models.TopicSeed) (uuid.UUID, error) {
	objectives := in.LearningObjectives
	if objectives == nil {
		objectives = []string{}
	}
	id, err := r.q.UpsertTopic(ctx, sqlc.UpsertTopicParams{
		SubjectID:          subjectID,
		Title:              in.Title,
		Slug:               in.Slug,
		Description:        in.Description,
		Difficulty:         sqlc.DifficultyLevel(in.Difficulty),
		EstimatedMinutes:   in.EstimatedMinutes,
		LearningObjectives: objectives,
		DisplayOrder:       in.DisplayOrder,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert topic %q: %w", in.Slug, err)
	}
	return id, nil
}

// UpsertSubtopic inserts or updates a subtopic by (topic, slug) and returns its ID.
func (r *CurriculumRepository) UpsertSubtopic(ctx context.Context, topicID uuid.UUID, in models.SubtopicSeed) (uuid.UUID, error) {
	objectives := in.LearningObjectives
	if objectives == nil {
		objectives = []string{}
	}
	var difficulty *sqlc.DifficultyLevel
	if in.Difficulty != "" {
		d := sqlc.DifficultyLevel(in.Difficulty)
		difficulty = &d
	}
	id, err := r.q.UpsertSubtopic(ctx, sqlc.UpsertSubtopicParams{
		TopicID:            topicID,
		Title:              in.Title,
		Slug:               in.Slug,
		Description:        in.Description,
		LearningObjectives: objectives,
		Difficulty:         difficulty,
		EstimatedMinutes:   in.EstimatedMinutes,
		DisplayOrder:       in.DisplayOrder,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert subtopic %q: %w", in.Slug, err)
	}
	return id, nil
}

// UpsertDailySchedule inserts or updates one track/day schedule row.
func (r *CurriculumRepository) UpsertDailySchedule(ctx context.Context, in models.DailyScheduleSeed) (uuid.UUID, error) {
	id, err := r.q.UpsertDailySchedule(ctx, sqlc.UpsertDailyScheduleParams{
		Track:         sqlc.StudyTrack(in.Track),
		DayNumber:     in.DayNumber,
		ScheduledDate: pgtype.Date{Time: in.ScheduledDate, Valid: true},
		TopicID:       in.TopicID,
		SubtopicID:    in.SubtopicID,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert %s day %d: %w", in.Track, in.DayNumber, err)
	}
	return id, nil
}

// UpsertQuote inserts or updates one quote slot.
func (r *CurriculumRepository) UpsertQuote(ctx context.Context, in models.QuoteSeed) error {
	err := r.q.UpsertQuote(ctx, sqlc.UpsertQuoteParams{
		DayOfYear: in.DayOfYear,
		Quote:     in.Quote,
		Author:    in.Author,
	})
	if err != nil {
		return fmt.Errorf("upsert quote for day %d: %w", in.DayOfYear, err)
	}
	return nil
}

// UpsertMetadata stores a JSON value under a metadata key.
func (r *CurriculumRepository) UpsertMetadata(ctx context.Context, key string, value []byte) error {
	if err := r.q.UpsertMetadata(ctx, sqlc.UpsertMetadataParams{Key: key, Value: value}); err != nil {
		return fmt.Errorf("upsert metadata %q: %w", key, err)
	}
	return nil
}

// GetMetadata reads a metadata value. It returns pgx.ErrNoRows when absent.
func (r *CurriculumRepository) GetMetadata(ctx context.Context, key string) ([]byte, error) {
	value, err := r.q.GetMetadata(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("get metadata %q: %w", key, err)
	}
	return value, nil
}

// CountSchedulesByTrack returns how many schedule rows exist for a track.
func (r *CurriculumRepository) CountSchedulesByTrack(ctx context.Context, track models.Track) (int64, error) {
	count, err := r.q.CountSchedulesByTrack(ctx, sqlc.StudyTrack(track))
	if err != nil {
		return 0, fmt.Errorf("count schedules for %s: %w", track, err)
	}
	return count, nil
}

// ListScheduleDaysByTrack returns all schedule days for a track ordered by day.
func (r *CurriculumRepository) ListScheduleDaysByTrack(ctx context.Context, track models.Track) ([]models.ScheduleDay, error) {
	rows, err := r.q.ListScheduleDaysByTrack(ctx, sqlc.StudyTrack(track))
	if err != nil {
		return nil, fmt.Errorf("list schedules for %s: %w", track, err)
	}
	days := make([]models.ScheduleDay, 0, len(rows))
	for _, row := range rows {
		if !row.ScheduledDate.Valid {
			return nil, fmt.Errorf("schedule %s day %d has an invalid date", track, row.DayNumber)
		}
		days = append(days, models.ScheduleDay{
			DayNumber:     row.DayNumber,
			ScheduledDate: civilDate(row.ScheduledDate.Time),
			TopicID:       row.TopicID,
			SubtopicID:    row.SubtopicID,
		})
	}
	return days, nil
}

// CountQuotes returns how many quote slots exist.
func (r *CurriculumRepository) CountQuotes(ctx context.Context) (int64, error) {
	count, err := r.q.CountQuotes(ctx)
	if err != nil {
		return 0, fmt.Errorf("count quotes: %w", err)
	}
	return count, nil
}

// civilDate strips any time-of-day and location so dates compare as YYYY-MM-DD.
func civilDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
