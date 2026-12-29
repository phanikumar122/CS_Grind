// Package models contains domain types shared across services and repositories.
package models

import (
	"time"

	"github.com/google/uuid"
)

// Track identifies one of the two daily study tracks.
type Track string

const (
	TrackDSA    Track = "DSA"
	TrackCoreCS Track = "CORE_CS"
)

// Valid reports whether the track is a known value.
func (t Track) Valid() bool {
	return t == TrackDSA || t == TrackCoreCS
}

// Difficulty is the effort level attached to a topic or subtopic.
type Difficulty string

const (
	DifficultyEasy   Difficulty = "EASY"
	DifficultyMedium Difficulty = "MEDIUM"
	DifficultyHard   Difficulty = "HARD"
)

// Valid reports whether the difficulty is a known value.
func (d Difficulty) Valid() bool {
	return d == DifficultyEasy || d == DifficultyMedium || d == DifficultyHard
}

// SubjectSeed is a subject to upsert from seed content.
type SubjectSeed struct {
	Track        Track
	Code         string
	Name         string
	Slug         string
	Description  string
	DisplayOrder int16
}

// TopicSeed is a topic to upsert under a subject.
type TopicSeed struct {
	Title              string
	Slug               string
	Description        string
	Difficulty         Difficulty
	EstimatedMinutes   *int16
	LearningObjectives []string
	DisplayOrder       int16
}

// SubtopicSeed is a subtopic to upsert under a topic. An empty Difficulty
// inherits the parent topic's difficulty.
type SubtopicSeed struct {
	Title              string
	Slug               string
	Description        string
	LearningObjectives []string
	Difficulty         Difficulty
	EstimatedMinutes   *int16
	DisplayOrder       int16
}

// DailyScheduleSeed is one scheduled study day for one track.
type DailyScheduleSeed struct {
	Track         Track
	DayNumber     int16
	ScheduledDate time.Time // civil date at 00:00 UTC
	TopicID       uuid.UUID
	SubtopicID    uuid.UUID
}

// QuoteSeed is one motivational quote assigned to a day-of-year slot.
type QuoteSeed struct {
	DayOfYear int16
	Quote     string
	Author    *string
}

// ScheduleDay is a persisted schedule row.
type ScheduleDay struct {
	DayNumber     int16
	ScheduledDate time.Time // civil date at 00:00 UTC
	TopicID       uuid.UUID
	SubtopicID    uuid.UUID
}
