-- name: CreateOAuthUser :one
INSERT INTO users (email, display_name) VALUES ($1, $2)
RETURNING id;

-- name: GetOAuthAccountUser :one
SELECT user_id FROM oauth_accounts WHERE provider = $1 AND subject = $2;

-- name: ListOAuthProvidersByUser :many
SELECT provider FROM oauth_accounts WHERE user_id = $1 ORDER BY provider;

-- name: LinkOAuthAccount :exec
INSERT INTO oauth_accounts(provider, subject, user_id) VALUES ($1, $2, $3);

-- name: CreateOAuthFlow :exec
INSERT INTO oauth_flows(state_hash, browser_hash, provider, verifier, next_path, link_user_id, link_session_id, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ConsumeOAuthFlow :one
DELETE FROM oauth_flows
WHERE state_hash = $1 AND browser_hash = $2 AND provider = $3 AND expires_at > now()
RETURNING *;

-- name: DeleteExpiredOAuthFlows :exec
DELETE FROM oauth_flows WHERE expires_at <= now();
