-- name: IssueAccountAction :one
INSERT INTO account_action_tokens(user_id, purpose, token_hash, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, purpose) DO UPDATE SET token_hash = excluded.token_hash, created_at = excluded.created_at, expires_at = excluded.expires_at
WHERE account_action_tokens.created_at <= excluded.created_at - interval '60 seconds'
RETURNING user_id;

-- name: ConsumeAccountAction :one
DELETE FROM account_action_tokens a USING users u
WHERE a.user_id = u.id AND u.is_active AND a.token_hash = $1 AND a.purpose = $2 AND a.expires_at > $3
RETURNING a.user_id;

-- name: DeleteAccountActionHash :exec
DELETE FROM account_action_tokens WHERE token_hash = $1;

-- name: DeletePasswordResetTokens :exec
DELETE FROM account_action_tokens WHERE user_id = $1 AND purpose = 'reset';

-- name: VerifyUserEmail :exec
UPDATE users SET email_verified_at = COALESCE(email_verified_at, now()), updated_at = now() WHERE id = $1;
