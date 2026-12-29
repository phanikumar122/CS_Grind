package services

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/whiteboard"
)

const maxWhiteboardTitleLength = 160

// WhiteboardService owns whiteboard CRUD, ownership checks, associations, and
// scene validation.
type WhiteboardService struct {
	store *repositories.Store
}

// NewWhiteboardService creates a WhiteboardService.
func NewWhiteboardService(store *repositories.Store) *WhiteboardService {
	return &WhiteboardService{store: store}
}

// ListWhiteboardsInput filters a user's whiteboards.
type ListWhiteboardsInput struct {
	SubjectID *uuid.UUID
	TopicID   *uuid.UUID
	Search    string
}

// CreateWhiteboardInput creates an empty whiteboard.
type CreateWhiteboardInput struct {
	Title      string
	SubjectID  *uuid.UUID
	TopicID    *uuid.UUID
	SubtopicID *uuid.UUID
}

// UpdateWhiteboardInput replaces the full whiteboard state.
type UpdateWhiteboardInput struct {
	Title           string
	SubjectID       *uuid.UUID
	TopicID         *uuid.UUID
	SubtopicID      *uuid.UUID
	Scene           []byte
	ExpectedVersion int
}

func normalizeWhiteboardTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	if title == "" {
		return "", apperr.Validation(map[string]string{"title": "title is required"})
	}
	if utf8.RuneCountInString(title) > maxWhiteboardTitleLength {
		return "", apperr.Validation(map[string]string{"title": "title must be at most 160 characters"})
	}
	if strings.IndexFunc(title, unicode.IsControl) >= 0 {
		return "", apperr.Validation(map[string]string{"title": "title must not contain control characters"})
	}
	return title, nil
}

// normalizeAssociations validates and fills subject/topic/subtopic consistency.
func (s *WhiteboardService) normalizeAssociations(ctx context.Context, subjectID, topicID, subtopicID *uuid.UUID) (*uuid.UUID, *uuid.UUID, *uuid.UUID, error) {
	if subtopicID != nil && topicID == nil {
		return nil, nil, nil, apperr.Validation(map[string]string{"topic_id": "a topic is required when a subtopic is selected"})
	}

	topicSubject := uuid.Nil
	if topicID != nil {
		id, err := s.store.Whiteboards().TopicSubject(ctx, *topicID)
		if err != nil {
			if repositories.IsNoRows(err) {
				return nil, nil, nil, apperr.Validation(map[string]string{"topic_id": "topic not found"})
			}
			return nil, nil, nil, apperr.Internal(err)
		}
		topicSubject = id
	}

	if subtopicID != nil {
		subtopicTopic, err := s.store.Whiteboards().SubtopicTopic(ctx, *subtopicID)
		if err != nil {
			if repositories.IsNoRows(err) {
				return nil, nil, nil, apperr.Validation(map[string]string{"subtopic_id": "subtopic not found"})
			}
			return nil, nil, nil, apperr.Internal(err)
		}
		if subtopicTopic != *topicID {
			return nil, nil, nil, apperr.Validation(map[string]string{"subtopic_id": "subtopic does not belong to the selected topic"})
		}
	}

	if topicID != nil {
		if subjectID == nil {
			subjectID = &topicSubject
		} else if *subjectID != topicSubject {
			return nil, nil, nil, apperr.Validation(map[string]string{"subject_id": "subject does not match the selected topic"})
		}
	} else if subjectID != nil {
		exists, err := s.store.Whiteboards().SubjectExists(ctx, *subjectID)
		if err != nil {
			return nil, nil, nil, apperr.Internal(err)
		}
		if !exists {
			return nil, nil, nil, apperr.Validation(map[string]string{"subject_id": "subject not found"})
		}
	}

	return subjectID, topicID, subtopicID, nil
}

// List returns the user's whiteboard metadata.
func (s *WhiteboardService) List(ctx context.Context, userID uuid.UUID, in ListWhiteboardsInput) ([]models.WhiteboardSummary, error) {
	search := strings.TrimSpace(in.Search)
	if utf8.RuneCountInString(search) > 100 {
		return nil, apperr.Validation(map[string]string{"q": "search must be at most 100 characters"})
	}
	items, err := s.store.Whiteboards().List(ctx, userID, in.SubjectID, in.TopicID, search)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return items, nil
}

// Options returns the curriculum tree for association pickers.
func (s *WhiteboardService) Options(ctx context.Context) ([]models.SubjectOption, error) {
	options, err := s.store.Schedules().ListCurriculumOptions(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return options, nil
}

// Create inserts an empty whiteboard.
func (s *WhiteboardService) Create(ctx context.Context, userID uuid.UUID, in CreateWhiteboardInput) (models.Whiteboard, error) {
	title, err := normalizeWhiteboardTitle(in.Title)
	if err != nil {
		return models.Whiteboard{}, err
	}
	subjectID, topicID, subtopicID, err := s.normalizeAssociations(ctx, in.SubjectID, in.TopicID, in.SubtopicID)
	if err != nil {
		return models.Whiteboard{}, err
	}
	board, err := s.store.Whiteboards().Create(ctx, userID, title, subjectID, topicID, subtopicID)
	if err != nil {
		if repositories.IsForeignKeyViolation(err) {
			return models.Whiteboard{}, apperr.Validation(map[string]string{"topic_id": "one or more associations no longer exist"})
		}
		return models.Whiteboard{}, apperr.Internal(err)
	}
	return board, nil
}

// Get loads one whiteboard owned by userID.
func (s *WhiteboardService) Get(ctx context.Context, userID, id uuid.UUID) (models.Whiteboard, error) {
	board, err := s.store.Whiteboards().Get(ctx, userID, id)
	if err != nil {
		if repositories.IsNoRows(err) {
			return models.Whiteboard{}, apperr.NotFound("Whiteboard not found.")
		}
		return models.Whiteboard{}, apperr.Internal(err)
	}
	return board, nil
}

// Update replaces title, associations, and scene, using optimistic concurrency.
func (s *WhiteboardService) Update(ctx context.Context, userID, id uuid.UUID, in UpdateWhiteboardInput) (models.Whiteboard, error) {
	title, err := normalizeWhiteboardTitle(in.Title)
	if err != nil {
		return models.Whiteboard{}, err
	}
	if in.ExpectedVersion < 1 {
		return models.Whiteboard{}, apperr.Validation(map[string]string{"expected_version": "expected_version must be positive"})
	}
	scene, err := whiteboard.SanitizeScene(in.Scene)
	if err != nil {
		return models.Whiteboard{}, apperr.Validation(map[string]string{"scene": err.Error()})
	}
	subjectID, topicID, subtopicID, err := s.normalizeAssociations(ctx, in.SubjectID, in.TopicID, in.SubtopicID)
	if err != nil {
		return models.Whiteboard{}, err
	}

	current, err := s.store.Whiteboards().Get(ctx, userID, id)
	if err != nil {
		if repositories.IsNoRows(err) {
			return models.Whiteboard{}, apperr.NotFound("Whiteboard not found.")
		}
		return models.Whiteboard{}, apperr.Internal(err)
	}
	if current.SceneVersion != in.ExpectedVersion {
		return models.Whiteboard{}, apperr.Conflict(apperr.CodeWBVersionConflict,
			"This whiteboard was updated elsewhere. Reload it before saving.",
			map[string]any{"current_version": current.SceneVersion})
	}

	updated, err := s.store.Whiteboards().Update(ctx, userID, id, title, subjectID, topicID, subtopicID, scene, in.ExpectedVersion)
	if err != nil {
		if repositories.IsNoRows(err) {
			latest, getErr := s.store.Whiteboards().Get(ctx, userID, id)
			if getErr != nil {
				if repositories.IsNoRows(getErr) {
					return models.Whiteboard{}, apperr.NotFound("Whiteboard not found.")
				}
				return models.Whiteboard{}, apperr.Internal(getErr)
			}
			return models.Whiteboard{}, apperr.Conflict(apperr.CodeWBVersionConflict,
				"This whiteboard was updated elsewhere. Reload it before saving.",
				map[string]any{"current_version": latest.SceneVersion})
		}
		if repositories.IsForeignKeyViolation(err) {
			return models.Whiteboard{}, apperr.Validation(map[string]string{"topic_id": "one or more associations no longer exist"})
		}
		return models.Whiteboard{}, apperr.Internal(err)
	}
	return updated, nil
}

// Delete removes a whiteboard owned by userID.
func (s *WhiteboardService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := s.store.Whiteboards().Delete(ctx, userID, id)
	if err != nil {
		return apperr.Internal(err)
	}
	if n == 0 {
		return apperr.NotFound("Whiteboard not found.")
	}
	return nil
}
