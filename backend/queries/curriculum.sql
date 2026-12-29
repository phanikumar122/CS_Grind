-- name: UpsertSubject :one
INSERT INTO subjects (track, code, name, slug, description, display_order)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (code) DO UPDATE SET
    track = EXCLUDED.track,
    name = EXCLUDED.name,
    slug = EXCLUDED.slug,
    description = EXCLUDED.description,
    display_order = EXCLUDED.display_order,
    updated_at = now()
RETURNING id;

-- name: UpsertTopic :one
INSERT INTO topics (
    subject_id, title, slug, description, difficulty,
    estimated_minutes, learning_objectives, display_order
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (subject_id, slug) DO UPDATE SET
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    difficulty = EXCLUDED.difficulty,
    estimated_minutes = EXCLUDED.estimated_minutes,
    learning_objectives = EXCLUDED.learning_objectives,
    display_order = EXCLUDED.display_order,
    updated_at = now()
RETURNING id;

-- name: UpsertSubtopic :one
INSERT INTO subtopics (
    topic_id, title, slug, description, learning_objectives,
    difficulty, estimated_minutes, display_order
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (topic_id, slug) DO UPDATE SET
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    learning_objectives = EXCLUDED.learning_objectives,
    difficulty = EXCLUDED.difficulty,
    estimated_minutes = EXCLUDED.estimated_minutes,
    display_order = EXCLUDED.display_order,
    updated_at = now()
RETURNING id;

-- name: UpsertDailySchedule :one
INSERT INTO daily_schedules (track, day_number, scheduled_date, topic_id, subtopic_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (track, day_number) DO UPDATE SET
    scheduled_date = EXCLUDED.scheduled_date,
    topic_id = EXCLUDED.topic_id,
    subtopic_id = EXCLUDED.subtopic_id,
    updated_at = now()
RETURNING id;

-- name: CountSchedulesByTrack :one
SELECT count(*) FROM daily_schedules WHERE track = $1;

-- name: ListScheduleDaysByTrack :many
SELECT day_number, scheduled_date, topic_id, subtopic_id
FROM daily_schedules
WHERE track = $1
ORDER BY day_number;
