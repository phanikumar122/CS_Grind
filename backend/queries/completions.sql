-- name: GetDailyCompletion :one
SELECT id, user_id, schedule_date, dsa_completed_at, core_completed_at, completed_at, created_at, updated_at
FROM daily_completions
WHERE user_id = $1 AND schedule_date = $2;

-- name: SetDailyCompletion :one
INSERT INTO daily_completions (user_id, schedule_date, dsa_completed_at, core_completed_at, completed_at)
VALUES (
    $1,
    $2,
    CASE WHEN sqlc.arg(dsa_completed)::boolean THEN now() ELSE NULL END,
    CASE WHEN sqlc.arg(core_completed)::boolean THEN now() ELSE NULL END,
    CASE WHEN sqlc.arg(dsa_completed)::boolean AND sqlc.arg(core_completed)::boolean THEN now() ELSE NULL END
)
ON CONFLICT (user_id, schedule_date) DO UPDATE SET
    dsa_completed_at = CASE
        WHEN sqlc.arg(dsa_completed)::boolean THEN COALESCE(daily_completions.dsa_completed_at, now())
        ELSE NULL
    END,
    core_completed_at = CASE
        WHEN sqlc.arg(core_completed)::boolean THEN COALESCE(daily_completions.core_completed_at, now())
        ELSE NULL
    END,
    completed_at = CASE
        WHEN sqlc.arg(dsa_completed)::boolean AND sqlc.arg(core_completed)::boolean THEN GREATEST(
            COALESCE(daily_completions.dsa_completed_at, now()),
            COALESCE(daily_completions.core_completed_at, now())
        )
        ELSE NULL
    END,
    updated_at = now()
RETURNING id, user_id, schedule_date, dsa_completed_at, core_completed_at, completed_at, created_at, updated_at;

-- name: ListCompletedDatesByUser :many
SELECT schedule_date
FROM daily_completions
WHERE user_id = $1 AND completed_at IS NOT NULL
ORDER BY schedule_date;

-- name: UpsertStreak :exec
INSERT INTO streaks (user_id, current_streak, longest_streak, total_completed_days, last_completed_date, updated_at)
VALUES (
    $1,
    sqlc.arg(current_streak)::int,
    sqlc.arg(longest_streak)::int,
    sqlc.arg(total_completed_days)::int,
    sqlc.narg(last_completed_date)::date,
    now()
)
ON CONFLICT (user_id) DO UPDATE SET
    current_streak = EXCLUDED.current_streak,
    longest_streak = EXCLUDED.longest_streak,
    total_completed_days = EXCLUDED.total_completed_days,
    last_completed_date = EXCLUDED.last_completed_date,
    updated_at = now();

-- name: GetStreakByUser :one
SELECT user_id, current_streak, longest_streak, total_completed_days, last_completed_date, updated_at
FROM streaks
WHERE user_id = $1;

-- name: GetProgressCountsByUser :one
SELECT count(*) FILTER (WHERE dsa_completed_at IS NOT NULL)::int AS dsa_completed_days,
       count(*) FILTER (WHERE core_completed_at IS NOT NULL)::int AS core_cs_completed_days,
       count(*) FILTER (WHERE completed_at IS NOT NULL)::int AS completed_days
FROM daily_completions
WHERE user_id = $1
  AND schedule_date >= sqlc.arg(year_start)::date
  AND schedule_date < sqlc.arg(next_year_start)::date;

-- name: ListCompletionCalendarByUser :many
SELECT schedule_date, dsa_completed_at, core_completed_at, completed_at
FROM daily_completions
WHERE user_id = $1
  AND schedule_date >= sqlc.arg(year_start)::date
  AND schedule_date < sqlc.arg(next_year_start)::date
ORDER BY schedule_date;
