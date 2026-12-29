CREATE TABLE subjects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    track study_track NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text NOT NULL DEFAULT '',
    display_order smallint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT subjects_code_key UNIQUE (code),
    CONSTRAINT subjects_slug_key UNIQUE (slug),
    CONSTRAINT subjects_code_nonblank CHECK (char_length(btrim(code)) > 0),
    CONSTRAINT subjects_name_nonblank CHECK (char_length(btrim(name)) > 0),
    CONSTRAINT subjects_slug_nonblank CHECK (char_length(btrim(slug)) > 0)
);

CREATE INDEX idx_subjects_track_order ON subjects (track, display_order);

CREATE TABLE topics (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE RESTRICT,
    title text NOT NULL,
    slug text NOT NULL,
    description text NOT NULL DEFAULT '',
    difficulty difficulty_level NOT NULL DEFAULT 'MEDIUM',
    estimated_minutes smallint,
    learning_objectives text[] NOT NULL DEFAULT '{}',
    display_order smallint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT topics_subject_slug_key UNIQUE (subject_id, slug),
    CONSTRAINT topics_title_nonblank CHECK (char_length(btrim(title)) > 0),
    CONSTRAINT topics_slug_nonblank CHECK (char_length(btrim(slug)) > 0),
    CONSTRAINT topics_estimated_minutes_positive CHECK (estimated_minutes IS NULL OR estimated_minutes > 0)
);

CREATE INDEX idx_topics_subject_order ON topics (subject_id, display_order);

CREATE TABLE subtopics (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id uuid NOT NULL REFERENCES topics (id) ON DELETE CASCADE,
    title text NOT NULL,
    slug text NOT NULL,
    description text NOT NULL DEFAULT '',
    learning_objectives text[] NOT NULL DEFAULT '{}',
    difficulty difficulty_level,
    estimated_minutes smallint,
    display_order smallint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT subtopics_topic_slug_key UNIQUE (topic_id, slug),
    CONSTRAINT subtopics_id_topic_key UNIQUE (id, topic_id),
    CONSTRAINT subtopics_title_nonblank CHECK (char_length(btrim(title)) > 0),
    CONSTRAINT subtopics_slug_nonblank CHECK (char_length(btrim(slug)) > 0),
    CONSTRAINT subtopics_estimated_minutes_positive CHECK (estimated_minutes IS NULL OR estimated_minutes > 0)
);

CREATE INDEX idx_subtopics_topic_order ON subtopics (topic_id, display_order);

CREATE TABLE daily_schedules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    track study_track NOT NULL,
    day_number smallint NOT NULL,
    scheduled_date date NOT NULL,
    topic_id uuid NOT NULL REFERENCES topics (id) ON DELETE RESTRICT,
    subtopic_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT daily_schedules_track_day_key UNIQUE (track, day_number),
    CONSTRAINT daily_schedules_track_date_key UNIQUE (track, scheduled_date),
    CONSTRAINT daily_schedules_day_number_range CHECK (day_number BETWEEN 1 AND 365),
    CONSTRAINT daily_schedules_date_matches_day CHECK (
        scheduled_date = DATE '2027-01-01' + (day_number - 1)
    ),
    CONSTRAINT daily_schedules_subtopic_topic_fk FOREIGN KEY (subtopic_id, topic_id)
        REFERENCES subtopics (id, topic_id) ON DELETE RESTRICT
);

CREATE INDEX idx_daily_schedules_topic ON daily_schedules (topic_id);
CREATE INDEX idx_daily_schedules_subtopic ON daily_schedules (subtopic_id);
