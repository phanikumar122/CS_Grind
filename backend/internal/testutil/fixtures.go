package testutil

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"csgrind/backend/internal/calendar"
)

// Curriculum holds a minimal, test-only subject/topic/subtopic graph. Nothing
// here is production curriculum content.
type Curriculum struct {
	DSASubject   uuid.UUID
	DSATopic     uuid.UUID
	DSASubtopic  uuid.UUID
	CoreSubject  uuid.UUID
	CoreTopic    uuid.UUID
	CoreSubtopic uuid.UUID
}

// SeedMinimalCurriculum inserts one DSA subject/topic/subtopic and one Core CS
// subject/topic/subtopic for tests.
func SeedMinimalCurriculum(t *testing.T, pool *pgxpool.Pool) Curriculum {
	t.Helper()

	c := Curriculum{
		DSASubject:  mustID(t, pool, `INSERT INTO subjects (track, code, name, slug) VALUES ('DSA', 'DSA', 'Data Structures & Algorithms', 'dsa') RETURNING id`),
		CoreSubject: mustID(t, pool, `INSERT INTO subjects (track, code, name, slug) VALUES ('CORE_CS', 'OS', 'Operating Systems', 'operating-systems') RETURNING id`),
	}
	c.DSATopic = mustID(t, pool, `INSERT INTO topics (subject_id, title, slug, difficulty) VALUES ($1, 'Arrays', 'arrays', 'EASY') RETURNING id`, c.DSASubject)
	c.DSASubtopic = mustID(t, pool, `INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'Traversal', 'traversal') RETURNING id`, c.DSATopic)
	c.CoreTopic = mustID(t, pool, `INSERT INTO topics (subject_id, title, slug, difficulty) VALUES ($1, 'Processes', 'processes', 'MEDIUM') RETURNING id`, c.CoreSubject)
	c.CoreSubtopic = mustID(t, pool, `INSERT INTO subtopics (topic_id, title, slug) VALUES ($1, 'Scheduling', 'scheduling') RETURNING id`, c.CoreTopic)
	return c
}

// InsertDay inserts both tracks' schedule rows for a day number (1..365).
func (c Curriculum) InsertDay(t *testing.T, pool *pgxpool.Pool, dayNumber int) {
	t.Helper()
	date, err := calendar.DateOfDayNumber(dayNumber)
	if err != nil {
		t.Fatalf("fixture day %d: %v", dayNumber, err)
	}
	insertSchedule(t, pool, "DSA", dayNumber, date, c.DSATopic, c.DSASubtopic)
	insertSchedule(t, pool, "CORE_CS", dayNumber, date, c.CoreTopic, c.CoreSubtopic)
}

func insertSchedule(t *testing.T, pool *pgxpool.Pool, track string, dayNumber int, date time.Time, topicID, subtopicID uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(t.Context(),
		`INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
		 VALUES ($1::study_track, $2, $3, $4, $5)`,
		track, dayNumber, date, topicID, subtopicID)
	if err != nil {
		t.Fatalf("insert fixture schedule %s day %d: %v", track, dayNumber, err)
	}
}

// CreateUser inserts a user with a placeholder password hash and returns its ID.
func CreateUser(t *testing.T, pool *pgxpool.Pool, email string) uuid.UUID {
	t.Helper()
	return mustID(t, pool,
		`INSERT INTO users (email, password_hash, display_name) VALUES ($1, 'fixture-hash', 'Test User') RETURNING id`,
		email)
}

func mustID(t *testing.T, pool *pgxpool.Pool, query string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&id); err != nil {
		t.Fatalf("fixture query failed: %v", err)
	}
	return id
}
