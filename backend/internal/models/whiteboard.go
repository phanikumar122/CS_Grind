package models

import (
	"time"

	"github.com/google/uuid"
)

// WhiteboardSummary is list-view metadata for a whiteboard.
type WhiteboardSummary struct {
	ID            uuid.UUID
	Title         string
	SubjectID     *uuid.UUID
	TopicID       *uuid.UUID
	SubtopicID    *uuid.UUID
	SubjectName   *string
	TopicTitle    *string
	SubtopicTitle *string
	SceneVersion  int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Whiteboard is a full whiteboard record including its Excalidraw scene JSON.
type Whiteboard struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Title         string
	SubjectID     *uuid.UUID
	TopicID       *uuid.UUID
	SubtopicID    *uuid.UUID
	SubjectName   *string
	TopicTitle    *string
	SubtopicTitle *string
	Scene         []byte
	SceneVersion  int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
