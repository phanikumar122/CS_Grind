-- name: GetReminderPreference :one
SELECT enabled, updated_at
FROM reminder_preferences
WHERE user_id = $1;

-- name: UpsertReminderPreference :one
INSERT INTO reminder_preferences (user_id, enabled)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    updated_at = now()
RETURNING enabled, updated_at;

-- name: ListReminderCandidates :many
SELECT u.id,
       u.email,
       u.display_name,
       (dc.completed_at IS NOT NULL)::boolean AS day_completed
FROM users u
JOIN reminder_preferences rp ON rp.user_id = u.id AND rp.enabled = true
LEFT JOIN daily_completions dc ON dc.user_id = u.id AND dc.schedule_date = $1
WHERE u.is_active = true
ORDER BY u.id;

-- name: SkipCompletedReminder :exec
INSERT INTO reminder_logs (
    user_id, reminder_date, reminder_type, status, idempotency_key, scheduled_for, reason_code
)
VALUES ($1, $2, 'DAILY', 'SKIPPED', $3, $4, 'ALREADY_COMPLETED')
ON CONFLICT (user_id, reminder_date, reminder_type) DO NOTHING;

-- name: ClaimReminder :one
INSERT INTO reminder_logs (
    user_id, reminder_date, reminder_type, status, attempt_count, idempotency_key, scheduled_for, claimed_at
)
VALUES ($1, $2, 'DAILY', 'SENDING', 1, $3, $4, now())
ON CONFLICT (user_id, reminder_date, reminder_type) DO UPDATE SET
    status = 'SENDING',
    attempt_count = reminder_logs.attempt_count + 1,
    claimed_at = now(),
    updated_at = now()
WHERE reminder_logs.attempt_count < 3
  AND (
      reminder_logs.status IN ('PENDING', 'FAILED')
      OR (reminder_logs.status = 'SENDING' AND reminder_logs.claimed_at < now() - interval '10 minutes')
  )
RETURNING id, attempt_count, idempotency_key;

-- name: MarkReminderSent :execrows
UPDATE reminder_logs
SET status = 'SENT',
    sent_at = now(),
    provider_message_id = sqlc.narg('provider_message_id'),
    error_message = NULL,
    updated_at = now()
WHERE id = $1 AND status = 'SENDING';

-- name: MarkReminderFailed :execrows
UPDATE reminder_logs
SET status = 'FAILED',
    error_message = sqlc.arg('error_message'),
    updated_at = now()
WHERE id = $1 AND status = 'SENDING';
