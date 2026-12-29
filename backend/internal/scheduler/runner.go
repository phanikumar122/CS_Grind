// Package scheduler runs the daily 20:30 IST reminder batch and sends emails
// through an email.Sender with idempotent claiming, retries, and delivery logs.
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/email"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
)

const (
	// ReminderCron is the daily 20:30 Asia/Kolkata schedule.
	ReminderCron    = "30 20 * * *"
	scheduledHour   = 20
	scheduledMinute = 30

	maxSendAttempts = 3
	maxRetryWait    = 15 * time.Second
	maxErrorChars   = 400
)

// Options configures a Runner.
type Options struct {
	Store         *repositories.Store
	Sender        email.Sender
	BaseURL       string
	FromEmail     string
	CatchUpHour   int
	CatchUpMinute int
	Now           func() time.Time
	Sleep         func(context.Context, time.Duration) error
	Backoff       []time.Duration
	Logger        *slog.Logger
}

// Runner executes reminder batches.
type Runner struct {
	store         *repositories.Store
	sender        email.Sender
	baseURL       string
	fromEmail     string
	catchUpHour   int
	catchUpMinute int
	now           func() time.Time
	sleep         func(context.Context, time.Duration) error
	backoff       []time.Duration
	logger        *slog.Logger
}

// NewRunner creates a Runner with safe defaults.
func NewRunner(opts Options) *Runner {
	r := &Runner{
		store:         opts.Store,
		sender:        opts.Sender,
		baseURL:       strings.TrimRight(opts.BaseURL, "/"),
		fromEmail:     opts.FromEmail,
		catchUpHour:   opts.CatchUpHour,
		catchUpMinute: opts.CatchUpMinute,
		now:           opts.Now,
		sleep:         opts.Sleep,
		backoff:       opts.Backoff,
		logger:        opts.Logger,
	}
	if r.now == nil {
		r.now = time.Now
	}
	if r.sleep == nil {
		r.sleep = sleepWithContext
	}
	if r.backoff == nil {
		r.backoff = []time.Duration{2 * time.Second, 8 * time.Second}
	}
	if r.logger == nil {
		r.logger = slog.Default()
	}
	if r.catchUpHour == 0 && r.catchUpMinute == 0 {
		r.catchUpHour = 22
	}
	return r
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// ShouldCatchUp reports whether now is within today's scheduled-to-catch-up window.
func (r *Runner) ShouldCatchUp(now time.Time) bool {
	today := calendar.TodayIST(now)
	if calendar.PhaseForDate(today) != calendar.PhaseActive {
		return false
	}
	nowIST := now.In(calendar.IST)
	scheduled := time.Date(today.Year(), today.Month(), today.Day(), scheduledHour, scheduledMinute, 0, 0, calendar.IST)
	windowEnd := time.Date(today.Year(), today.Month(), today.Day(), r.catchUpHour, r.catchUpMinute, 0, 0, calendar.IST)
	return !nowIST.Before(scheduled) && !nowIST.After(windowEnd)
}

// CatchUpIfDue runs today's batch if the worker started inside the catch-up window.
func (r *Runner) CatchUpIfDue(ctx context.Context) (bool, error) {
	now := r.now()
	if !r.ShouldCatchUp(now) {
		return false, nil
	}
	return true, r.RunForDate(ctx, calendar.TodayIST(now))
}

// RunForNow runs the batch for the current IST date.
func (r *Runner) RunForNow(ctx context.Context) error {
	return r.RunForDate(ctx, calendar.TodayIST(r.now()))
}

type runStats struct {
	candidates int
	sent       int
	skipped    int
	failed     int
}

// RunForDate runs the reminder batch for an IST date in any year.
// A missing curriculum is tolerated: reminders fall back to generic
// DSA/Core CS task lines instead of failing the batch.
func (r *Runner) RunForDate(ctx context.Context, date time.Time) error {
	if r.store == nil || r.sender == nil {
		return errors.New("scheduler runner is not fully configured")
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayNumber, err := calendar.DayNumberForDate(date)
	if err != nil {
		return nil
	}

	schedules, err := r.store.Schedules().GetForDate(ctx, date)
	if err != nil {
		return fmt.Errorf("load schedules for %s: %w", date.Format(time.DateOnly), err)
	}
	var dsaFocus, coreFocus string
	for _, entry := range schedules {
		switch entry.Track {
		case models.TrackDSA:
			dsaFocus = focusLine(entry)
		case models.TrackCoreCS:
			coreFocus = focusLine(entry)
		}
	}

	var quoteText, quoteAuthor string
	quote, err := r.store.Quotes().GetByDayOfYear(ctx, date.YearDay())
	if err == nil {
		quoteText = quote.Text
		if quote.Author != nil {
			quoteAuthor = *quote.Author
		}
	} else if !repositories.IsNoRows(err) {
		return fmt.Errorf("load quote for %s: %w", date.Format(time.DateOnly), err)
	}

	candidates, err := r.store.Reminders().ListCandidates(ctx, date)
	if err != nil {
		return fmt.Errorf("list reminder candidates: %w", err)
	}

	scheduledFor := time.Date(date.Year(), date.Month(), date.Day(), scheduledHour, scheduledMinute, 0, 0, calendar.IST).UTC()
	stats := runStats{candidates: len(candidates)}
	baseURL := r.baseURL

	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		key := idempotencyKey(date, candidate.UserID)

		if candidate.DayCompleted {
			if err := r.store.Reminders().SkipCompleted(ctx, candidate.UserID, date, key, scheduledFor); err != nil {
				return fmt.Errorf("record completed-day skip for %s: %w", candidate.UserID, err)
			}
			stats.skipped++
			continue
		}

		claimed, err := r.store.Reminders().Claim(ctx, candidate.UserID, date, key, scheduledFor)
		if err != nil {
			if repositories.IsNoRows(err) {
				continue // already sent/skipped, leased, or out of attempts
			}
			return fmt.Errorf("claim reminder for %s: %w", candidate.UserID, err)
		}

		data := email.ReminderData{
			DisplayName:  candidate.DisplayName,
			DayNumber:    dayNumber,
			TotalDays:    calendar.DaysInYear(date.Year()),
			DateLabel:    date.Format("Mon, 2 Jan 2006"),
			Quote:        quoteText,
			QuoteAuthor:  quoteAuthor,
			DSAFocus:     dsaFocus,
			CoreFocus:    coreFocus,
			DashboardURL: baseURL + "/dashboard",
			SettingsURL:  baseURL + "/settings",
		}
		subject, htmlBody, textBody, err := email.RenderReminder(data)
		if err != nil {
			_ = r.store.Reminders().MarkFailed(ctx, claimed.ID, truncate(err.Error()))
			stats.failed++
			r.logger.ErrorContext(ctx, "render reminder failed", "user_id", candidate.UserID, "error", err)
			continue
		}

		msg := email.Message{
			From:           r.fromEmail,
			To:             candidate.Email,
			Subject:        subject,
			HTML:           htmlBody,
			Text:           textBody,
			IdempotencyKey: claimed.IdempotencyKey,
		}
		providerID, sendErr := r.sendWithRetry(ctx, msg)
		if sendErr != nil {
			if err := r.store.Reminders().MarkFailed(ctx, claimed.ID, truncate(sendErr.Error())); err != nil {
				r.logger.ErrorContext(ctx, "mark reminder failed", "user_id", candidate.UserID, "error", err)
			}
			stats.failed++
			r.logger.WarnContext(ctx, "reminder send failed",
				"user_id", candidate.UserID,
				"attempt_count", claimed.AttemptCount,
				"error", truncate(sendErr.Error()),
			)
			continue
		}

		if err := r.store.Reminders().MarkSent(ctx, claimed.ID, providerID); err != nil {
			// The provider accepted the message. The row stays leased and will
			// be retried only with the same idempotency key (no duplicate email).
			stats.failed++
			r.logger.ErrorContext(ctx, "mark reminder sent failed",
				"user_id", candidate.UserID,
				"provider_message_id", providerID,
				"error", err,
			)
			continue
		}
		stats.sent++
	}

	r.logger.InfoContext(ctx, "reminder batch finished",
		"date", date.Format(time.DateOnly),
		"candidates", stats.candidates,
		"sent", stats.sent,
		"skipped", stats.skipped,
		"failed", stats.failed,
	)
	return nil
}

func (r *Runner) sendWithRetry(ctx context.Context, msg email.Message) (string, error) {
	var lastErr error
	for attempt := 0; attempt < maxSendAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		providerID, err := r.sender.Send(ctx, msg)
		if err == nil {
			return providerID, nil
		}
		lastErr = err
		if !email.IsRetryable(err) || attempt >= len(r.backoff) {
			break
		}
		wait := r.backoff[attempt]
		if retryAfter := email.RetryAfter(err); retryAfter > wait {
			wait = retryAfter
		}
		if wait > maxRetryWait {
			wait = maxRetryWait
		}
		r.logger.DebugContext(ctx, "retrying reminder send",
			"attempt", attempt+1,
			"wait_ms", wait.Milliseconds(),
			"error", truncate(err.Error()),
		)
		if err := r.sleep(ctx, wait); err != nil {
			return "", err
		}
	}
	return "", lastErr
}

func focusLine(entry models.ScheduleEntry) string {
	return fmt.Sprintf("%s — %s (%s)", entry.TopicTitle, entry.SubtopicTitle, entry.SubjectName)
}

func idempotencyKey(date time.Time, userID uuid.UUID) string {
	return fmt.Sprintf("csgrind-daily-%s-%s", date.Format(time.DateOnly), userID.String())
}

func truncate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxErrorChars {
		return s
	}
	return s[:maxErrorChars] + "…"
}
