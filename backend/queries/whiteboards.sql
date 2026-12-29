-- name: ListWhiteboards :many
SELECT w.id,
       w.title,
       w.subject_id,
       w.topic_id,
       w.subtopic_id,
       w.scene_version,
       w.created_at,
       w.updated_at,
       sub.name AS subject_name,
       t.title AS topic_title,
       st.title AS subtopic_title
FROM whiteboards w
LEFT JOIN subjects sub ON sub.id = w.subject_id
LEFT JOIN topics t ON t.id = w.topic_id
LEFT JOIN subtopics st ON st.id = w.subtopic_id
WHERE w.user_id = $1
  AND (sqlc.narg('subject_id')::uuid IS NULL OR w.subject_id = sqlc.narg('subject_id')::uuid)
  AND (sqlc.narg('topic_id')::uuid IS NULL OR w.topic_id = sqlc.narg('topic_id')::uuid)
  AND (sqlc.narg('search')::text IS NULL OR w.title ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY w.updated_at DESC, w.id;

-- name: CreateWhiteboard :one
INSERT INTO whiteboards (user_id, title, subject_id, topic_id, subtopic_id)
VALUES ($1, $2, sqlc.narg('subject_id'), sqlc.narg('topic_id'), sqlc.narg('subtopic_id'))
RETURNING id, user_id, title, subject_id, topic_id, subtopic_id, scene, scene_version, created_at, updated_at;

-- name: GetWhiteboard :one
SELECT id, user_id, title, subject_id, topic_id, subtopic_id, scene, scene_version, created_at, updated_at
FROM whiteboards
WHERE id = $1 AND user_id = $2;

-- name: UpdateWhiteboard :one
UPDATE whiteboards
SET title = sqlc.arg('title'),
    subject_id = sqlc.narg('subject_id'),
    topic_id = sqlc.narg('topic_id'),
    subtopic_id = sqlc.narg('subtopic_id'),
    scene = sqlc.arg('scene')::jsonb,
    scene_version = scene_version + 1,
    updated_at = now()
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id')
  AND scene_version = sqlc.arg('expected_version')::int
RETURNING id, user_id, title, subject_id, topic_id, subtopic_id, scene, scene_version, created_at, updated_at;

-- name: DeleteWhiteboard :execrows
DELETE FROM whiteboards
WHERE id = $1 AND user_id = $2;

-- name: GetTopicSubject :one
SELECT subject_id FROM topics WHERE id = $1;

-- name: GetSubtopicTopic :one
SELECT topic_id FROM subtopics WHERE id = $1;

-- name: SubjectExists :one
SELECT EXISTS (SELECT 1 FROM subjects WHERE id = $1)::boolean;
