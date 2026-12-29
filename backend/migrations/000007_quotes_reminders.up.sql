CREATE TABLE motivational_quotes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    day_of_year smallint NOT NULL,
    quote text NOT NULL,
    author text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT motivational_quotes_day_of_year_key UNIQUE (day_of_year),
    CONSTRAINT motivational_quotes_day_of_year_range CHECK (day_of_year BETWEEN 1 AND 366),
    CONSTRAINT motivational_quotes_quote_nonblank CHECK (char_length(btrim(quote)) > 0)
);

CREATE TABLE reminder_preferences (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE reminder_logs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    reminder_date date NOT NULL,
    reminder_type text NOT NULL DEFAULT 'DAILY_2027',
    status reminder_status NOT NULL DEFAULT 'PENDING',
    attempt_count smallint NOT NULL DEFAULT 0,
    idempotency_key text NOT NULL,
    scheduled_for timestamptz NOT NULL,
    claimed_at timestamptz,
    sent_at timestamptz,
    provider_message_id text,
    reason_code text,
    error_message text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT reminder_logs_user_date_type_key UNIQUE (user_id, reminder_date, reminder_type),
    CONSTRAINT reminder_logs_idempotency_key_key UNIQUE (idempotency_key),
    CONSTRAINT reminder_logs_date_in_program CHECK (
        reminder_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31'
    ),
    CONSTRAINT reminder_logs_type_daily CHECK (reminder_type = 'DAILY_2027'),
    CONSTRAINT reminder_logs_attempt_count_range CHECK (attempt_count BETWEEN 0 AND 10),
    CONSTRAINT reminder_logs_idempotency_key_length CHECK (
        char_length(idempotency_key) BETWEEN 1 AND 256
    ),
    CONSTRAINT reminder_logs_sent_at_required CHECK (status <> 'SENT' OR sent_at IS NOT NULL)
);

CREATE INDEX idx_reminder_logs_dispatch ON reminder_logs (status, scheduled_for);
CREATE INDEX idx_reminder_logs_user_date ON reminder_logs (user_id, reminder_date DESC);

CREATE TABLE schema_metadata (
    key text PRIMARY KEY,
    value jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT schema_metadata_key_nonblank CHECK (char_length(btrim(key)) > 0)
);
