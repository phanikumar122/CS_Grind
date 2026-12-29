CREATE TABLE whiteboards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title text NOT NULL,
    subject_id uuid REFERENCES subjects (id) ON DELETE SET NULL,
    topic_id uuid REFERENCES topics (id) ON DELETE SET NULL,
    subtopic_id uuid,
    scene jsonb NOT NULL DEFAULT '{"type":"excalidraw","version":2,"elements":[],"appState":{},"files":{}}'::jsonb,
    scene_version integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT whiteboards_title_length CHECK (char_length(btrim(title)) BETWEEN 1 AND 160),
    CONSTRAINT whiteboards_scene_object CHECK (jsonb_typeof(scene) = 'object'),
    CONSTRAINT whiteboards_scene_version_positive CHECK (scene_version > 0),
    CONSTRAINT whiteboards_subtopic_topic_fk FOREIGN KEY (subtopic_id, topic_id)
        REFERENCES subtopics (id, topic_id) ON DELETE SET NULL (subtopic_id)
);

CREATE INDEX idx_whiteboards_owner_updated ON whiteboards (user_id, updated_at DESC);
CREATE INDEX idx_whiteboards_owner_subject ON whiteboards (user_id, subject_id);
CREATE INDEX idx_whiteboards_owner_topic ON whiteboards (user_id, topic_id);
