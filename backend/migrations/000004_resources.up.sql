CREATE TABLE resource_categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    slug text NOT NULL,
    description text NOT NULL DEFAULT '',
    display_order smallint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_categories_slug_key UNIQUE (slug),
    CONSTRAINT resource_categories_name_nonblank CHECK (char_length(btrim(name)) > 0),
    CONSTRAINT resource_categories_slug_nonblank CHECK (char_length(btrim(slug)) > 0)
);

CREATE UNIQUE INDEX resource_categories_name_lower_key ON resource_categories (lower(name));

CREATE TABLE resource_imports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    uploaded_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    source_filename text NOT NULL,
    file_sha256 char(64) NOT NULL,
    file_size_bytes integer NOT NULL,
    storage_key text,
    source_deleted_at timestamptz,
    sheet_name text,
    header_row integer,
    detected_headers jsonb NOT NULL DEFAULT '[]'::jsonb,
    column_mapping jsonb NOT NULL DEFAULT '{}'::jsonb,
    topic_value_mapping jsonb NOT NULL DEFAULT '{}'::jsonb,
    category_value_mapping jsonb NOT NULL DEFAULT '{}'::jsonb,
    status import_status NOT NULL DEFAULT 'UPLOADED',
    total_rows integer NOT NULL DEFAULT 0,
    error_rows integer NOT NULL DEFAULT 0,
    summary jsonb NOT NULL DEFAULT '{}'::jsonb,
    error_message text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    cancelled_at timestamptz,
    CONSTRAINT resource_imports_file_sha256_check CHECK (file_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT resource_imports_file_size_positive CHECK (file_size_bytes > 0),
    CONSTRAINT resource_imports_header_row_positive CHECK (header_row IS NULL OR header_row > 0),
    CONSTRAINT resource_imports_counts_nonnegative CHECK (total_rows >= 0 AND error_rows >= 0),
    CONSTRAINT resource_imports_detected_headers_array CHECK (jsonb_typeof(detected_headers) = 'array'),
    CONSTRAINT resource_imports_column_mapping_object CHECK (jsonb_typeof(column_mapping) = 'object'),
    CONSTRAINT resource_imports_topic_mapping_object CHECK (jsonb_typeof(topic_value_mapping) = 'object'),
    CONSTRAINT resource_imports_category_mapping_object CHECK (jsonb_typeof(category_value_mapping) = 'object'),
    CONSTRAINT resource_imports_summary_object CHECK (jsonb_typeof(summary) = 'object')
);

CREATE INDEX idx_resource_imports_uploader ON resource_imports (uploaded_by, created_at DESC);
CREATE INDEX idx_resource_imports_status ON resource_imports (status, created_at DESC);

CREATE TABLE resources (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL,
    url text NOT NULL,
    normalized_url text NOT NULL,
    url_hash char(64) NOT NULL,
    description text NOT NULL DEFAULT '',
    category_id uuid REFERENCES resource_categories (id) ON DELETE SET NULL,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    approval_status resource_approval_status NOT NULL DEFAULT 'PENDING',
    source resource_source NOT NULL,
    source_import_id uuid REFERENCES resource_imports (id) ON DELETE SET NULL,
    row_version integer NOT NULL DEFAULT 1,
    last_checked_at timestamptz,
    last_http_status smallint,
    created_by uuid REFERENCES users (id) ON DELETE SET NULL,
    updated_by uuid REFERENCES users (id) ON DELETE SET NULL,
    approved_by uuid REFERENCES users (id) ON DELETE SET NULL,
    approved_at timestamptz,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resources_url_hash_key UNIQUE (url_hash),
    CONSTRAINT resources_title_nonblank CHECK (char_length(btrim(title)) > 0),
    CONSTRAINT resources_url_http CHECK (url ~* '^https?://' AND char_length(url) <= 2048),
    CONSTRAINT resources_url_hash_format CHECK (url_hash ~ '^[0-9a-f]{64}$'),
    CONSTRAINT resources_metadata_object CHECK (jsonb_typeof(metadata) = 'object'),
    CONSTRAINT resources_row_version_positive CHECK (row_version > 0),
    CONSTRAINT resources_last_http_status_range CHECK (
        last_http_status IS NULL OR last_http_status BETWEEN 100 AND 599
    )
);

CREATE INDEX idx_resources_visibility ON resources (approval_status, deleted_at);
CREATE INDEX idx_resources_category ON resources (category_id);
CREATE INDEX idx_resources_created_at ON resources (created_at DESC);
CREATE INDEX idx_resources_title_trgm ON resources USING gin (title gin_trgm_ops);
CREATE INDEX idx_resources_normalized_url_trgm ON resources USING gin (normalized_url gin_trgm_ops);

CREATE TABLE resource_import_rows (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    import_id uuid NOT NULL REFERENCES resource_imports (id) ON DELETE CASCADE,
    row_number integer NOT NULL,
    raw_data jsonb NOT NULL,
    normalized_data jsonb NOT NULL DEFAULT '{}'::jsonb,
    diff jsonb,
    errors jsonb NOT NULL DEFAULT '[]'::jsonb,
    warnings jsonb NOT NULL DEFAULT '[]'::jsonb,
    status import_row_status NOT NULL,
    proposed_action import_row_action NOT NULL DEFAULT 'SKIP',
    merged_into_row_number integer,
    matched_resource_id uuid REFERENCES resources (id) ON DELETE SET NULL,
    matched_resource_version integer,
    final_resource_id uuid REFERENCES resources (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_import_rows_import_row_key UNIQUE (import_id, row_number),
    CONSTRAINT resource_import_rows_row_number_positive CHECK (row_number > 0),
    CONSTRAINT resource_import_rows_not_self_merged CHECK (
        merged_into_row_number IS NULL OR merged_into_row_number <> row_number
    ),
    CONSTRAINT resource_import_rows_raw_object CHECK (jsonb_typeof(raw_data) = 'object'),
    CONSTRAINT resource_import_rows_normalized_object CHECK (jsonb_typeof(normalized_data) = 'object'),
    CONSTRAINT resource_import_rows_diff_object CHECK (diff IS NULL OR jsonb_typeof(diff) = 'object'),
    CONSTRAINT resource_import_rows_errors_array CHECK (jsonb_typeof(errors) = 'array'),
    CONSTRAINT resource_import_rows_warnings_array CHECK (jsonb_typeof(warnings) = 'array')
);

CREATE INDEX idx_import_rows_preview ON resource_import_rows (import_id, status, row_number);
CREATE INDEX idx_import_rows_matched_resource ON resource_import_rows (matched_resource_id);
CREATE INDEX idx_import_rows_final_resource ON resource_import_rows (final_resource_id);

CREATE TABLE resource_topics (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_id uuid NOT NULL REFERENCES resources (id) ON DELETE CASCADE,
    topic_id uuid NOT NULL REFERENCES topics (id) ON DELETE RESTRICT,
    subtopic_id uuid,
    created_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT resource_topics_unique UNIQUE NULLS NOT DISTINCT (resource_id, topic_id, subtopic_id),
    CONSTRAINT resource_topics_subtopic_topic_fk FOREIGN KEY (subtopic_id, topic_id)
        REFERENCES subtopics (id, topic_id) ON DELETE RESTRICT
);

CREATE INDEX idx_resource_topics_lookup ON resource_topics (topic_id, subtopic_id, resource_id);
CREATE INDEX idx_resource_topics_resource ON resource_topics (resource_id);
