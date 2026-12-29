ALTER TABLE users ADD COLUMN email_verified_at timestamptz;
-- Provider identities were accepted only after the provider verified the email.
UPDATE users SET email_verified_at = now()
WHERE password_hash IS NULL AND EXISTS (SELECT 1 FROM oauth_accounts a WHERE a.user_id = users.id);

CREATE TABLE account_action_tokens (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    purpose text NOT NULL CHECK (purpose IN ('reset', 'verify')),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    PRIMARY KEY (user_id, purpose)
);
CREATE INDEX idx_account_action_expiry ON account_action_tokens(expires_at);

-- Catch-up work deliberately never changes daily_completions or streaks.
CREATE TABLE catchup_completions (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    schedule_date date NOT NULL,
    track study_track NOT NULL,
    completed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, schedule_date, track)
);
CREATE TABLE weekly_reflections (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    week_start date NOT NULL CHECK (extract(isodow FROM week_start) = 1),
    reflection text NOT NULL CHECK (char_length(reflection) <= 4000),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, week_start)
);
