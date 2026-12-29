package scheduler

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/email"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

type fakeSender struct {
	mu       sync.Mutex
	calls    int
	messages []email.Message
	respond  func(call int, msg email.Message) (string, error)
}

func (f *fakeSender) Send(_ context.Context, msg email.Message) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.messages = append(f.messages, msg)
	if f.respond != nil {
		return f.respond(f.calls, msg)
	}
	return "msg-" + strings.Repeat("x", f.calls), nil
}

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func day73() time.Time { return date(2027, 3, 14) }

func newRunnerWithDate(t *testing.T, store *repositories.Store, sender email.Sender, sleep func(context.Context, time.Duration) error, backoff []time.Duration) *Runner {
	t.Helper()
	return NewRunner(Options{
		Store:         store,
		Sender:        sender,
		BaseURL:       "https://grind.example.com/",
		FromEmail:     "CS Grind 2027 <reminders@example.com>",
		CatchUpHour:   22,
		CatchUpMinute: 0,
		Now:           func() time.Time { return time.Date(2027, 3, 14, 15, 0, 0, 0, time.UTC) }, // 20:30 IST
		Sleep:         sleep,
		Backoff:       backoff,
		Logger:        quietLogger(),
	})
}

func TestRunnerSendsSkipsAndIsIdempotent(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	fixture := testutil.SeedMinimalCurriculum(t, testDB.Pool)
	fixture.InsertDay(t, testDB.Pool, 73)
	if _, err := testDB.Pool.Exec(ctx, `INSERT INTO motivational_quotes (day_of_year, quote) VALUES (73, 'Keep the promise.')`); err != nil {
		t.Fatalf("insert quote: %v", err)
	}

	eligible := testutil.CreateUser(t, testDB.Pool, "eligible@example.com")
	completed := testutil.CreateUser(t, testDB.Pool, "completed@example.com")
	disabled := testutil.CreateUser(t, testDB.Pool, "disabled@example.com")
	inactive := testutil.CreateUser(t, testDB.Pool, "inactive@example.com")

	mustExec(t, testDB.Pool, `INSERT INTO reminder_preferences (user_id, enabled) VALUES ($1, true), ($2, true), ($3, false), ($4, true)`, eligible, completed, disabled, inactive)
	mustExec(t, testDB.Pool, `UPDATE users SET is_active = false WHERE id = $1`, inactive)
	completedAt := time.Date(2027, 3, 14, 10, 0, 0, 0, time.UTC)
	mustExec(t, testDB.Pool,
		`INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at, core_completed_at, completed_at)
		 VALUES ($1, $2, $3, $3, $3)`, completed, day73(), completedAt)

	sender := &fakeSender{}
	runner := newRunnerWithDate(t, store, sender, func(context.Context, time.Duration) error { return nil }, []time.Duration{})

	if err := runner.RunForDate(ctx, day73()); err != nil {
		t.Fatalf("RunForDate() error = %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("sender calls = %d, want 1 (completed, disabled, inactive must not receive email)", sender.calls)
	}
	msg := sender.messages[0]
	if msg.To != "eligible@example.com" || msg.From != "CS Grind 2027 <reminders@example.com>" {
		t.Fatalf("message To/From = %q / %q", msg.To, msg.From)
	}
	if msg.Subject != "Day 73 of 365 — keep your streak alive" {
		t.Errorf("subject = %q", msg.Subject)
	}
	wantKey := "csgrind-daily-2027-03-14-" + eligible.String()
	if msg.IdempotencyKey != wantKey {
		t.Errorf("idempotency key = %q, want %q", msg.IdempotencyKey, wantKey)
	}
	for _, want := range []string{"Arrays — Traversal (Data Structures &amp; Algorithms)", "Processes — Scheduling (Operating Systems)", "Keep the promise.", "https://grind.example.com/dashboard", "Day 73 of 365"} {
		if !strings.Contains(msg.HTML, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	for _, want := range []string{"Arrays — Traversal (Data Structures & Algorithms)", "Processes — Scheduling (Operating Systems)", "Keep the promise.", "https://grind.example.com/dashboard", "Day 73 of 365"} {
		if !strings.Contains(msg.Text, want) {
			t.Errorf("text missing %q", want)
		}
	}

	// Delivery log states.
	status, attempts, providerID, reason, _ := readLog(t, testDB, eligible)
	if status != "SENT" || attempts != 1 || providerID == nil || *providerID == "" {
		t.Fatalf("eligible log = status=%s attempts=%d provider=%v", status, attempts, providerID)
	}
	status, attempts, _, reason, _ = readLog(t, testDB, completed)
	if status != "SKIPPED" || attempts != 0 || reason == nil || *reason != "ALREADY_COMPLETED" {
		t.Fatalf("completed log = status=%s attempts=%d reason=%v", status, attempts, reason)
	}
	for _, id := range []uuid.UUID{disabled, inactive} {
		var count int
		if err := testDB.Pool.QueryRow(ctx, `SELECT count(*) FROM reminder_logs WHERE user_id = $1`, id).Scan(&count); err != nil {
			t.Fatalf("count logs: %v", err)
		}
		if count != 0 {
			t.Errorf("non-candidate %s has %d reminder logs, want 0", id, count)
		}
	}

	// Second run for the same date sends nothing and does not duplicate logs.
	if err := runner.RunForDate(ctx, day73()); err != nil {
		t.Fatalf("second RunForDate() error = %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("sender calls after rerun = %d, want 1", sender.calls)
	}
	var totalLogs int
	if err := testDB.Pool.QueryRow(ctx, `SELECT count(*) FROM reminder_logs`).Scan(&totalLogs); err != nil {
		t.Fatalf("count logs: %v", err)
	}
	if totalLogs != 2 {
		t.Fatalf("reminder logs = %d, want 2 (one SENT, one SKIPPED)", totalLogs)
	}
}

func TestRunnerRetriesRetryableFailureAndSucceeds(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	userID := testutil.CreateUser(t, testDB.Pool, "retry@example.com")
	mustExec(t, testDB.Pool, `INSERT INTO reminder_preferences (user_id, enabled) VALUES ($1, true)`, userID)

	sender := &fakeSender{respond: func(call int, _ email.Message) (string, error) {
		if call == 1 {
			return "", &email.SendError{StatusCode: 503, Retryable: true, Message: "HTTP 503"}
		}
		return "msg-ok", nil
	}}
	var sleeps []time.Duration
	runner := newRunnerWithDate(t, store, sender, func(_ context.Context, d time.Duration) error {
		sleeps = append(sleeps, d)
		return nil
	}, []time.Duration{2 * time.Second, 8 * time.Second})

	if err := runner.RunForDate(ctx, day73()); err != nil {
		t.Fatalf("RunForDate() error = %v", err)
	}
	if sender.calls != 2 {
		t.Fatalf("sender calls = %d, want 2", sender.calls)
	}
	if sender.messages[0].IdempotencyKey == "" || sender.messages[0].IdempotencyKey != sender.messages[1].IdempotencyKey {
		t.Fatalf("idempotency key changed across retries: %q vs %q", sender.messages[0].IdempotencyKey, sender.messages[1].IdempotencyKey)
	}
	if len(sleeps) != 1 || sleeps[0] != 2*time.Second {
		t.Fatalf("sleeps = %v, want [2s]", sleeps)
	}
	status, attempts, providerID, _, errorMsg := readLog(t, testDB, userID)
	if status != "SENT" || attempts != 1 || providerID == nil || *providerID != "msg-ok" || errorMsg != nil {
		t.Fatalf("log after retry success = status=%s attempts=%d provider=%v error=%v", status, attempts, providerID, errorMsg)
	}

	// Without a schedule or quote, the email still renders the generic fallback.
	if sender.messages[1].HTML == "" || !strings.Contains(sender.messages[1].HTML, "curriculum topics are not loaded yet") {
		t.Fatalf("expected fallback HTML without curriculum, got %s", sender.messages[1].HTML)
	}
}

func TestRunnerPermanentFailureDoesNotRetryWithinRun(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	userID := testutil.CreateUser(t, testDB.Pool, "invalid@example.com")
	mustExec(t, testDB.Pool, `INSERT INTO reminder_preferences (user_id, enabled) VALUES ($1, true)`, userID)

	sender := &fakeSender{respond: func(int, email.Message) (string, error) {
		return "", &email.SendError{StatusCode: 422, Retryable: false, Message: "HTTP 422: invalid from"}
	}}
	slept := 0
	runner := newRunnerWithDate(t, store, sender, func(context.Context, time.Duration) error { slept++; return nil }, []time.Duration{time.Second, time.Second})

	if err := runner.RunForDate(ctx, day73()); err != nil {
		t.Fatalf("RunForDate() error = %v", err)
	}
	if sender.calls != 1 || slept != 0 {
		t.Fatalf("calls=%d slept=%d, want 1 call and no sleep for permanent failure", sender.calls, slept)
	}
	status, attempts, _, _, errorMsg := readLog(t, testDB, userID)
	if status != "FAILED" || attempts != 1 || errorMsg == nil || !strings.Contains(*errorMsg, "invalid from") {
		t.Fatalf("log = status=%s attempts=%d error=%v", status, attempts, errorMsg)
	}
}

func TestRunnerStopsAfterMaxAttemptsAndRetriesOnNextRun(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	userID := testutil.CreateUser(t, testDB.Pool, "flaky@example.com")
	mustExec(t, testDB.Pool, `INSERT INTO reminder_preferences (user_id, enabled) VALUES ($1, true)`, userID)

	var mu sync.Mutex
	calls := 0
	sender := &fakeSender{respond: func(_ int, _ email.Message) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		if calls <= 3 {
			return "", &email.SendError{StatusCode: 500, Retryable: true, Message: "HTTP 500"}
		}
		return "msg-recovered", nil
	}}
	runner := newRunnerWithDate(t, store, sender, func(context.Context, time.Duration) error { return nil }, []time.Duration{0, 0})

	// First run: 3 HTTP attempts, all fail -> FAILED at attempt_count 1.
	if err := runner.RunForDate(ctx, day73()); err != nil {
		t.Fatalf("first RunForDate() error = %v", err)
	}
	status, attempts, _, _, _ := readLog(t, testDB, userID)
	if status != "FAILED" || attempts != 1 || sender.calls != 3 {
		t.Fatalf("after first run: status=%s attempts=%d calls=%d", status, attempts, sender.calls)
	}

	// Second run (e.g. worker restarted inside catch-up window) reclaims and succeeds.
	if err := runner.RunForDate(ctx, day73()); err != nil {
		t.Fatalf("second RunForDate() error = %v", err)
	}
	status, attempts, providerID, _, _ := readLog(t, testDB, userID)
	if status != "SENT" || attempts != 2 || providerID == nil || *providerID != "msg-recovered" || sender.calls != 4 {
		t.Fatalf("after second run: status=%s attempts=%d provider=%v calls=%d", status, attempts, providerID, sender.calls)
	}
}

func TestRunnerWorksAcrossYears(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	userID := testutil.CreateUser(t, testDB.Pool, "noop@example.com")
	mustExec(t, testDB.Pool, `INSERT INTO reminder_preferences (user_id, enabled) VALUES ($1, true)`, userID)
	sender := &fakeSender{}
	runner := newRunnerWithDate(t, store, sender, func(context.Context, time.Duration) error { return nil }, []time.Duration{})

	for _, d := range []time.Time{date(2026, 12, 31), date(2028, 1, 1)} {
		if err := runner.RunForDate(ctx, d); err != nil {
			t.Fatalf("RunForDate(%s) error = %v", d.Format(time.DateOnly), err)
		}
	}
	if sender.calls != 2 {
		t.Fatalf("sender calls = %d, want 2 across years", sender.calls)
	}
}

func TestRunnerCatchUpWindow(t *testing.T) {
	t.Parallel()
	runner := NewRunner(Options{CatchUpHour: 22, CatchUpMinute: 0, Logger: quietLogger()})

	at := func(hour, minute, second int) time.Time {
		return time.Date(2027, 3, 14, hour, minute, second, 0, calendar.IST)
	}
	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{"too early", at(20, 29, 59), false},
		{"at schedule", at(20, 30, 0), true},
		{"mid window", at(21, 15, 0), true},
		{"at cutoff", at(22, 0, 0), true},
		{"after cutoff", at(22, 0, 1), false},
		{"previous year", time.Date(2026, 12, 31, 20, 45, 0, 0, calendar.IST), true},
		{"next year", time.Date(2028, 1, 1, 20, 45, 0, 0, calendar.IST), true},
	}
	for _, tt := range tests {
		if got := runner.ShouldCatchUp(tt.now); got != tt.want {
			t.Errorf("%s: ShouldCatchUp(%s) = %v, want %v", tt.name, tt.now.Format(time.RFC3339), got, tt.want)
		}
	}
}

func TestCatchUpIfDueSendsInsideWindow(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	userID := testutil.CreateUser(t, testDB.Pool, "catchup@example.com")
	mustExec(t, testDB.Pool, `INSERT INTO reminder_preferences (user_id, enabled) VALUES ($1, true)`, userID)
	sender := &fakeSender{}
	// 21:00 IST on 2027-03-14.
	runner := NewRunner(Options{
		Store: store, Sender: sender, BaseURL: "https://grind.example.com", FromEmail: "reminders@example.com",
		CatchUpHour: 22, CatchUpMinute: 0, Sleep: func(context.Context, time.Duration) error { return nil },
		Backoff: []time.Duration{}, Logger: quietLogger(),
		Now: func() time.Time { return time.Date(2027, 3, 14, 15, 30, 0, 0, time.UTC) },
	})
	ran, err := runner.CatchUpIfDue(ctx)
	if err != nil || !ran {
		t.Fatalf("CatchUpIfDue() = %v, %v; want true, nil", ran, err)
	}
	if sender.calls != 1 {
		t.Fatalf("sender calls = %d, want 1", sender.calls)
	}
}

func readLog(t *testing.T, db *testutil.DB, userID uuid.UUID) (status string, attempts int, providerID, reasonCode, errorMessage *string) {
	t.Helper()
	err := db.Pool.QueryRow(t.Context(),
		`SELECT status::text, attempt_count, provider_message_id, reason_code, error_message
		 FROM reminder_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).
		Scan(&status, &attempts, &providerID, &reasonCode, &errorMessage)
	if err != nil {
		t.Fatalf("read reminder log for %s: %v", userID, err)
	}
	return status, attempts, providerID, reasonCode, errorMessage
}

func mustExec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatalf("fixture exec: %v", err)
	}
}
