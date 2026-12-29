package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"csgrind/backend/internal/db/sqlc"
	"csgrind/backend/internal/models"
)

// WhiteboardRepository owns whiteboard persistence.
type WhiteboardRepository struct {
	q *sqlc.Queries
}

// Whiteboards returns whiteboard queries bound to this store.
func (s *Store) Whiteboards() *WhiteboardRepository { return &WhiteboardRepository{q: s.q} }

// List returns a user's whiteboard metadata with optional filters.
func (r *WhiteboardRepository) List(ctx context.Context, userID uuid.UUID, subjectID, topicID *uuid.UUID, search string) ([]models.WhiteboardSummary, error) {
	params := sqlc.ListWhiteboardsParams{
		UserID:    userID,
		SubjectID: subjectID,
		TopicID:   topicID,
	}
	if search != "" {
		params.Search = &search
	}
	rows, err := r.q.ListWhiteboards(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list whiteboards: %w", err)
	}
	items := make([]models.WhiteboardSummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, models.WhiteboardSummary{
			ID:            row.ID,
			Title:         row.Title,
			SubjectID:     row.SubjectID,
			TopicID:       row.TopicID,
			SubtopicID:    row.SubtopicID,
			SubjectName:   row.SubjectName,
			TopicTitle:    row.TopicTitle,
			SubtopicTitle: row.SubtopicTitle,
			SceneVersion:  int(row.SceneVersion),
			CreatedAt:     row.CreatedAt.Time,
			UpdatedAt:     row.UpdatedAt.Time,
		})
	}
	return items, nil
}

func mapWhiteboard(row sqlc.Whiteboard) models.Whiteboard {
	return models.Whiteboard{
		ID:           row.ID,
		UserID:       row.UserID,
		Title:        row.Title,
		SubjectID:    row.SubjectID,
		TopicID:      row.TopicID,
		SubtopicID:   row.SubtopicID,
		Scene:        row.Scene,
		SceneVersion: int(row.SceneVersion),
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}
}

// Create inserts an empty whiteboard for a user.
func (r *WhiteboardRepository) Create(ctx context.Context, userID uuid.UUID, title string, subjectID, topicID, subtopicID *uuid.UUID) (models.Whiteboard, error) {
	row, err := r.q.CreateWhiteboard(ctx, sqlc.CreateWhiteboardParams{
		UserID:     userID,
		Title:      title,
		SubjectID:  subjectID,
		TopicID:    topicID,
		SubtopicID: subtopicID,
	})
	if err != nil {
		return models.Whiteboard{}, fmt.Errorf("create whiteboard: %w", err)
	}
	return mapWhiteboard(row), nil
}

// Get returns a whiteboard owned by userID, or pgx.ErrNoRows.
func (r *WhiteboardRepository) Get(ctx context.Context, userID, id uuid.UUID) (models.Whiteboard, error) {
	row, err := r.q.GetWhiteboard(ctx, sqlc.GetWhiteboardParams{ID: id, UserID: userID})
	if err != nil {
		return models.Whiteboard{}, fmt.Errorf("get whiteboard: %w", err)
	}
	return mapWhiteboard(row), nil
}

// Update writes the full whiteboard state conditionally on the current version.
func (r *WhiteboardRepository) Update(ctx context.Context, userID, id uuid.UUID, title string, subjectID, topicID, subtopicID *uuid.UUID, scene []byte, expectedVersion int) (models.Whiteboard, error) {
	row, err := r.q.UpdateWhiteboard(ctx, sqlc.UpdateWhiteboardParams{
		Title:           title,
		SubjectID:       subjectID,
		TopicID:         topicID,
		SubtopicID:      subtopicID,
		Scene:           scene,
		ID:              id,
		UserID:          userID,
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return models.Whiteboard{}, fmt.Errorf("update whiteboard: %w", err)
	}
	return mapWhiteboard(row), nil
}

// Delete removes a whiteboard owned by userID and returns the affected row count.
func (r *WhiteboardRepository) Delete(ctx context.Context, userID, id uuid.UUID) (int64, error) {
	n, err := r.q.DeleteWhiteboard(ctx, sqlc.DeleteWhiteboardParams{ID: id, UserID: userID})
	if err != nil {
		return 0, fmt.Errorf("delete whiteboard: %w", err)
	}
	return n, nil
}

// TopicSubject returns the subject ID for a topic.
func (r *WhiteboardRepository) TopicSubject(ctx context.Context, topicID uuid.UUID) (uuid.UUID, error) {
	id, err := r.q.GetTopicSubject(ctx, topicID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("get topic subject: %w", err)
	}
	return id, nil
}

// SubtopicTopic returns the topic ID for a subtopic.
func (r *WhiteboardRepository) SubtopicTopic(ctx context.Context, subtopicID uuid.UUID) (uuid.UUID, error) {
	id, err := r.q.GetSubtopicTopic(ctx, subtopicID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("get subtopic topic: %w", err)
	}
	return id, nil
}

// SubjectExists reports whether a subject ID exists.
func (r *WhiteboardRepository) SubjectExists(ctx context.Context, subjectID uuid.UUID) (bool, error) {
	exists, err := r.q.SubjectExists(ctx, subjectID)
	if err != nil {
		return false, fmt.Errorf("check subject exists: %w", err)
	}
	return exists, nil
}
