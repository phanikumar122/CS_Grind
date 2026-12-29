package models

import (
	"time"

	"github.com/google/uuid"
)

// Completion is one user's task state for one IST calendar day.
type Completion struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	ScheduleDate    time.Time
	DSACompletedAt  *time.Time
	CoreCompletedAt *time.Time
	CompletedAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// DSACompleted reports whether the DSA task is marked complete.
func (c Completion) DSACompleted() bool { return c.DSACompletedAt != nil }

// CoreCompleted reports whether the Core CS task is marked complete.
func (c Completion) CoreCompleted() bool { return c.CoreCompletedAt != nil }

// DayCompleted reports whether both tasks are complete.
func (c Completion) DayCompleted() bool { return c.CompletedAt != nil }

// Streak is the cached streak summary stored in the streaks table.
type Streak struct {
	UserID             uuid.UUID
	CurrentStreak      int
	LongestStreak      int
	TotalCompletedDays int
	LastCompletedDate  *time.Time
}

// ProgressCounts are the completion counts used for progress percentages.
type ProgressCounts struct {
	DSACompletedDays    int
	CoreCSCompletedDays int
	CompletedDays       int
}

// CalendarEntry is one day's completion state in the activity calendar.
type CalendarEntry struct {
	ScheduleDate    time.Time
	DSACompletedAt  *time.Time
	CoreCompletedAt *time.Time
	CompletedAt     *time.Time
}
