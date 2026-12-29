-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, role)
VALUES ($1, $2, $3, $4)
RETURNING id, email, display_name, role, is_active, email_verified_at, last_login_at, created_at, updated_at;

-- name: GetUserCredentialsByEmail :one
SELECT id, email, COALESCE(password_hash, '')::text AS password_hash, display_name, role, is_active, email_verified_at, created_at, updated_at
FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT id, email, display_name, role, is_active, email_verified_at, last_login_at, created_at, updated_at
FROM users
WHERE id = $1;

-- name: UpdateUserProfile :one
UPDATE users
SET display_name = $2, updated_at = now()
WHERE id = $1
RETURNING id, email, display_name, role, is_active, email_verified_at, last_login_at, created_at, updated_at;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2, updated_at = now()
WHERE id = $1;

-- name: MarkUserLogin :exec
UPDATE users
SET last_login_at = now(), updated_at = now()
WHERE id = $1;

-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, expires_at;

-- name: GetSessionAuth :one
SELECT s.id AS session_id,
       s.expires_at,
       s.revoked_at,
       s.last_seen_at,
       u.id AS user_id,
       u.email,
       u.display_name,
       u.role,
       u.is_active,
       u.email_verified_at,
       u.created_at AS user_created_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1;

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = now()
WHERE id = $1 AND last_seen_at < now() - interval '5 minutes';

-- name: RevokeSession :exec
UPDATE sessions
SET revoked_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeOtherSessions :exec
UPDATE sessions
SET revoked_at = now()
WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL;
