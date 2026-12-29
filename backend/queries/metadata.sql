-- name: UpsertMetadata :exec
INSERT INTO schema_metadata (key, value, updated_at)
VALUES ($1, $2, now())
ON CONFLICT (key) DO UPDATE SET
    value = EXCLUDED.value,
    updated_at = now();

-- name: GetMetadata :one
SELECT value FROM schema_metadata WHERE key = $1;
