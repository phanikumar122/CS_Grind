package migrate_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"csgrind/backend/internal/db/migrate"
	"csgrind/backend/internal/testutil"
)

func TestMigrationsUpDownUp(t *testing.T) {
	testDB := testutil.NewEmptyDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	status, err := migrate.Up(testDB.DSN)
	if err != nil {
		t.Fatalf("Up() error = %v", err)
	}
	if status.Version != 10 || status.Dirty {
		t.Fatalf("Up() status = %+v, want version 10, clean", status)
	}
	if got := countTables(t, ctx, testDB.Pool, false); got != 24 {
		t.Fatalf("table count after up = %d, want 24 (23 domain tables + schema_migrations)", got)
	}

	status, err = migrate.Up(testDB.DSN)
	if err != nil {
		t.Fatalf("second Up() error = %v", err)
	}
	if status.Version != 10 || status.Dirty {
		t.Fatalf("second Up() status = %+v", status)
	}

	status, err = migrate.DownSteps(testDB.DSN, 0)
	if err != nil {
		t.Fatalf("DownSteps(all) error = %v", err)
	}
	if status.Version != 0 || status.Dirty {
		t.Fatalf("DownSteps(all) status = %+v, want version 0, clean", status)
	}
	if got := countTables(t, ctx, testDB.Pool, true); got != 0 {
		t.Fatalf("domain table count after full down = %d, want 0", got)
	}

	status, err = migrate.Up(testDB.DSN)
	if err != nil {
		t.Fatalf("Up() after down error = %v", err)
	}
	if status.Version != 10 || status.Dirty {
		t.Fatalf("Up() after down status = %+v", status)
	}

	status, err = migrate.DownSteps(testDB.DSN, 5)
	if err != nil {
		t.Fatalf("DownSteps(5) error = %v", err)
	}
	if status.Version != 5 || status.Dirty {
		t.Fatalf("DownSteps(5) status = %+v, want version 5, clean", status)
	}
	var whiteboards, reminderLogs *string
	if err := testDB.Pool.QueryRow(ctx, "SELECT to_regclass('public.whiteboards')::text, to_regclass('public.reminder_logs')::text").Scan(&whiteboards, &reminderLogs); err != nil {
		t.Fatalf("check tables after partial down: %v", err)
	}
	if whiteboards != nil || reminderLogs != nil {
		t.Fatalf("tables dropped by down 5 still exist: whiteboards=%v reminder_logs=%v", whiteboards, reminderLogs)
	}
}

func countTables(t *testing.T, ctx context.Context, pool *pgxpool.Pool, excludingMigrations bool) int {
	t.Helper()
	query := `SELECT count(*) FROM information_schema.tables
	          WHERE table_schema = 'public' AND table_type = 'BASE TABLE'`
	if excludingMigrations {
		query += ` AND table_name <> 'schema_migrations'`
	}
	var count int
	if err := pool.QueryRow(ctx, query).Scan(&count); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	return count
}

func mustUUID(t *testing.T, ctx context.Context, pool *pgxpool.Pool, query string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		t.Fatalf("query returning id: %v", err)
	}
	return id
}

func mustExec(t *testing.T, ctx context.Context, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(ctx, query, args...); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
}

func expectSQLState(t *testing.T, label string, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected SQLSTATE %s, got nil error", label, want)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("%s: error type = %T (%v), want *pgconn.PgError", label, err, err)
	}
	if pgErr.Code != want {
		t.Fatalf("%s: SQLSTATE = %s (%s), want %s", label, pgErr.Code, pgErr.Message, want)
	}
}

func newUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, email string) uuid.UUID {
	t.Helper()
	return mustUUID(t, ctx, pool,
		`INSERT INTO users (email, password_hash, display_name) VALUES ($1, 'test-hash', 'Test User') RETURNING id`, email)
}

func TestDailyCompletionConstraints(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool := testDB.Pool

	user1 := newUser(t, ctx, pool, "one@example.com")
	user2 := newUser(t, ctx, pool, "two@example.com")

	// One completed task with completed_at null is valid.
	mustExec(t, ctx, pool,
		`INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at)
		 VALUES ($1, DATE '2027-01-01', $2)`, user1, time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC))

	// Duplicate user/date is rejected.
	_, err := pool.Exec(ctx,
		`INSERT INTO daily_completions (user_id, schedule_date) VALUES ($1, DATE '2027-01-01')`, user1)
	expectSQLState(t, "duplicate completion", err, "23505")

	// Both task timestamps without completed_at is rejected.
	_, err = pool.Exec(ctx,
		`INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at, core_completed_at)
		 VALUES ($1, DATE '2027-01-02', $2, $3)`,
		user2, time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC), time.Date(2027, 1, 2, 11, 0, 0, 0, time.UTC))
	expectSQLState(t, "completed_at missing", err, "23514")

	// One task timestamp with completed_at set is rejected.
	_, err = pool.Exec(ctx,
		`INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at, completed_at)
		 VALUES ($1, DATE '2027-01-03', $2, $2)`,
		user2, time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC))
	expectSQLState(t, "completed_at without both tasks", err, "23514")

	// completed_at must equal the later task timestamp.
	_, err = pool.Exec(ctx,
		`INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at, core_completed_at, completed_at)
		 VALUES ($1, DATE '2027-01-04', $2, $3, $4)`,
		user2,
		time.Date(2027, 1, 4, 10, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 4, 11, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 4, 10, 30, 0, 0, time.UTC))
	expectSQLState(t, "completed_at mismatch", err, "23514")

	// Valid fully completed row.
	completedAt := time.Date(2027, 1, 5, 11, 0, 0, 0, time.UTC)
	mustExec(t, ctx, pool,
		`INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at, core_completed_at, completed_at)
		 VALUES ($1, DATE '2027-01-05', $2, $3, $3)`,
		user2, time.Date(2027, 1, 5, 10, 0, 0, 0, time.UTC), completedAt)

	// Every year is valid, including leap day, without changing old records.
	for _, date := range []string{"2026-12-31", "2028-01-01", "2028-02-29", "2029-01-01"} {
		mustExec(t, ctx, pool, `INSERT INTO daily_completions (user_id, schedule_date) VALUES ($1, $2::date)`, user2, date)
	}

	// Streak invariants.
	_, err = pool.Exec(ctx,
		`INSERT INTO streaks (user_id, current_streak, longest_streak, total_completed_days)
		 VALUES ($1, 3, 2, 3)`, user2)
	expectSQLState(t, "current_streak > longest_streak", err, "23514")

	mustExec(t, ctx, pool,
		`INSERT INTO streaks (user_id, current_streak, longest_streak, total_completed_days, last_completed_date)
		 VALUES ($1, 2, 2, 2, DATE '2027-01-05')`, user2)
}

func TestCurriculumConstraints(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool := testDB.Pool

	dsaSubject := mustUUID(t, ctx, pool,
		`INSERT INTO subjects (track, code, name, slug) VALUES ('DSA', 'DSA', 'DSA', 'dsa') RETURNING id`)
	osSubject := mustUUID(t, ctx, pool,
		`INSERT INTO subjects (track, code, name, slug) VALUES ('CORE_CS', 'OS', 'OS', 'os') RETURNING id`)
	arrays := mustUUID(t, ctx, pool,
		`INSERT INTO topics (subject_id, title, slug) VALUES ($1, 'Arrays', 'arrays') RETURNING id`, dsaSubject)
	processes := mustUUID(t, ctx, pool,
		`INSERT INTO topics (subject_id, title, slug) VALUES ($1, 'Processes', 'processes') RETURNING id`, osSubject)
	traversal := mustUUID(t, ctx, pool,
		`INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'Traversal', 'traversal') RETURNING id`, arrays)
	scheduling := mustUUID(t, ctx, pool,
		`INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'Scheduling', 'scheduling') RETURNING id`, processes)

	mustExec(t, ctx, pool,
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ('DSA', 1, DATE '2027-01-01', $1, $2)`, arrays, traversal)

	// Date must match day number.
	_, err := pool.Exec(ctx,
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ('DSA', 2, DATE '2027-01-03', $1, $2)`, arrays, traversal)
	expectSQLState(t, "schedule date mismatch", err, "23514")

	// Subtopics must belong to the named topic.
	_, err = pool.Exec(ctx,
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ('DSA', 2, DATE '2027-01-02', $1, $2)`, arrays, scheduling)
	expectSQLState(t, "schedule subtopic/topic mismatch", err, "23503")

	// Day number must be within 1..365.
	_, err = pool.Exec(ctx,
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ('DSA', 366, DATE '2028-01-01', $1, $2)`, arrays, traversal)
	expectSQLState(t, "schedule day out of range", err, "23514")

	// Same track/day twice is rejected.
	_, err = pool.Exec(ctx,
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ('DSA', 1, DATE '2027-01-01', $1, $2)`, arrays, traversal)
	expectSQLState(t, "duplicate track/day", err, "23505")

	// The other track can use the same date.
	mustExec(t, ctx, pool,
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ('CORE_CS', 1, DATE '2027-01-01', $1, $2)`, processes, scheduling)
}

func TestResourceConstraints(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool := testDB.Pool

	uploader := newUser(t, ctx, pool, "admin@example.com")
	subject := mustUUID(t, ctx, pool,
		`INSERT INTO subjects (track, code, name, slug) VALUES ('DSA', 'DSA', 'DSA', 'dsa') RETURNING id`)
	topic := mustUUID(t, ctx, pool,
		`INSERT INTO topics (subject_id, title, slug) VALUES ($1, 'Arrays', 'arrays') RETURNING id`, subject)
	otherTopic := mustUUID(t, ctx, pool,
		`INSERT INTO topics (subject_id, title, slug) VALUES ($1, 'Strings', 'strings') RETURNING id`, subject)
	subtopic := mustUUID(t, ctx, pool,
		`INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'Traversal', 'traversal') RETURNING id`, topic)
	otherSubtopic := mustUUID(t, ctx, pool,
		`INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'KMP', 'kmp') RETURNING id`, otherTopic)

	hash1 := strings.Repeat("a", 64)
	resource1 := mustUUID(t, ctx, pool,
		`INSERT INTO resources (title, url, normalized_url, url_hash, source)
		 VALUES ('Example', 'https://example.com/a', 'https://example.com/a', $1, 'ADMIN') RETURNING id`, hash1)

	// Duplicate URL fingerprint is rejected.
	_, err := pool.Exec(ctx,
		`INSERT INTO resources (title, url, normalized_url, url_hash, source)
		 VALUES ('Duplicate', 'https://example.com/a', 'https://example.com/a', $1, 'ADMIN')`, hash1)
	expectSQLState(t, "duplicate resource url hash", err, "23505")

	// Non-http URL and non-object metadata are rejected.
	_, err = pool.Exec(ctx,
		`INSERT INTO resources (title, url, normalized_url, url_hash, source)
		 VALUES ('Bad', 'ftp://example.com', 'ftp://example.com', $1, 'ADMIN')`, strings.Repeat("b", 64))
	expectSQLState(t, "non-http resource URL", err, "23514")

	_, err = pool.Exec(ctx,
		`INSERT INTO resources (title, url, normalized_url, url_hash, metadata, source)
		 VALUES ('Bad metadata', 'https://example.com/c', 'https://example.com/c', $1, '[]'::jsonb, 'ADMIN')`,
		strings.Repeat("c", 64))
	expectSQLState(t, "non-object resource metadata", err, "23514")

	// Topic-wide link once is valid; repeating it (NULL subtopic) is rejected.
	mustExec(t, ctx, pool,
		`INSERT INTO resource_topics (resource_id, topic_id) VALUES ($1, $2)`, resource1, topic)
	_, err = pool.Exec(ctx,
		`INSERT INTO resource_topics (resource_id, topic_id) VALUES ($1, $2)`, resource1, topic)
	expectSQLState(t, "duplicate null-subtopic link", err, "23505")

	// A subtopic-specific link is distinct from the topic-wide link.
	mustExec(t, ctx, pool,
		`INSERT INTO resource_topics (resource_id, topic_id, subtopic_id) VALUES ($1, $2, $3)`,
		resource1, topic, subtopic)
	_, err = pool.Exec(ctx,
		`INSERT INTO resource_topics (resource_id, topic_id, subtopic_id) VALUES ($1, $2, $3)`,
		resource1, topic, subtopic)
	expectSQLState(t, "duplicate subtopic link", err, "23505")

	// Subtopic must belong to the linked topic.
	_, err = pool.Exec(ctx,
		`INSERT INTO resource_topics (resource_id, topic_id, subtopic_id) VALUES ($1, $2, $3)`,
		resource1, topic, otherSubtopic)
	expectSQLState(t, "resource link subtopic/topic mismatch", err, "23503")

	// Category names are case-insensitively unique.
	mustExec(t, ctx, pool,
		`INSERT INTO resource_categories (name, slug) VALUES ('Video', 'video')`)
	_, err = pool.Exec(ctx,
		`INSERT INTO resource_categories (name, slug) VALUES ('video', 'video-2')`)
	expectSQLState(t, "category name case duplicate", err, "23505")

	// Import staging accepts the STAGED row status and enforces unique row numbers.
	importID := mustUUID(t, ctx, pool,
		`INSERT INTO resource_imports (uploaded_by, source_filename, file_sha256, file_size_bytes)
		 VALUES ($1, 'resources.xlsx', $2, 1234) RETURNING id`, uploader, strings.Repeat("d", 64))

	mustExec(t, ctx, pool,
		`INSERT INTO resource_import_rows (import_id, row_number, raw_data, status)
		 VALUES ($1, 2, '{"Title":"Example"}'::jsonb, 'STAGED')`, importID)
	_, err = pool.Exec(ctx,
		`INSERT INTO resource_import_rows (import_id, row_number, raw_data, status)
		 VALUES ($1, 2, '{"Title":"Duplicate row"}'::jsonb, 'STAGED')`, importID)
	expectSQLState(t, "duplicate import row number", err, "23505")

	_, err = pool.Exec(ctx,
		`INSERT INTO resource_import_rows (import_id, row_number, raw_data, status)
		 VALUES ($1, 3, '[]'::jsonb, 'STAGED')`, importID)
	expectSQLState(t, "non-object import raw_data", err, "23514")
}

func TestWhiteboardSubtopicSetNull(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool := testDB.Pool

	userID := newUser(t, ctx, pool, "wb@example.com")
	subject := mustUUID(t, ctx, pool,
		`INSERT INTO subjects (track, code, name, slug) VALUES ('DSA', 'DSA', 'DSA', 'dsa') RETURNING id`)
	topic := mustUUID(t, ctx, pool,
		`INSERT INTO topics (subject_id, title, slug) VALUES ($1, 'Arrays', 'arrays') RETURNING id`, subject)
	subtopic := mustUUID(t, ctx, pool,
		`INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'Traversal', 'traversal') RETURNING id`, topic)

	whiteboardID := mustUUID(t, ctx, pool,
		`INSERT INTO whiteboards (user_id, title, subject_id, topic_id, subtopic_id)
		 VALUES ($1, 'Array diagram', $2, $3, $4) RETURNING id`, userID, subject, topic, subtopic)

	// The composite FK uses ON DELETE SET NULL (subtopic_id), leaving topic_id intact.
	mustExec(t, ctx, pool, `DELETE FROM subtopics WHERE id = $1`, subtopic)

	var gotTopic *uuid.UUID
	var gotSubtopic *uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT topic_id, subtopic_id FROM whiteboards WHERE id = $1`, whiteboardID).Scan(&gotTopic, &gotSubtopic); err != nil {
		t.Fatalf("query whiteboard after subtopic delete: %v", err)
	}
	if gotSubtopic != nil {
		t.Fatalf("subtopic_id = %v, want NULL", gotSubtopic)
	}
	if gotTopic == nil || *gotTopic != topic {
		t.Fatalf("topic_id = %v, want %s preserved", gotTopic, topic)
	}
}

func TestQuoteAndReminderConstraints(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool := testDB.Pool

	userID := newUser(t, ctx, pool, "remind@example.com")

	mustExec(t, ctx, pool,
		`INSERT INTO motivational_quotes (day_of_year, quote) VALUES (1, 'Start.')`)
	_, err := pool.Exec(ctx,
		`INSERT INTO motivational_quotes (day_of_year, quote) VALUES (1, 'Duplicate.')`)
	expectSQLState(t, "duplicate quote slot", err, "23505")
	_, err = pool.Exec(ctx,
		`INSERT INTO motivational_quotes (day_of_year, quote) VALUES (367, 'Out of range.')`)
	expectSQLState(t, "quote slot out of range", err, "23514")
	_, err = pool.Exec(ctx,
		`INSERT INTO motivational_quotes (day_of_year, quote) VALUES (2, '   ')`)
	expectSQLState(t, "blank quote", err, "23514")

	// Reminder preference defaults to disabled (explicit opt-in).
	var enabled bool
	if err := pool.QueryRow(ctx,
		`INSERT INTO reminder_preferences (user_id) VALUES ($1) RETURNING enabled`, userID).Scan(&enabled); err != nil {
		t.Fatalf("insert reminder preference: %v", err)
	}
	if enabled {
		t.Fatal("reminder preference default enabled = true, want false")
	}

	scheduledFor := time.Date(2027, 3, 14, 15, 0, 0, 0, time.UTC) // 20:30 IST
	mustExec(t, ctx, pool,
		`INSERT INTO reminder_logs (user_id, reminder_date, idempotency_key, scheduled_for)
		 VALUES ($1, DATE '2027-03-14', 'key-1', $2)`, userID, scheduledFor)

	_, err = pool.Exec(ctx,
		`INSERT INTO reminder_logs (user_id, reminder_date, idempotency_key, scheduled_for)
		 VALUES ($1, DATE '2027-03-14', 'key-2', $2)`, userID, scheduledFor)
	expectSQLState(t, "duplicate reminder user/date", err, "23505")

	_, err = pool.Exec(ctx,
		`INSERT INTO reminder_logs (user_id, reminder_date, idempotency_key, scheduled_for)
		 VALUES ($1, DATE '2027-03-15', 'key-1', $2)`, userID, scheduledFor)
	expectSQLState(t, "duplicate reminder idempotency key", err, "23505")

	_, err = pool.Exec(ctx,
		`INSERT INTO reminder_logs (user_id, reminder_date, idempotency_key, scheduled_for, status)
		 VALUES ($1, DATE '2027-03-16', 'key-3', $2, 'SENT')`, userID, scheduledFor)
	expectSQLState(t, "sent reminder without sent_at", err, "23514")

	mustExec(t, ctx, pool,
		`INSERT INTO reminder_logs (user_id, reminder_date, idempotency_key, scheduled_for, status, sent_at)
		 VALUES ($1, DATE '2027-03-16', 'key-3', $2, 'SENT', $3)`, userID, scheduledFor, scheduledFor.Add(time.Second))
}
