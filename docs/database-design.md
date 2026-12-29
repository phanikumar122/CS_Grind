# CS Grind 2027 — Database Design

**Status:** Phase 1 design — awaiting approval. No migrations have been created yet.
**Target:** PostgreSQL 16+ (reference: PostgreSQL 17).
**Companion docs:** [`architecture.md`](./architecture.md), [`resource-import.md`](./resource-import.md)

---

## 1. Conventions

- **Primary keys:** `uuid`, default `gen_random_uuid()` (built into PostgreSQL 13+; no extension needed). UUIDs are generated in the database; API paths expose them.
- **Instants:** `timestamptz`, always stored in UTC and serialized as RFC 3339.
- **Calendar days:** `date`, always interpreted as an `Asia/Kolkata` calendar day. Never derive a streak or program day from a UTC date.
- **Timestamps:** `created_at timestamptz NOT NULL DEFAULT now()`, `updated_at timestamptz NOT NULL DEFAULT now()`. Applications set `updated_at` explicitly on every mutation; there are no hidden `updated_at` triggers.
- **Email casing:** normalized to lowercase in the application before insert/update; a check constraint prevents mixed-case rows.
- **Enums:** PostgreSQL enum types for small, stable value sets. New values can be added with `ALTER TYPE ... ADD VALUE`; removing/renaming values requires a migration.
- **Deletes:** curriculum rows and import audit rows are protected with `RESTRICT` or retained. Resources are soft-deleted with `deleted_at`; users are deactivated with `is_active = false`; user-owned data cascades only if a user row is physically deleted (no UI does this).
- **JSONB:** used only where the shape is inherently dynamic (import mappings and raw rows, resource extra metadata, Excalidraw scenes, import summary). JSONB columns shaped as objects or arrays have `jsonb_typeof` checks.
- **No resource data seeded:** seeds contain curriculum structure and motivational quotes only. Resource rows are created solely through the import/admin workflow.

---

## 2. Entity relationship overview

```mermaid
erDiagram
    users ||--o{ sessions : "authenticates"
    users ||--o{ daily_completions : "records"
    users ||--o| streaks : "caches"
    users ||--o| reminder_preferences : "configures"
    users ||--o{ reminder_logs : "receives"
    users ||--o{ whiteboards : "owns"
    users ||--o{ resource_imports : "uploads"
    users ||--o{ resources : "creates_or_updates"

    subjects ||--o{ topics : "contains"
    topics ||--o{ subtopics : "contains"
    topics ||--o{ daily_schedules : "scheduled_as"
    subtopics ||--o{ daily_schedules : "daily_unit"

    resource_categories ||--o{ resources : "classifies"
    resource_imports ||--o{ resources : "first_source_import"
    resource_imports ||--o{ resource_import_rows : "stages"
    resources ||--o{ resource_import_rows : "matched_or_final"

    resources ||--o{ resource_topics : "linked"
    topics ||--o{ resource_topics : "tagged"
    subtopics ||--o{ resource_topics : "specific_subtopic"

    subjects ||--o{ whiteboards : "optional_subject"
    topics ||--o{ whiteboards : "optional_topic"
    subtopics ||--o{ whiteboards : "optional_subtopic"

    motivational_quotes
```

`motivational_quotes` and `schema_metadata` are standalone tables.

---

## 3. Extensions and enum types

```sql
CREATE EXTENSION IF NOT EXISTS pg_trgm; -- trigram search for admin resource lookup

CREATE TYPE study_track AS ENUM ('DSA', 'CORE_CS');
CREATE TYPE difficulty_level AS ENUM ('EASY', 'MEDIUM', 'HARD');
CREATE TYPE user_role AS ENUM ('USER', 'ADMIN');

CREATE TYPE resource_approval_status AS ENUM ('PENDING', 'APPROVED', 'REJECTED');
CREATE TYPE resource_source AS ENUM ('EXCEL_IMPORT', 'DISCOVERY', 'ADMIN');

CREATE TYPE import_status AS ENUM (
  'UPLOADED', 'PARSED', 'PREVIEW_READY', 'IMPORTING', 'IMPORTED', 'FAILED', 'CANCELLED'
);
CREATE TYPE import_row_status AS ENUM (
  'STAGED', 'NEW', 'UNCHANGED', 'UPDATE_AVAILABLE', 'RESTORE_AVAILABLE', 'DUPLICATE', 'ERROR'
);
CREATE TYPE import_row_action AS ENUM ('CREATE', 'UPDATE', 'RESTORE', 'SKIP', 'ERROR');

CREATE TYPE reminder_status AS ENUM ('PENDING', 'SENDING', 'SENT', 'FAILED', 'SKIPPED');
```

`UNIQUE NULLS NOT DISTINCT` and `ON DELETE SET NULL (column)` require PostgreSQL 15+; the target is 16+.

---

## 4. Tables

### 4.1 `users`

Accounts. Registration creates `USER` rows only; admin creation is a CLI operation.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `email` | `text` | `NOT NULL`, `UNIQUE`, `CHECK (email = lower(btrim(email)) AND email <> '')` |
| `password_hash` | `text` | `NOT NULL`; Argon2id PHC string |
| `display_name` | `text` | `NOT NULL`, `CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 100)` |
| `role` | `user_role` | `NOT NULL DEFAULT 'USER'` |
| `is_active` | `boolean` | `NOT NULL DEFAULT true` |
| `last_login_at` | `timestamptz` | nullable |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Indexes:** unique index implied by `UNIQUE(email)`.

---

### 4.2 `sessions`

Server-side login sessions. Only the SHA-256 hash of the cookie token is stored.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `token_hash` | `bytea` | `NOT NULL`, `UNIQUE`, `CHECK (octet_length(token_hash) = 32)` |
| `expires_at` | `timestamptz` | `NOT NULL`; login time + session TTL |
| `revoked_at` | `timestamptz` | nullable; set on logout/password change |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `last_seen_at` | `timestamptz` | `NOT NULL DEFAULT now()`; updated at most every 5 minutes |

**Indexes:**
- unique index on `token_hash` (session lookup)
- `idx_sessions_user_active (user_id) WHERE revoked_at IS NULL`
- `idx_sessions_expires_at (expires_at)` for cleanup

---

### 4.3 `subjects`

Top-level curriculum grouping. The seed contains the `DSA` subject on track `DSA` and 14 domain subjects on track `CORE_CS` (foundations, data/networks, backend, frontend, DevOps, architecture, advanced backend, AI foundations, Agentic AI, production AI, AI projects, cloud/platform, career, capstone). `subjects.code` is a free unique code; the DSA track uses exactly `DSA`.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `track` | `study_track` | `NOT NULL` |
| `code` | `text` | `NOT NULL`, `UNIQUE` (e.g., `DSA`, `OS`, `DBMS`, `CN`, `OOP`) |
| `name` | `text` | `NOT NULL` |
| `slug` | `text` | `NOT NULL`, `UNIQUE` |
| `description` | `text` | `NOT NULL DEFAULT ''` |
| `display_order` | `smallint` | `NOT NULL DEFAULT 0` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Indexes:** `idx_subjects_track_order (track, display_order)`.

---

### 4.4 `topics`

A topic groups related subtopics within one subject.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `subject_id` | `uuid` | `NOT NULL REFERENCES subjects(id) ON DELETE RESTRICT` |
| `title` | `text` | `NOT NULL`, non-blank |
| `slug` | `text` | `NOT NULL` |
| `description` | `text` | `NOT NULL DEFAULT ''` |
| `difficulty` | `difficulty_level` | `NOT NULL DEFAULT 'MEDIUM'`; default for subtopics |
| `estimated_minutes` | `smallint` | nullable, `CHECK (estimated_minutes > 0)` |
| `learning_objectives` | `text[]` | `NOT NULL DEFAULT '{}'`; ordered objectives |
| `display_order` | `smallint` | `NOT NULL DEFAULT 0` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `UNIQUE (subject_id, slug)`
- `idx_topics_subject_order (subject_id, display_order)`

---

### 4.5 `subtopics`

The daily unit of study. Every `daily_schedules` row points to exactly one subtopic.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `topic_id` | `uuid` | `NOT NULL REFERENCES topics(id) ON DELETE CASCADE` |
| `title` | `text` | `NOT NULL`, non-blank |
| `slug` | `text` | `NOT NULL` |
| `description` | `text` | `NOT NULL DEFAULT ''` |
| `learning_objectives` | `text[]` | `NOT NULL DEFAULT '{}'` |
| `difficulty` | `difficulty_level` | nullable; effective difficulty is `COALESCE(subtopic.difficulty, topic.difficulty)` |
| `estimated_minutes` | `smallint` | nullable, `CHECK (estimated_minutes > 0)`; falls back to topic |
| `display_order` | `smallint` | `NOT NULL DEFAULT 0` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `UNIQUE (topic_id, slug)`
- `UNIQUE (id, topic_id)` — target of composite foreign keys from `daily_schedules`, `resource_topics`, and `whiteboards`
- `idx_subtopics_topic_order (topic_id, display_order)`

---

### 4.6 `daily_schedules`

Exactly 365 rows for `DSA` and 365 rows for `CORE_CS`: 730 rows total.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `track` | `study_track` | `NOT NULL` |
| `day_number` | `smallint` | `NOT NULL`, `CHECK (day_number BETWEEN 1 AND 365)` |
| `scheduled_date` | `date` | `NOT NULL`; must equal 2027-01-01 + (day_number - 1) |
| `topic_id` | `uuid` | `NOT NULL REFERENCES topics(id) ON DELETE RESTRICT` |
| `subtopic_id` | `uuid` | `NOT NULL`; target of composite FK below |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints:**
- `UNIQUE (track, day_number)`
- `UNIQUE (track, scheduled_date)`
- `CHECK (scheduled_date = DATE '2027-01-01' + (day_number - 1))`
- `FOREIGN KEY (subtopic_id, topic_id) REFERENCES subtopics(id, topic_id) ON DELETE RESTRICT` — guarantees the subtopic belongs to the named topic.

**Indexes:** `idx_daily_schedules_topic (topic_id)`, `idx_daily_schedules_subtopic (subtopic_id)`.

**Not enforceable by a simple constraint:** `topics.subject.track = daily_schedules.track`. Curriculum is immutable at runtime and loaded only by the validated seed command, which rejects track mismatches; an integration test verifies every row.

---

### 4.7 `resource_categories`

Admin-managed taxonomy derived from spreadsheet category values and used for discovery. No categories are pre-populated with resource content.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `name` | `text` | `NOT NULL`, non-blank |
| `slug` | `text` | `NOT NULL`, `UNIQUE` |
| `description` | `text` | `NOT NULL DEFAULT ''` |
| `display_order` | `smallint` | `NOT NULL DEFAULT 0` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Indexes:** unique index on `lower(name)` to prevent case-only duplicate category names.

---

### 4.8 `resource_imports`

One row per uploaded workbook. Tracks the staged workflow and stores the complete mapping used for the import.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `uploaded_by` | `uuid` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` |
| `source_filename` | `text` | `NOT NULL`; original filename, display only |
| `file_sha256` | `char(64)` | `NOT NULL`, `CHECK (file_sha256 ~ '^[0-9a-f]{64}$')`; audit fingerprint, not unique (re-upload is allowed) |
| `file_size_bytes` | `integer` | `NOT NULL`, `CHECK (file_size_bytes > 0)` |
| `storage_key` | `text` | nullable; random key under private staging storage; cleared after cleanup |
| `source_deleted_at` | `timestamptz` | nullable; when the staged upload was removed |
| `sheet_name` | `text` | nullable until the admin selects a sheet |
| `header_row` | `integer` | nullable, `CHECK (header_row > 0)`; 1-based Excel row number |
| `detected_headers` | `jsonb` | `NOT NULL DEFAULT '[]'`; array of `{key, label, column_index}` |
| `column_mapping` | `jsonb` | `NOT NULL DEFAULT '{}'`; canonical field -> detected-header key(s) |
| `topic_value_mapping` | `jsonb` | `NOT NULL DEFAULT '{}'`; source value -> `{topic_id, subtopic_id}` |
| `category_value_mapping` | `jsonb` | `NOT NULL DEFAULT '{}'`; source value -> `{category_id}` or `{new_name}` |
| `status` | `import_status` | `NOT NULL DEFAULT 'UPLOADED'` |
| `total_rows` | `integer` | `NOT NULL DEFAULT 0`, `CHECK (total_rows >= 0)` |
| `error_rows` | `integer` | `NOT NULL DEFAULT 0`, `CHECK (error_rows >= 0)` |
| `summary` | `jsonb` | `NOT NULL DEFAULT '{}'`; counts by status/action, last preview timestamp |
| `error_message` | `text` | nullable; import-level failure only |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `completed_at` | `timestamptz` | nullable |
| `cancelled_at` | `timestamptz` | nullable |

**Indexes:** `idx_resource_imports_uploader (uploaded_by, created_at DESC)`, `idx_resource_imports_status (status, created_at DESC)`.

**Status flow:**

```
UPLOADED -> PARSED -> PREVIEW_READY -> IMPORTING -> IMPORTED
     |          |            |              |
     +----------+------------+--------------+--> FAILED (import-level error)
     +----------+------------+--------------+--> CANCELLED
PARSED / PREVIEW_READY / FAILED -> PREVIEW_READY  (re-run mapping/preview)
PREVIEW_READY -> PARSED                            (re-inspect with a different sheet/header row)
```

`UPLOADED`: file stored, no sheet parsed.
`PARSED`: sheet/header selected and raw rows staged.
`PREVIEW_READY`: mapping applied; rows have statuses/actions; no resource writes yet.
`IMPORTING`: transaction in progress (commit guard).
`IMPORTED`: committed successfully; terminal.
`FAILED`: import-level failure; may be re-previewed or cancelled.
`CANCELLED`: abandoned; staging data retained for audit or cleaned up per retention policy.

---

### 4.9 `resources`

Canonical learning resource. Identity is the normalized URL, not the title.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `title` | `text` | `NOT NULL`, `CHECK (char_length(btrim(title)) > 0)` |
| `url` | `text` | `NOT NULL`; trimmed original URL, `CHECK (url ~* '^https?://')` |
| `normalized_url` | `text` | `NOT NULL`; output of URL canonicalization |
| `url_hash` | `char(64)` | `NOT NULL`, `UNIQUE`, `CHECK (url_hash ~ '^[0-9a-f]{64}$')`; SHA-256 hex of `normalized_url` |
| `description` | `text` | `NOT NULL DEFAULT ''` |
| `category_id` | `uuid` | nullable, `REFERENCES resource_categories(id) ON DELETE SET NULL` |
| `metadata` | `jsonb` | `NOT NULL DEFAULT '{}'`, `CHECK (jsonb_typeof(metadata) = 'object')`; spreadsheet columns without a canonical field |
| `approval_status` | `resource_approval_status` | `NOT NULL DEFAULT 'PENDING'` |
| `source` | `resource_source` | `NOT NULL` |
| `source_import_id` | `uuid` | nullable, `REFERENCES resource_imports(id) ON DELETE SET NULL`; the import that first created it |
| `row_version` | `integer` | `NOT NULL DEFAULT 1`, `CHECK (row_version > 0)`; incremented on every mutation; used for optimistic conflict detection at import commit |
| `last_checked_at` | `timestamptz` | nullable; last URL availability check |
| `last_http_status` | `smallint` | nullable, `CHECK (last_http_status BETWEEN 100 AND 599)` |
| `created_by` | `uuid` | nullable, `REFERENCES users(id) ON DELETE SET NULL` |
| `updated_by` | `uuid` | nullable, `REFERENCES users(id) ON DELETE SET NULL` |
| `approved_by` | `uuid` | nullable, `REFERENCES users(id) ON DELETE SET NULL` |
| `approved_at` | `timestamptz` | nullable; set when approved, cleared when rejected |
| `deleted_at` | `timestamptz` | nullable; soft delete |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Indexes:**
- unique index on `url_hash`
- `idx_resources_visibility (approval_status, deleted_at)` for student-visible listing
- `idx_resources_category (category_id)`
- `idx_resources_created_at (created_at DESC)`
- GIN trigram indexes on `title` and `normalized_url` for admin search (`pg_trgm`); falls back to sequential scan for very short queries

**Rules:**
- `url` is the URL as supplied/edited (for display and preserving source information). `normalized_url` and `url_hash` are always recomputed by the application whenever `url` changes and are never accepted from client input.
- Soft-deleted resources keep their `url_hash`. Re-importing the same URL detects the existing deleted record and offers `RESTORE` in preview rather than creating a duplicate.
- Student APIs filter `approval_status = 'APPROVED' AND deleted_at IS NULL AND category...` (no category requirement).
- `metadata` merges keys; it is not a dumping ground for raw rows. Exact original rows remain in `resource_import_rows.raw_data`.

---

### 4.10 `resource_import_rows`

Staging, preview, and audit row for every source row in an import.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `import_id` | `uuid` | `NOT NULL REFERENCES resource_imports(id) ON DELETE CASCADE` |
| `row_number` | `integer` | `NOT NULL`, `CHECK (row_number > 0)`; original Excel row number |
| `raw_data` | `jsonb` | `NOT NULL`; exact source values keyed by detected header keys |
| `normalized_data` | `jsonb` | `NOT NULL DEFAULT '{}'`; mapped/normalized values and resolved topic/category references |
| `diff` | `jsonb` | nullable; `{field: {from, to}}` when a resource match exists |
| `errors` | `jsonb` | `NOT NULL DEFAULT '[]'`; `[{field, code, message}]` |
| `warnings` | `jsonb` | `NOT NULL DEFAULT '[]'` |
| `status` | `import_row_status` | `NOT NULL` |
| `proposed_action` | `import_row_action` | `NOT NULL DEFAULT 'SKIP'`; admin-editable for eligible rows |
| `merged_into_row_number` | `integer` | nullable; set when this row is an in-file duplicate folded into a group leader |
| `matched_resource_id` | `uuid` | nullable, `REFERENCES resources(id) ON DELETE SET NULL` |
| `matched_resource_version` | `integer` | nullable; `resources.row_version` observed at preview time |
| `final_resource_id` | `uuid` | nullable, `REFERENCES resources(id) ON DELETE SET NULL`; set at commit |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `UNIQUE (import_id, row_number)`
- `CHECK (merged_into_row_number IS NULL OR merged_into_row_number <> row_number)`
- `idx_import_rows_preview (import_id, status, row_number)`
- `idx_import_rows_matched_resource (matched_resource_id)`
- `idx_import_rows_final_resource (final_resource_id)`

**Row statuses and default actions:**

| `status` | Meaning | Allowed `proposed_action` | Default |
|---|---|---|---|
| `STAGED` | Raw row stored after sheet/header inspection; mapping not evaluated yet. | `SKIP` | `SKIP` |
| `NEW` | Valid row; URL not present in `resources`. | `CREATE`, `SKIP` | `CREATE` |
| `UNCHANGED` | Matches an existing active resource with no mapped differences. | `SKIP` | `SKIP` |
| `UPDATE_AVAILABLE` | Matches an existing resource and mapped fields differ. | `SKIP`, `UPDATE` | `SKIP` |
| `RESTORE_AVAILABLE` | Matches a soft-deleted resource. | `SKIP`, `RESTORE` | `SKIP` |
| `DUPLICATE` | Same normalized URL as another row in this import; folded into the leader. | `SKIP` | `SKIP` |
| `ERROR` | Failed validation (missing/invalid URL, title, unknown topic value, etc.). | `ERROR` | `ERROR` |

`matched_resource_version` is compared with the current `resources.row_version` at commit. A mismatch aborts the whole commit with `409 IMPORT_PREVIEW_STALE`; the admin re-runs preview. This prevents overwriting an admin edit made after the preview was generated.

---

### 4.11 `resource_topics`

Many-to-many association between resources and topics, optionally narrowed to a subtopic.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `resource_id` | `uuid` | `NOT NULL REFERENCES resources(id) ON DELETE CASCADE` |
| `topic_id` | `uuid` | `NOT NULL REFERENCES topics(id) ON DELETE RESTRICT` |
| `subtopic_id` | `uuid` | nullable; target of composite FK below |
| `created_by` | `uuid` | nullable, `REFERENCES users(id) ON DELETE SET NULL` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `UNIQUE NULLS NOT DISTINCT (resource_id, topic_id, subtopic_id)` — prevents duplicate links for topic-wide (`subtopic_id IS NULL`) and subtopic-specific associations. Requires PostgreSQL 15+.
- `FOREIGN KEY (subtopic_id, topic_id) REFERENCES subtopics(id, topic_id) ON DELETE RESTRICT` — a non-null subtopic must belong to the named topic; `MATCH SIMPLE` lets a null subtopic skip this check.
- `idx_resource_topics_lookup (topic_id, subtopic_id, resource_id)` for the daily resource query.
- `idx_resource_topics_resource (resource_id)`

**Semantics:**
- `subtopic_id IS NULL`: resource applies to every scheduled day under that topic.
- `subtopic_id IS NOT NULL`: resource applies only to days scheduled with that subtopic.
- A resource may have both a topic-wide link and specific subtopic links; queries deduplicate by resource ID.
- Import topic updates add links (union). They do not remove existing links; admins remove links explicitly in resource management.

---

### 4.12 `daily_completions`

Per-user, per-IST-calendar-day task state. One row maximum per user/day.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `schedule_date` | `date` | `NOT NULL`, `CHECK (schedule_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31')` |
| `dsa_completed_at` | `timestamptz` | nullable; first time DSA was marked complete |
| `core_completed_at` | `timestamptz` | nullable; first time Core CS was marked complete |
| `completed_at` | `timestamptz` | nullable; set when both are complete, cleared if either is unmarked |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `UNIQUE (user_id, schedule_date)` — prevents duplicate daily records; target of upserts.
- `CHECK ((dsa_completed_at IS NULL OR core_completed_at IS NULL) = (completed_at IS NULL))` — `completed_at` is non-null iff both tasks are complete.
- `CHECK (completed_at IS NULL OR completed_at = GREATEST(dsa_completed_at, core_completed_at))` — completion time matches the later task timestamp.
- Partial index `idx_daily_completions_completed (user_id, schedule_date) WHERE completed_at IS NOT NULL` for streak/progress scans.

**Write rules (service layer):**
- Only today's IST date may be upserted. Past and future dates are rejected with `409 COMPLETION_WINDOW_CLOSED`.
- Setting `true` on an already-true task is a no-op and does not change its timestamp.
- Setting a task to `false` nulls its timestamp and `completed_at`.
- When the second task becomes true, `completed_at = GREATEST(dsa_completed_at, core_completed_at)`, which equals `now()` for the second task. Marking both in one request uses a single timestamp.

---

### 4.13 `streaks`

One cached streak summary per user, recomputed from `daily_completions` in the same transaction as every completion mutation.

| Column | Type | Constraints / notes |
|---|---|---|
| `user_id` | `uuid` | PK, `REFERENCES users(id) ON DELETE CASCADE` |
| `current_streak` | `integer` | `NOT NULL DEFAULT 0`, `CHECK (current_streak BETWEEN 0 AND 365)`; chain ending at `last_completed_date` |
| `longest_streak` | `integer` | `NOT NULL DEFAULT 0`, `CHECK (longest_streak BETWEEN 0 AND 365)` |
| `total_completed_days` | `integer` | `NOT NULL DEFAULT 0`, `CHECK (total_completed_days BETWEEN 0 AND 365)` |
| `last_completed_date` | `date` | nullable, `CHECK (last_completed_date IS NULL OR last_completed_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31')` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints:**
- `CHECK (current_streak <= longest_streak)`
- `CHECK (total_completed_days >= longest_streak)`

**Semantics:** `current_streak` is *not* the effective streak shown to the user when a day is in progress or has been missed. The service projects the effective current streak using the current IST date as described in `architecture.md` §6.3. No background job mutates this table. A missing row is equivalent to all zeros.

---

### 4.14 `whiteboards`

Excalidraw scenes owned by a user.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `title` | `text` | `NOT NULL`, `CHECK (char_length(btrim(title)) BETWEEN 1 AND 160)` |
| `subject_id` | `uuid` | nullable, `REFERENCES subjects(id) ON DELETE SET NULL` |
| `topic_id` | `uuid` | nullable, `REFERENCES topics(id) ON DELETE SET NULL` |
| `subtopic_id` | `uuid` | nullable; target of composite FK below |
| `scene` | `jsonb` | `NOT NULL DEFAULT '{"type":"excalidraw","version":2,"elements":[],"appState":{},"files":{}}'`, `CHECK (jsonb_typeof(scene) = 'object')` |
| `scene_version` | `integer` | `NOT NULL DEFAULT 1`, `CHECK (scene_version > 0)`; optimistic concurrency token |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `FOREIGN KEY (subtopic_id, topic_id) REFERENCES subtopics(id, topic_id) ON DELETE SET NULL (subtopic_id)` — if a subtopic is removed, only the subtopic reference clears; the topic reference remains.
- `idx_whiteboards_owner_updated (user_id, updated_at DESC)`
- `idx_whiteboards_owner_subject (user_id, subject_id)`
- `idx_whiteboards_owner_topic (user_id, topic_id)`

**Rules:**
- Ownership is checked in every query (`WHERE id = $1 AND user_id = $2`); a mismatch returns 404.
- `PUT` updates `WHERE id = $1 AND user_id = $2 AND scene_version = $expected`, increments `scene_version`, and returns 409 if no row matched.
- Service validates scene size (target 5 MB), top-level keys, element count, and element `link` schemes (`http`, `https`, `mailto` only).
- `subject_id` must match the topic's subject, and `subtopic_id` must match `topic_id`, when those fields are set. The composite FK enforces subtopic -> topic; subject/topic consistency is enforced by the service and tests to avoid over-constraining optional null combinations.
- Deleting a whiteboard is a hard delete scoped to its owner. No soft delete is required by the product.

---

### 4.15 `motivational_quotes`

Seed table with one quote per day-of-year slot. The set is complete for 1..366.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `day_of_year` | `smallint` | `NOT NULL`, `UNIQUE`, `CHECK (day_of_year BETWEEN 1 AND 366)` |
| `quote` | `text` | `NOT NULL`, non-blank |
| `author` | `text` | nullable; only accurate attributions |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

Selection uses `EXTRACT(DOY FROM today_ist)::smallint`; 2027 uses slots 1..365 and slot 366 is ready for leap years. Seed validation fails if any slot 1..366 is missing or duplicated.

---

### 4.16 `reminder_preferences`

| Column | Type | Constraints / notes |
|---|---|---|
| `user_id` | `uuid` | PK, `REFERENCES users(id) ON DELETE CASCADE` |
| `enabled` | `boolean` | `NOT NULL DEFAULT false` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

The API/registration UI obtains explicit consent; a missing row or `enabled = false` means no reminder email. The reminder time (20:30 IST) and timezone are product constants, not per-user settings.

---

### 4.17 `reminder_logs`

One row per user, date, and reminder type. Acts as both delivery log and idempotency guard.

| Column | Type | Constraints / notes |
|---|---|---|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `reminder_date` | `date` | `NOT NULL`, `CHECK (reminder_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31')`; IST date |
| `reminder_type` | `text` | `NOT NULL DEFAULT 'DAILY_2027'`, `CHECK (reminder_type = 'DAILY_2027')` (expand via migration if new types are added) |
| `status` | `reminder_status` | `NOT NULL DEFAULT 'PENDING'` |
| `attempt_count` | `smallint` | `NOT NULL DEFAULT 0`, `CHECK (attempt_count BETWEEN 0 AND 10)` |
| `idempotency_key` | `text` | `NOT NULL`, `UNIQUE`, `CHECK (char_length(idempotency_key) <= 256)`; sent to Resend |
| `scheduled_for` | `timestamptz` | `NOT NULL`; `reminder_date` at 20:30 IST |
| `claimed_at` | `timestamptz` | nullable; last claim time, used for stale-lease recovery |
| `sent_at` | `timestamptz` | nullable |
| `provider_message_id` | `text` | nullable; Resend message ID |
| `reason_code` | `text` | nullable; e.g., `ALREADY_COMPLETED` for `SKIPPED` |
| `error_message` | `text` | nullable; sanitized provider/network error |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

**Constraints / indexes:**
- `UNIQUE (user_id, reminder_date, reminder_type)` — duplicate-email prevention at the database level
- `CHECK (status <> 'SENT' OR sent_at IS NOT NULL)`
- `idx_reminder_logs_dispatch (status, scheduled_for)` for worker polling/recovery
- `idx_reminder_logs_user_date (user_id, reminder_date DESC)`

**Status flow:**

```
(insert) PENDING -> SENDING -> SENT
                       |
                       +----> FAILED -> (retry) SENDING
PENDING -> SKIPPED (ALREADY_COMPLETED, etc.)
```

A stale `SENDING` row (lease older than the claim timeout) may be reclaimed as a retry while `attempt_count < 3` and the 24-hour provider idempotency window is still open. `SENT` rows are never claimed again. The unique `idempotency_key` is stable for the row, e.g., `csgrind-daily-2027-03-14-<user-uuid>`.

---

### 4.18 `schema_metadata` (support table)

Small key/value table for seed and schema bookkeeping, not user data.

| Column | Type | Constraints / notes |
|---|---|---|
| `key` | `text` | PK |
| `value` | `jsonb` | `NOT NULL` |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` |

Used for entries such as `curriculum_digest`, `quotes_digest`, and `seed_version` so seed runs can report what content produced the current database.

---

## 5. Cross-table integrity rules

| Rule | Enforcement |
|---|---|
| One completion row per user per day | `UNIQUE (user_id, schedule_date)` + upsert |
| `completed_at` matches both task timestamps | Two `CHECK` constraints on `daily_completions` |
| Schedule subtopic belongs to schedule topic | Composite FK `(subtopic_id, topic_id)` -> `subtopics(id, topic_id)` |
| Schedule topic's subject track matches schedule track | Seed validator + integration test; curriculum is read-only at runtime |
| Resource link's subtopic belongs to link's topic | Composite FK on `resource_topics`; `MATCH SIMPLE` allows a null subtopic |
| No duplicate resource per normalized URL | `UNIQUE (url_hash)` |
| No duplicate resource/topic/subtopic link | `UNIQUE NULLS NOT DISTINCT` on `resource_topics` |
| No duplicate daily reminder | `UNIQUE (user_id, reminder_date, reminder_type)` |
| Exactly 365 schedule days per track, contiguous | Seed validator + integration test (not expressible as a row constraint) |
| Student sees only approved, non-deleted resources | Service query predicate, covered by integration tests |
| Whiteboard subtopic belongs to topic | Composite FK `(subtopic_id, topic_id)` with `ON DELETE SET NULL (subtopic_id)` |
| Resource URL fields are derived from `url` only | Service + unit tests; `url_hash` UNIQUE prevents collisions/duplicates |

---

## 6. Key queries and index usage

### 6.1 Today's schedule with resources

```sql
SELECT ds.track, ds.day_number, ds.scheduled_date,
       s.id AS subject_id, s.name AS subject_name,
       t.id AS topic_id, t.title AS topic_title, t.difficulty AS topic_difficulty,
       st.id AS subtopic_id, st.title AS subtopic_title,
       COALESCE(st.difficulty, t.difficulty) AS effective_difficulty,
       COALESCE(st.estimated_minutes, t.estimated_minutes) AS estimated_minutes
FROM daily_schedules ds
JOIN topics t ON t.id = ds.topic_id
JOIN subjects s ON s.id = t.subject_id
JOIN subtopics st ON st.id = ds.subtopic_id AND st.topic_id = ds.topic_id
WHERE ds.scheduled_date = $1;  -- IST date computed by the service
```

Uses `UNIQUE (track, scheduled_date)` (or `(track, day_number)` if querying by day). Two rows are expected.

### 6.2 Day resources (student-visible)

```sql
SELECT DISTINCT r.id, r.title, r.url, r.description, r.metadata, r.category_id
FROM resource_topics rt
JOIN daily_schedules ds ON ds.topic_id = rt.topic_id
JOIN resources r ON r.id = rt.resource_id
WHERE ds.scheduled_date = $1
  AND ds.track = $2
  AND (rt.subtopic_id IS NULL OR rt.subtopic_id = ds.subtopic_id)
  AND r.approval_status = 'APPROVED'
  AND r.deleted_at IS NULL
ORDER BY r.title;
```

Uses `resource_topics` lookup index, `resources` visibility/unique indexes, and `daily_schedules` unique index.

### 6.3 Progress counts

```sql
SELECT
  COUNT(*) FILTER (WHERE dsa_completed_at IS NOT NULL)  AS dsa_done,
  COUNT(*) FILTER (WHERE core_completed_at IS NOT NULL) AS core_done,
  COUNT(*) FILTER (WHERE completed_at IS NOT NULL)      AS full_days
FROM daily_completions
WHERE user_id = $1
  AND schedule_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31';
```

The partial completed index serves the `full_days` scan; the unique index serves all three counts.

### 6.4 Streak recomputation

Inside the completion transaction:

```sql
SELECT schedule_date
FROM daily_completions
WHERE user_id = $1 AND completed_at IS NOT NULL
ORDER BY schedule_date;
```

The service scans at most 365 dates in Go to compute `current_chain`, `longest_streak`, and `total_completed_days`, then upserts `streaks`. Doing this in Go keeps the boundary rules explicit and unit-testable. A repair command can call the same function for one user or all users.

### 6.5 Activity calendar

```sql
SELECT gs::date AS schedule_date, dc.dsa_completed_at, dc.core_completed_at, dc.completed_at
FROM generate_series(DATE '2027-01-01', DATE '2027-12-31', INTERVAL '1 day') AS gs
LEFT JOIN daily_completions dc
  ON dc.user_id = $1 AND dc.schedule_date = gs::date
ORDER BY gs;
```

The service maps absent rows to all-false completion flags and adds day numbers and phase flags.

### 6.6 Resource matching during import preview

For each normalized URL hash:

```sql
SELECT id, row_version, approval_status, deleted_at
FROM resources
WHERE url_hash = $1;
```

The unique index makes this an index-only/primary lookup. The same URL rows in one import are grouped in memory before this lookup.

---

## 7. State machines

### 7.1 Resource approval

```
PENDING  -> APPROVED  (sets approved_by/approved_at, increments row_version)
PENDING  -> REJECTED
APPROVED -> REJECTED  (clears approved_at, increments row_version)
REJECTED -> APPROVED
```

`deleted_at` is independent of approval. Visible to students only when `APPROVED` and `deleted_at IS NULL`. Every approval edit increments `row_version`.

### 7.2 Import and row actions

- Import status flow: see §4.8.
- Only `PREVIEW_READY` imports may be committed. The commit locks the import row and verifies `status`.
- Allowed admin action changes on preview rows:
  - `STAGED`: `SKIP` only (rows are re-evaluated from `raw_data` when mapping runs)
  - `NEW`: `CREATE` <-> `SKIP`
  - `UPDATE_AVAILABLE`: `SKIP` <-> `UPDATE`
  - `RESTORE_AVAILABLE`: `SKIP` <-> `RESTORE`
  - `UNCHANGED`, `DUPLICATE`: `SKIP` only
  - `ERROR`: `ERROR` only (excluded from commit)
- After an import is `IMPORTED` or `CANCELLED`, rows are read-only.

### 7.3 Reminder delivery

- See §4.17. `SENT` and `SKIPPED` are terminal. `FAILED` may be retried within the send/catch-up window and attempt cap. `PENDING`/`SENDING` rows are recovered by the worker.
- Worker eligibility and window rules live in `architecture.md` §10.

---

## 8. Migration plan

Migrations are plain SQL files managed by `golang-migrate`, stored only in `backend/migrations/`.

| Migration | Contents |
|---|---|
| `000001_extensions_and_enums` | `pg_trgm`; all enum types. |
| `000002_auth` | `users`, `sessions`. |
| `000003_curriculum` | `subjects`, `topics`, `subtopics`, `daily_schedules`. |
| `000004_resources` | `resource_categories`, `resource_imports`, `resources`, `resource_import_rows`, `resource_topics` (in that dependency order). |
| `000005_progress` | `daily_completions`, `streaks`. |
| `000006_whiteboards` | `whiteboards`. |
| `000007_quotes_reminders` | `motivational_quotes`, `reminder_preferences`, `reminder_logs`, `schema_metadata`. |

Rules:
- The API and worker never auto-migrate on startup. Deployment runs `migrate up` as a separate step/job.
- Every migration has a matching `down` file that drops objects in reverse dependency order. Down migrations are for development/rollback drills, not routine production rollback (restore from backup for destructive production incidents).
- Constraints that need composite keys create the prerequisite `UNIQUE` constraints in the same migration block (e.g., `subtopics(id, topic_id)` before referencing tables).
- Indexes for query patterns are created alongside their tables; new indexes are added only with a measured query need.
- Seeds are not migrations. `cmd/seed` validates first, then upserts by natural key and records digests in `schema_metadata`. Seed content changes are applied by re-running the seed command, not by editing historical migrations.
- The integration suite runs all migrations on a fresh database and checks every constraint listed in this document.

---

## 9. Retention and cleanup

- Superseded/expired sessions: deleted opportunistically (e.g., a maintenance command) after `expires_at` is well past; revoked sessions may be kept for a short audit period.
- Import staging files: deleted after commit/cancel and on a TTL sweep (`IMPORT_TTL_HOURS`, default 24). Import rows/logs remain for audit.
- `resource_import_rows.raw_data` is retained so original spreadsheet information is never lost when canonical resources are edited.
- Reminder logs: retained through the program plus a reasonable audit window; no automatic deletion in v1.
- Soft-deleted resources: retained; admins can view/restore them. No automatic purge in v1.
- Whiteboards are hard-deleted on owner request.
