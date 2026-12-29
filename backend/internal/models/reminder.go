package models

import (
	"time"

	"github.com/google/uuid"
)

// ReminderPreference is a user's daily reminder setting. UpdatedAt is nil when
// no preference row exists (which is equivalent to disabled).
type ReminderPreference struct {
	Enabled   bool
	UpdatedAt *time.Time
}

// ReminderCandidate is a user eligible for the daily reminder.
type ReminderCandidate struct {
	UserID       uuid.UUID
	Email        string
	DisplayName  string
	DayCompleted bool
}

// Quote is a daily motivational quote.
type Quote struct {
	Text   string
	Author *string
}

// ClaimedReminder is a reminder log row claimed by the current worker.
type ClaimedReminder struct {
	ID             uuid.UUID
	AttemptCount   int
	IdempotencyKey string
}
