-- Provider-only accounts have no local password. Existing password hashes stay intact.
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;

CREATE TABLE oauth_accounts (
    provider text NOT NULL CHECK (provider IN ('google', 'github')),
    subject text NOT NULL CHECK (char_length(subject) BETWEEN 1 AND 255),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, subject),
    UNIQUE (user_id, provider)
);

CREATE TABLE oauth_flows (
    state_hash bytea PRIMARY KEY CHECK (octet_length(state_hash) = 32),
    browser_hash bytea NOT NULL CHECK (octet_length(browser_hash) = 32),
    provider text NOT NULL CHECK (provider IN ('google', 'github')),
    verifier text NOT NULL,
    next_path text NOT NULL,
    link_user_id uuid REFERENCES users(id) ON DELETE CASCADE,
    link_session_id uuid REFERENCES sessions(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    CHECK ((link_user_id IS NULL) = (link_session_id IS NULL))
);
CREATE INDEX idx_oauth_flows_expires ON oauth_flows(expires_at);
