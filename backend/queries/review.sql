-- name: ListCatchups :many
SELECT schedule_date, track, completed_at FROM catchup_completions WHERE user_id = $1 ORDER BY schedule_date, track;

-- name: SetCatchup :exec
INSERT INTO catchup_completions(user_id, schedule_date, track) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: DeleteCatchup :exec
DELETE FROM catchup_completions WHERE user_id = $1 AND schedule_date = $2 AND track = $3;

-- name: GetWeeklyReflection :one
SELECT reflection FROM weekly_reflections WHERE user_id = $1 AND week_start = $2;

-- name: SaveWeeklyReflection :exec
INSERT INTO weekly_reflections(user_id, week_start, reflection) VALUES ($1, $2, $3)
ON CONFLICT (user_id, week_start) DO UPDATE SET reflection = excluded.reflection, updated_at = now();
