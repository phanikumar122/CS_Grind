-- name: GetSchedulesForDate :many
SELECT ds.id,
       ds.track,
       ds.day_number,
       ds.scheduled_date,
       t.id AS topic_id,
       t.title AS topic_title,
       t.slug AS topic_slug,
       t.description AS topic_description,
       t.difficulty AS topic_difficulty,
       t.estimated_minutes AS topic_estimated_minutes,
       t.learning_objectives AS topic_learning_objectives,
       st.id AS subtopic_id,
       st.title AS subtopic_title,
       st.slug AS subtopic_slug,
       st.description AS subtopic_description,
       st.difficulty AS subtopic_difficulty,
       st.estimated_minutes AS subtopic_estimated_minutes,
       st.learning_objectives AS subtopic_learning_objectives,
       sub.id AS subject_id,
       sub.code AS subject_code,
       sub.name AS subject_name,
       sub.slug AS subject_slug
FROM daily_schedules ds
JOIN topics t ON t.id = ds.topic_id
JOIN subjects sub ON sub.id = t.subject_id
JOIN subtopics st ON st.id = ds.subtopic_id AND st.topic_id = ds.topic_id
WHERE ds.day_number = sqlc.arg(day_number)::smallint
ORDER BY ds.track;

-- name: ListResourcesForSchedule :many
SELECT r.id,
       r.title,
       r.url,
       r.description,
       r.metadata,
       r.last_checked_at,
       EXISTS (SELECT 1 FROM resource_topics focus WHERE focus.resource_id = r.id AND focus.topic_id = $1 AND focus.subtopic_id = $2) AS is_daily_reference,
       rc.name AS category_name
FROM resources r
LEFT JOIN resource_categories rc ON rc.id = r.category_id
WHERE r.approval_status = 'APPROVED'
  AND r.deleted_at IS NULL
  AND EXISTS (
      SELECT 1
      FROM resource_topics rt
      WHERE rt.resource_id = r.id
        AND rt.topic_id = $1
        AND (rt.subtopic_id IS NULL OR rt.subtopic_id = $2)
  )
ORDER BY rc.display_order NULLS LAST, rc.name NULLS LAST, r.title;

-- name: ListCurriculumOptions :many
SELECT sub.id AS subject_id,
       sub.track AS subject_track,
       sub.code AS subject_code,
       sub.name AS subject_name,
       sub.slug AS subject_slug,
       sub.display_order AS subject_order,
       t.id AS topic_id,
       t.title AS topic_title,
       t.slug AS topic_slug,
       t.display_order AS topic_order,
       st.id AS subtopic_id,
       st.title AS subtopic_title,
       st.slug AS subtopic_slug,
       st.display_order AS subtopic_order
FROM subjects sub
LEFT JOIN topics t ON t.subject_id = sub.id
LEFT JOIN subtopics st ON st.topic_id = t.id
ORDER BY sub.track, sub.display_order, sub.name, t.display_order, t.title, st.display_order, st.title;

-- name: ListRoadmapEntries :many
SELECT ds.day_number,
       ds.topic_id,
       ds.subtopic_id,
       ds.track,
       ds.scheduled_date,
       sub.code AS subject_code,
       sub.name AS subject_name,
       t.title AS topic_title,
       t.slug AS topic_slug,
       st.title AS subtopic_title,
       st.slug AS subtopic_slug,
       COALESCE(st.difficulty, t.difficulty)::difficulty_level AS difficulty,
       COALESCE(st.estimated_minutes, t.estimated_minutes) AS estimated_minutes
FROM daily_schedules ds
JOIN topics t ON t.id = ds.topic_id
JOIN subjects sub ON sub.id = t.subject_id
JOIN subtopics st ON st.id = ds.subtopic_id AND st.topic_id = ds.topic_id
ORDER BY ds.day_number, ds.track;

-- name: ListRoadmapResources :many
SELECT rt.topic_id, rt.subtopic_id, r.id, r.title, r.url, r.description,
       r.metadata, r.last_checked_at, rc.name AS category_name
FROM resource_topics rt
JOIN resources r ON r.id = rt.resource_id
LEFT JOIN resource_categories rc ON rc.id = r.category_id
WHERE r.approval_status = 'APPROVED' AND r.deleted_at IS NULL
ORDER BY rc.display_order NULLS LAST, r.title, r.id;
