CREATE TABLE daily_completions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    schedule_date date NOT NULL,
    dsa_completed_at timestamptz,
    core_completed_at timestamptz,
    completed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT daily_completions_user_date_key UNIQUE (user_id, schedule_date),
    CONSTRAINT daily_completions_date_in_program CHECK (
        schedule_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31'
    ),
    CONSTRAINT daily_completions_completed_at_consistent CHECK (
        (dsa_completed_at IS NULL OR core_completed_at IS NULL) = (completed_at IS NULL)
    ),
    CONSTRAINT daily_completions_completed_at_matches_latest CHECK (
        completed_at IS NULL OR completed_at = GREATEST(dsa_completed_at, core_completed_at)
    )
);

CREATE INDEX idx_daily_completions_completed
    ON daily_completions (user_id, schedule_date)
    WHERE completed_at IS NOT NULL;

CREATE TABLE streaks (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    current_streak integer NOT NULL DEFAULT 0,
    longest_streak integer NOT NULL DEFAULT 0,
    total_completed_days integer NOT NULL DEFAULT 0,
    last_completed_date date,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT streaks_current_range CHECK (current_streak BETWEEN 0 AND 365),
    CONSTRAINT streaks_longest_range CHECK (longest_streak BETWEEN 0 AND 365),
    CONSTRAINT streaks_total_range CHECK (total_completed_days BETWEEN 0 AND 365),
    CONSTRAINT streaks_current_le_longest CHECK (current_streak <= longest_streak),
    CONSTRAINT streaks_total_ge_longest CHECK (total_completed_days >= longest_streak),
    CONSTRAINT streaks_last_completed_in_program CHECK (
        last_completed_date IS NULL
        OR last_completed_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31'
    )
);
