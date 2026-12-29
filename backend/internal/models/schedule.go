package models

import (
	"time"

	"github.com/google/uuid"
)

// ScheduleEntry is a fully joined daily schedule row.
type ScheduleEntry struct {
	ScheduledDate time.Time
	DayNumber     int16
	Track         Track

	SubjectID   uuid.UUID
	SubjectCode string
	SubjectName string
	SubjectSlug string

	TopicID               uuid.UUID
	TopicTitle            string
	TopicSlug             string
	TopicDescription      string
	TopicDifficulty       Difficulty
	TopicEstimatedMinutes *int16
	TopicObjectives       []string

	SubtopicID               uuid.UUID
	SubtopicTitle            string
	SubtopicSlug             string
	SubtopicDescription      string
	SubtopicDifficulty       *Difficulty
	SubtopicEstimatedMinutes *int16
	SubtopicObjectives       []string
}

// EffectiveDifficulty returns the subtopic override or the topic difficulty.
func (e ScheduleEntry) EffectiveDifficulty() Difficulty {
	if e.SubtopicDifficulty != nil {
		return *e.SubtopicDifficulty
	}
	return e.TopicDifficulty
}

// EffectiveEstimatedMinutes returns the subtopic override or the topic value.
func (e ScheduleEntry) EffectiveEstimatedMinutes() *int16 {
	if e.SubtopicEstimatedMinutes != nil {
		return e.SubtopicEstimatedMinutes
	}
	return e.TopicEstimatedMinutes
}

// ResourceSummary is an approved resource attached to a schedule entry.
type ResourceSummary struct {
	Provider    string
	Kind        string
	Author      string
	Note        string
	CheckedAt   *time.Time
	Scope       string
	ID          uuid.UUID
	Title       string
	URL         string
	Description string
	Category    *string
}

// SubjectOption, TopicOption and SubtopicOption form the curriculum tree used
// by whiteboard association pickers. They contain no user progress.
type SubjectOption struct {
	ID     uuid.UUID
	Track  Track
	Code   string
	Name   string
	Slug   string
	Topics []TopicOption
}

type TopicOption struct {
	ID        uuid.UUID
	Title     string
	Slug      string
	Subtopics []SubtopicOption
}

type SubtopicOption struct {
	ID    uuid.UUID
	Title string
	Slug  string
}

// RoadmapEntry is one track's daily unit in the full-year roadmap.
type RoadmapEntry struct {
	Resources        []ResourceSummary
	Track            Track
	SubjectCode      string
	SubjectName      string
	TopicTitle       string
	TopicSlug        string
	SubtopicTitle    string
	SubtopicSlug     string
	Difficulty       Difficulty
	EstimatedMinutes *int16
}

// RoadmapDay groups the two tracks for one program day.
type RoadmapDay struct {
	DayNumber     int
	ScheduledDate time.Time
	DSA           *RoadmapEntry
	Core          *RoadmapEntry
}
