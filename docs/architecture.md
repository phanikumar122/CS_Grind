# CS Grind 2027 — System Architecture

**Status:** Phases 1–5 and 7–10 implemented. Generic Excel import/resource management remains deferred. The user-authorized curated resource catalogue is implemented; see [resource collector](../resource-collector/README.md). See the repository README for the current state.
**Last updated:** 2026-12-29
**Scope:** Architecture baseline for CS Grind 2027, a single-user-focused (but multi-account capable) placement preparation platform covering 2027-01-01 through 2027-12-31 in the `Asia/Kolkata` timezone.

---

## 1. Product invariants

These rules drive most of the design. They should not be changed accidentally during implementation.

| Area | Rule |
|---|---|
| Program window | 365 days: `2027-01-01` is Day 1; `2027-12-31` is Day 365. |
| Timezone | Every "today", day number, streak boundary, activity date, and reminder date is computed in `Asia/Kolkata` (IST), never in the browser's or server's local timezone. |
| Daily unit | Each day has exactly one DSA schedule item and one Core CS schedule item. Each item is a subtopic under a topic under a subject. |
| Successful day | A day is complete only when **both** the DSA and Core CS tasks are marked complete. |
| Completion window | Users may mark or unmark tasks **only for the current IST program day**. Past days are read-only; future days are locked. This keeps streaks and historical progress honest. |
| Duplicate prevention | At most one completion record per `(user_id, schedule_date)`. Mutations are idempotent. |
| Streak integrity | Streaks never reset on logout, browser changes, or session expiry. They change only when completions change or when an IST day passes without a completed day. |
| Resources | A user-authorized curated catalogue provides checked public links with subject/topic/subtopic bindings. The generic Excel importer is still a design. |
| Whiteboard | Open-source Excalidraw only (`@excalidraw/excalidraw`, MIT). Drawings are stored in our own PostgreSQL database, not in a third-party cloud. |
| Scope | No features outside the agreed specification. The user authorized curated public resource collection; unrestricted discovery and generic import/admin tooling remain deferred. |

### 1.1 Program phases relative to IST today

| Phase | Condition | Dashboard behaviour |
|---|---|---|
| `BEFORE_START` | today < 2027-01-01 | Show countdown and preview of Day 1. Completion disabled. Streak is 0. |
| `ACTIVE` | 2027-01-01 <= today <= 2027-12-31 | Today's schedule is live. Completion enabled for today only. Reminder scheduler runs at 20:30 IST. |
| `AFTER_END` | today > 2027-12-31 | Review mode: full schedule, calendar, final progress and final streak. Completion disabled. |

Day number is derived from the IST date, not stored in a session or cookie:

```
dayNumber = daysBetween(2027-01-01, todayIST) + 1   // valid only in ACTIVE phase
```

### 1.2 Progress definitions

Let `DSA` = number of days with `dsa_completed_at IS NOT NULL`, `CORE` = number of days with `core_completed_at IS NOT NULL`, and `FULL` = number of days with `completed_at IS NOT NULL` (both tasks done). The denominator is always the full 365-day plan, so percentages do not shrink or shift when viewed mid-year.

| Metric | Formula |
|---|---|
| DSA progress | `DSA / 365 * 100` |
| Core CS progress | `CORE / 365 * 100` |
| Overall preparation progress | `(DSA + CORE) / 730 * 100` — every completed task is one of 730 planned task units |
| Completed study days | `FULL` |
| Current streak | Consecutive completed days ending at the reference day (see 4.2) |
| Longest streak | Longest consecutive run of completed days in 2027 |
| Total completed days | `FULL` |

The landing page shows **2027 calendar progress** (how far through the year the program is) to visitors, and personal preparation progress when signed in. These are labelled differently so they are not confused.

---

## 2. Stack decision (ADR-001)

| Concern | Decision |
|---|---|
| Frontend | Next.js (App Router), React, TypeScript (strict), Tailwind CSS, shadcn/ui, Lucide icons. Versions pinned at scaffold time. |
| Backend HTTP | **Go + Chi v5**, using idiomatic `net/http` handlers and middleware. |
| Database access | **sqlc + pgx/v5** with hand-written SQL. |
| Database | PostgreSQL 16+ (target PostgreSQL 17), `gen_random_uuid()` primary keys, `timestamptz` for instants, `date` for IST calendar days. |
| Migrations | **golang-migrate** with plain SQL files in `backend/migrations/`. |
| Authentication | Opaque server-side **sessions** in PostgreSQL, delivered in an `HttpOnly` cookie. Not JWT. |
| Passwords | Argon2id (64 MiB, 3 iterations, 2 lanes, 16-byte salt, 32-byte key), PHC-encoded hash. |
| Email | Resend REST API, called only from the Go worker. |
| Reminder scheduler | Separate Go worker binary on a cron schedule in IST, with database-backed idempotency. |
| Whiteboard | `@excalidraw/excalidraw` (MIT), client-only React component, scenes stored as JSONB. |
| File parsing | `excelize/v2` in Go for `.xlsx` import. |
| Testing | Go unit tests, `httptest` handler tests, PostgreSQL integration tests (testcontainers-go), Vitest/RTL for critical UI, Playwright smoke E2E in Phase 10. |
| Deployment | Docker Compose: PostgreSQL, migration job, API, worker, Next.js, Caddy reverse proxy on one origin. |

### 2.1 Why Chi instead of Gin

- Chi is a thin router over `net/http`. Handlers, middleware, and tests use standard library types, so there is no framework-specific context or binding magic to learn or work around.
- Our API is a small, explicit REST surface. Gin's main advantages (binding, validation, large middleware catalogue) are mostly replaced by one JSON helper and `go-playground/validator`, while Chi keeps the dependency surface smaller and the code more idiomatic Go.
- Chi middleware (`RequestID`, `RealIP` only behind trusted proxies, `Recoverer`, `Timeout`) is easy to reason about and replace.
- Either framework would work. Chi is chosen for simplicity and longevity, not because Gin is unsuitable.

### 2.2 Why sqlc instead of GORM

- The hard parts of this product are aggregate and invariants-heavy: streak recomputation, progress queries, transactional Excel import commits with conflict detection, idempotent reminder claims, and partial-index-backed duplicate checks. These are clearer as explicit SQL than as ORM query chains.
- sqlc generates type-safe Go from SQL and the migration schema at build time. SQL injection protection comes from generated parameterized queries; we never concatenate user input into SQL.
- GORM would speed up simple CRUD but hide query plans and make complex upserts/`FOR UPDATE SKIP LOCKED`/lateral queries awkward. We still keep repositories thin so handlers and services never see generated query types directly.

### 2.3 Why server sessions instead of JWT

- Logout, "log out everywhere", password-change revocation, and session expiry are immediate with a database-backed session. JWTs cannot be revoked without a denylist, which reintroduces server state.
- The browser never holds a token in JavaScript-accessible storage. The session cookie is `HttpOnly; Secure; SameSite=Lax`, with CSRF protection for unsafe methods.
- This is a first-party web app, not a third-party API consumed by mobile clients, so JWT's stateless benefits do not pay for its complexity.

### 2.4 Why a separate worker binary

- The API may run multiple replicas or restart independently of scheduled email work. Embedding cron in every API replica risks duplicate or missed sends.
- A single-purpose `cmd/worker` process owns the 20:30 IST schedule, Resend integration, retries, and delivery logs. Database constraints and claims make it safe even if more than one worker runs later.

---

## 3. System topology

```mermaid
flowchart LR
    B[Browser: Next.js UI] -->|HTTPS, same origin| P[Caddy reverse proxy]
    P -->|/api/* and /healthz| A[Go API: cmd/api]
    P -->|everything else| W[Next.js web]
    A --> DB[(PostgreSQL)]
    W -->|/api rewrite in dev only| A
    R[Go worker: cmd/worker] --> DB
    R -->|HTTPS| RS[Resend API]
    C[CLI: migrate / seed / admin] --> DB
    X[Optional resource collector] -. later, if approved .-> DB
```

- **Browser -> Caddy -> same origin.** `/api/*` is proxied directly to the Go API; all other paths go to Next.js. Cookies are first-party, CORS is not needed in production, and the browser always calls relative URLs such as `/api/v1/dashboard/today`.
- **Next.js development.** `next.config` rewrites `/api/:path*` to the local Go API (`http://localhost:8080`). The browser still sees a same-origin request, so cookies and CSRF behave as in production.
- **Worker.** Runs separately from the API, reads the same database, and is the only process holding `RESEND_API_KEY`. The API can read reminder preferences but never sends email.
- **No Redis, no external queue.** For this scale, PostgreSQL is the queue and source of truth. This keeps deployment to one database plus stateless app processes.

### 3.1 Reference deployment

- One small VPS or container host running Docker Compose behind Caddy with automatic TLS.
- Managed PostgreSQL is also supported (any provider offering PostgreSQL 16+); nothing depends on superuser access except creating `pg_trgm`, which is available on standard managed offerings.
- API and worker use the same backend image with different entrypoints. Migrations run as a one-shot Compose job before API/worker start.
- If Next.js is ever hosted separately from the API (e.g., Vercel + Fly.io), cookies become cross-site and require `SameSite=None`, explicit CORS, and adjusted CSRF handling. That is not the reference topology.

---

## 4. Backend architecture

### 4.1 Layers

```
cmd/{api,worker,admin,seed}
  -> internal/handlers       HTTP: decode, validate shape, call service, encode response
  -> internal/middleware     request ID, logging, recovery, auth, role, CSRF, rate limits, CORS
  -> internal/services       business rules, authorization decisions, transactions
  -> internal/repositories   SQL via sqlc/pgx, row <-> domain mapping
  -> internal/db             connection pool, generated sqlc code, transaction helper
```

Dependency rule: outer layers depend on inner layers, never the reverse.

- **Handlers** know HTTP only. They do not contain streak math, import rules, or SQL.
- **Services** are the only place business invariants live. A service receives a `context.Context`, a transaction-capable repository set, a clock, and typed inputs. It returns domain values or typed `AppError`s.
- **Repositories** own SQL and map database rows to domain models. Queries use `sqlc`-generated code; transactions are opened through a small `WithTx` helper that swaps the `Queries` instance on the repository set.
- **Models** are plain Go structs and enums. They do not carry `json` or database tags where avoidable; handler DTOs and repository conversions live at the edges.
- **Clock and external services are injected** (`Clock` interface, `EmailSender` interface) so streak boundaries, date windows, and reminder sends can be tested deterministically.

### 4.2 Domain services

| Service | Responsibilities |
|---|---|
| `AuthService` | Register, login, logout, session lookup, password change, admin bootstrap validation. |
| `CurriculumService` | Read subjects/topics/subtopics, schedule day lookup, day summaries, resource attachment, seed invariants. |
| `ProgressService` | Completion mutations, streak recomputation, progress aggregates, activity calendar, effective current streak. |
| `ResourceService` | Admin resource CRUD, approval, deletion/restore, topic association, student-visible resource queries. |
| `ImportService` | Excel staging, mapping, preview evaluation, conflict detection, transactional commit, cancellation. |
| `WhiteboardService` | CRUD with ownership checks, scene validation, optimistic concurrency. |
| `ReminderService` | Preferences, eligible-user selection, claim/send/retry/log state machine (worker), template rendering. |
| `QuoteService` | Deterministic daily quote lookup by IST day of year. |

### 4.3 Transaction boundaries

- **Completion mutation:** lock/upsert `daily_completions`, recompute `streaks` from completed dates, return fresh aggregates — one transaction.
- **Import commit:** lock the import row, re-check matched resource versions, apply all selected creates/updates/restores and link changes, mark rows and import status — one transaction. Any unexpected error rolls back everything; row-level validation errors were already excluded during preview.
- **Reminder claim:** atomic `INSERT ... ON CONFLICT DO NOTHING` plus `UPDATE ... WHERE status IN (...) RETURNING` so only one worker sends a given user/date.
- **Password change:** verify, update hash, revoke other sessions — one transaction.

### 4.4 Error handling and logging

- A single `AppError` type carries a stable machine code, HTTP status, safe user message, optional field details, and an internal cause.
- Every error response uses one envelope, including `request_id`:

```json
{
  "error": {
    "code": "COMPLETION_WINDOW_CLOSED",
    "message": "Only today's tasks can be changed.",
    "details": { "today_ist": "2027-03-14" },
    "request_id": "01J..."
  }
}
```

- Internal causes (SQL errors, provider errors) are logged with `request_id` and never returned to the client.
- Structured JSON logs use `log/slog`: method, path, status, duration, request ID, authenticated user ID when present, and error code on failure. Bodies, cookies, passwords, session tokens, CSRF tokens, and API keys are never logged.
- Panic recovery returns a generic 500 envelope and logs the stack.
- Request IDs are accepted from a trusted proxy only when configured, otherwise generated.

---

## 5. Authentication and authorization

### 5.1 Accounts and passwords

- Registration accepts display name, email, and password. Email is trimmed and lowercased before storage and lookup; the database enforces lowercase and uniqueness.
- Registration always creates a `USER`. There is no public path to `ADMIN`.
- Password policy: 12–128 characters; no forced composition rules; reject leading/trailing-only whitespace passwords; hash with Argon2id.
- Login returns the same generic error for unknown email and wrong password. For unknown emails, a dummy Argon2id verification runs to reduce timing differences.
- The first admin is created with a one-off CLI command (`cmd/admin create-admin`) that prompts for a password or reads it from an interactive secret input. No default admin credentials exist.
- Email verification and password reset by email are **not** in v1 scope. Password change requires the current password while signed in. This limitation should be revisited before opening registration to the public.

### 5.2 Sessions

- Login generates 32 random bytes, base64url-encodes them as the cookie value, and stores only `SHA-256(token)` in `sessions.token_hash`.
- Cookie: `csg_session=<token>; Path=/; HttpOnly; SameSite=Lax; Max-Age=<ttl>` and `Secure` when `COOKIE_SECURE=true` (always in production).
- Session lifetime: 30 days from login. `last_seen_at` is updated at most once every 5 minutes to avoid write amplification.
- Logout revokes the current session and clears both auth cookies. It does not touch completions, streaks, or progress.
- Password change revokes every other session for that user; the current session remains valid.
- Deactivated users (`users.is_active = false`) are rejected even if a session row exists.

### 5.3 CSRF

- Because the API uses cookie authentication, every unsafe method (`POST`, `PUT`, `PATCH`, `DELETE`) requires:
  1. A valid `Origin` header matching an allowed origin (or same-origin), and
  2. A double-submit token: a random `csg_csrf` cookie (readable by JS) must equal the `X-CSRF-Token` request header, compared in constant time.
- Login and registration are exempt from the token check but still enforce allowed origins. Logout requires the token.
- `GET`/`HEAD`/`OPTIONS` never mutate state.

### 5.4 Authorization matrix

| Capability | Visitor | USER | ADMIN |
|---|---|---|---|
| Landing content, daily quote | Yes | Yes | Yes |
| Register / login | Yes | No (already signed in) | No |
| Own dashboard, schedule, curriculum, progress | No | Yes | Yes |
| Mark/unmark own tasks for today | No | Yes | Yes |
| Own whiteboards | No | Yes | Yes |
| Own reminder preferences | No | Yes | Yes |
| View/manage all resources, categories, imports | No | No | Yes |
| Access another user's completions, progress, or whiteboards | No | No | No |
| Change roles | No | No | CLI/DB only |

Authorization is enforced in services/repositories, not just by hiding UI. Every user-owned query includes `user_id = authenticated_user_id`.

### 5.5 Rate limits (per API instance)

| Endpoint group | Limit |
|---|---|
| Login | 10 attempts / 15 min per IP+email key; 30 / 15 min per IP |
| Register | 5 / hour per IP |
| Password change | 5 / 15 min per user |
| Completion mutations | 60 / min per user |
| Admin import upload | 10 / hour per admin |
| URL availability checks | 30 / hour per admin |
| All API requests | 300 / min per IP or user |

Implemented with `golang.org/x/time/rate` and an expiring key map. The reference deployment runs one API replica. If horizontally scaled, this limiter must move to a shared store; that is documented as a known limitation rather than silently pretending it is distributed.

---

## 6. Daily grind, streaks, and progress

### 6.1 Schedule lookups

- `daily_schedules` has two rows per day: one `DSA`, one `CORE_CS`. Given an IST date, the day number is computed, then the schedule is loaded with subject, topic, subtopic, effective difficulty, learning objectives, and student-visible resources.
- Resource matching for a day: approved, non-deleted resources linked to the day's topic with `subtopic_id IS NULL` (topic-wide) or linked to the exact subtopic. Results are deduplicated by resource ID.
- Before 2027-01-01 and after 2027-12-31, the same Day 1 / Day 365 payload can be shown in preview or review mode with completion disabled.
- **Deferred-curriculum behaviour:** if no `daily_schedules` rows exist for a day (the current state while Phase 5 is deferred), the dashboard still shows the two tracks as generic "Today's DSA grind" / "Today's Core CS grind" cards and completion remains available on the active IST day. No topics are invented; the cards simply carry no topic, objectives, or resources until curriculum data exists. The same fallback is used by reminder emails.

### 6.2 Completion mutation

Endpoint: `PUT /api/v1/completions/{dayNumber}` with a body containing optional `dsa_completed` and/or `core_completed` booleans.

1. Authenticate. Resolve IST today and today's day number. If `dayNumber != today's day number` or phase is not `ACTIVE`, return `409 COMPLETION_WINDOW_CLOSED`.
2. In one transaction, upsert the `(user_id, schedule_date)` row:
   - Setting a task to `true` sets its completion timestamp to `now()` only if it was null (re-sending `true` is a no-op and does not move the timestamp).
   - Setting it to `false` nulls its timestamp.
   - `completed_at` is set to the moment both tasks are complete, and nulled if either is removed.
3. Recompute the user's streak row from all completed dates for that user (at most 365 rows) and upsert `streaks`.
4. Return the completion state, day-completed flag, projected streak, and progress summary.

The unique constraint `(user_id, schedule_date)` plus the upsert makes double clicks, retries, and parallel requests safe. There is no separate "complete day" action: the day completes automatically when the second task is marked.

### 6.3 Streak algorithm

Source of truth: `daily_completions` rows with `completed_at IS NOT NULL`, restricted to 2027 dates.

For a user:

```
dates = sorted distinct schedule_date where completed_at is not null
total_completed_days = len(dates)
longest_streak = longest run of consecutive dates
current_chain = run ending at dates[-1]
last_completed_date = dates[-1] or null
```

`streaks` caches `current_streak = len(current_chain)`, `longest_streak`, `total_completed_days`, and `last_completed_date`. It is recomputed from scratch on every completion mutation, so it cannot drift after unmarking.

`current_streak` in the table means "the chain ending on `last_completed_date`". The API projects the **effective current streak** for the current IST day `T`:

| Situation | Effective current streak |
|---|---|
| Before 2027-01-01 | `0` |
| 2027-01-01 <= T <= 2027-12-31, last completion is today | stored `current_streak` |
| Same, last completion is yesterday (today still in progress) | stored `current_streak` |
| Same, last completion is older than yesterday | `0` |
| After 2027-12-31, last completion is 2027-12-31 | stored `current_streak` |
| After 2027-12-31, otherwise | `0` |

No cron job resets streaks. A missed day reduces the effective streak on the next read, and the stored chain remains available for audit until the next completion recomputes it.

### 6.4 Activity calendar and progress endpoint

`GET /api/v1/progress` returns the summary metrics plus a 365-entry calendar generated from `generate_series('2027-01-01', '2027-12-31', interval '1 day')` left-joined to the user's completions. Each entry carries `date`, `day_number`, `dsa_completed`, `core_completed`, `day_completed`, `is_today`, and `is_future`. The calendar is small enough to return in one response.

---

## 7. Curriculum architecture

### 7.1 Hierarchy

```
subjects (DSA, OS, DBMS, CN, OOP)
  -> topics
       -> subtopics (the daily unit)
daily_schedules (track, day_number, date, topic_id, subtopic_id)
```

- `subjects.track` is `DSA` for the single Data Structures & Algorithms subject and `CORE_CS` for the Core track. Following the roadmap workbook and the Agentic AI extension, the Core track is split into 14 domain subjects (Programming Foundations & Tooling, Data & Networks, Backend Engineering, Frontend Engineering, DevOps & Cloud, Architecture & Design, Advanced Backend & Reliability, AI Foundations, Agentic AI, Production AI & Safety, Applied Agentic AI Projects, Cloud & Platform Engineering, Interview & Career, Capstone & Revision).
- A `topic` is a grouping unit (e.g., "Arrays", "Process Management"). A `subtopic` is the specific daily unit (e.g., "Sliding Window", "CPU Scheduling").
- Difficulty and estimated minutes live on the topic and may be overridden per subtopic. Learning objectives exist at both levels; the daily payload returns both.
- Every scheduled day references exactly one topic and one subtopic, and the database enforces that the subtopic belongs to that topic via a composite foreign key.

### 7.2 Predefined 365-day schedules

- Two seed datasets: 365 DSA schedule days and 365 Core CS schedule days. They are authored content, not generated at runtime.
- Source: weeks 1–26 (days 1–182) adapt the user's `Software_Engineering_Beginner_Roadmap.xlsx` workbook (the workbook's 182-day sequence is mapped to start on 2027-01-01, preserving every week); weeks 27–52 and day 365 are authored in `scripts/build_curriculum.py`, adding advanced engineering, distributed systems, three AI projects, and the Agentic AI track. The generator writes `backend/seeds/curriculum/{dsa,core_cs}.yaml`; the in-app `/roadmap` page exposes all 365 days.
- Seed format: versioned YAML files under `backend/seeds/curriculum/`, loaded by `cmd/seed` and validated before insertion. The content is original and deterministic.
- Seed validation (also run as a test) enforces:
  - Exactly 365 rows for each track, with day numbers 1..365 and no gaps or duplicates.
  - `scheduled_date = 2027-01-01 + (day_number - 1)`.
  - Every schedule row references a topic whose subject track matches the schedule track.
  - Every day has a subtopic belonging to its topic.
  - No empty titles, learning objectives, or topics without subtopics.
  - No resource names or URLs appear in curriculum seeds.
- Seed loading is idempotent: natural keys (`subjects.code`, `topics.(subject, slug)`, `subtopics.(topic, slug)`, `(track, day_number)`) drive upserts. A content digest is stored in `schema_metadata` (a small key/value table) so accidental edits are visible.
- Phase 5 is content-heavy: 730 authored daily entries plus the topic/subtopic graph. It will be developed and reviewed as its own phase, not rushed into scaffolding.

### 7.3 Daily quote selection

- `motivational_quotes` has 366 slots keyed by day of year (`1..366`), so each calendar day maps to one consistent quote, including 29 February.
- Selection uses the IST date's day-of-year. The quote therefore changes at IST midnight and does not depend on the year, user, or request time.
- Seed content is original motivational text (with optional attribution only where accurate), not copied passages.

---

## 8. Resource management and Excel import

Full design: [`resource-import.md`](./resource-import.md).

Key points:

- **Reviewed resources only.** The authorized curated catalogue is embedded separately with live check evidence. The generic workbook importer described in this section remains unimplemented. Tests do not fetch external resources.
- **Upload -> inspect -> map -> preview -> commit** is a staged workflow. Nothing is written to `resources` until an explicit commit.
- **Column mapping is metadata-driven.** The workbook is parsed after the admin chooses the sheet and header row; columns are detected from the file, not assumed. Title and URL must be mapped; every other field can be mapped, ignored, or routed into `metadata`.
- **Topic and category values** found in the sheet are mapped by an admin to canonical topics/subtopics and resource categories. No fuzzy auto-association is trusted without confirmation.
- **Duplicate detection** is based on a canonical URL fingerprint (SHA-256 of the normalized URL) and enforced by a unique index. In-file duplicates are grouped; database matches become explicit update/restore candidates.
- **Existing resources are never silently overwritten.** A subsequent import shows a diff and defaults to skipping existing URLs. Update/restore require explicit selection in preview, and commit aborts if a matched resource changed after preview (`row_version` check).
- **Original row data is preserved** in `resource_import_rows.raw_data` (and in `resources.metadata` for extra columns). Admin edits affect the canonical resource, not the import audit trail.
- **Student-visible resources** are only `approval_status = 'APPROVED'` and `deleted_at IS NULL`. Imports may mark new resources approved at commit time (the committing admin is the approver); discovered resources always start `PENDING`.
- **Resource discovery** is optional and not part of the committed phases. If requested later, it will be a separate Go CLI/service that respects robots.txt, terms, rate limits, and copyright; stores candidates as `PENDING` resources with `source = 'DISCOVERY'`; and never bypasses access controls.

---

## 9. Whiteboard architecture (Excalidraw)

### 9.1 Licensing

- Checked 2026-12-29: the `@excalidraw/excalidraw` npm package (0.18.1 at the time of writing) declares **MIT**, and the repository root `LICENSE` is the MIT License. This replaces the originally specified tldraw SDK, which requires a separate production license or trial.
- Excalidraw+ (the hosted product) is a separate commercial service and is **not** used. We embed only the open-source React component. The MIT notice is retained in the repository and About/licenses screen.
- Before shipping, re-check the package `LICENSE` and version in the lockfile; pin the version.

### 9.2 Integration

- `@excalidraw/excalidraw` is rendered only on the client: a `"use client"` wrapper loaded with `next/dynamic(..., { ssr: false })`, with its CSS imported (`@excalidraw/excalidraw/index.css`) and a parent container with explicit height.
- Excalidraw downloads fonts from a CDN by default. We will self-host the package's `dist/prod/fonts` files under `frontend/public/excalidraw-assets/` and set `window.EXCALIDRAW_ASSET_PATH` so the app has no third-party runtime dependency for drawing.
- No Excalidraw+ features, cloud sync, or real-time collaboration. Single-user editing only, matching the product.
- Bundle size is significant; the editor is loaded only on whiteboard routes.

### 9.3 Data model and saving

- Each whiteboard belongs to one user and optionally to a subject, topic, and subtopic. Subject can be derived when a topic is chosen; the API keeps the three consistent.
- The persisted scene is JSONB with `type`, `version`, `elements`, `files`, and a small allow-list of `appState` keys (e.g., background colour, grid). Ephemeral UI state (collaborators, open dialogs, cursors) is stripped before saving.
- Autosave is debounced in the client and also offered as an explicit Save. Each save sends `expected_version`; the server increments `scene_version` with a conditional update and returns `409 WHITEBOARD_VERSION_CONFLICT` if another tab saved first. The UI offers reload/overwrite.
- Scene limits: JSON request body and scene each capped (initial target 5 MB), with element count and string-length validation server-side. Large embedded images are rejected with a clear message; object storage can be added later if needed. This is intentional to avoid unbounded JSONB rows.
- Link elements: any `link` field on elements is validated server-side to allow only `http`, `https`, or `mailto` URLs before persisting. Scenes are never rendered as HTML; only Excalidraw parses them.

### 9.4 API

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/v1/whiteboards?subject_id=&topic_id=&q=` | List the user's whiteboards (metadata only, no scene). |
| `POST` | `/api/v1/whiteboards` | Create with title and optional associations. |
| `GET` | `/api/v1/whiteboards/{id}` | Load scene and metadata (owner only). |
| `PUT` | `/api/v1/whiteboards/{id}` | Save scene and/or metadata with `expected_version`. |
| `DELETE` | `/api/v1/whiteboards/{id}` | Delete own whiteboard. |

Opening a whiteboard from a topic/day pre-fills the association; users can also create free-form whiteboards.

---

## 10. Daily email reminders

### 10.1 Schedule and eligibility

- Cron fires every day at **20:30 `Asia/Kolkata`**, using the embedded Go timezone database (`time/tzdata`) so containers do not depend on OS tzdata.
- Only dates within 2027 produce reminders. The worker computes the IST date and day number, then loads both schedule items for that day. If curriculum rows are absent (the current deferred-Phase-5 state), the email falls back to generic DSA and Core CS task lines rather than failing the batch; topics appear automatically once curriculum data exists. The day's quote is included when present and omitted otherwise.
- Eligible users: active accounts with `reminder_preferences.enabled = true`.
- Skip users who have already completed both tasks by send time, logging `SKIPPED` with reason `ALREADY_COMPLETED`. Users with at least one task outstanding receive the reminder.
- Catch-up: if the worker starts inside the window from 20:30 IST to the configured `REMINDER_CATCHUP_UNTIL` (default 22:00 IST), it finishes the day's batch before waiting for the next cron tick. After that cutoff it does not send late reminders.

### 10.2 Email content

- Subject: e.g., `Day 73 of 365 — keep your streak alive`.
- Daily motivational message: the day's quote from `motivational_quotes`.
- Today's DSA topic: subject, topic, subtopic (escaped).
- Today's Core CS topic: subject, topic, subtopic.
- A prominent link to `APP_BASE_URL/dashboard`.
- A footer explaining why the email was received and linking to reminder settings.
- Rendered as HTML + plain text from Go `html/template` and `text/template`; all dynamic values are escaped. No user-supplied HTML is interpolated.

### 10.3 Duplicate prevention and delivery

- `reminder_logs` has one row per `(user_id, reminder_date, reminder_type)` with a unique constraint. Each row stores an `idempotency_key` such as `csgrind-daily-2027-03-14-<user-uuid>`.
- Worker claims a row atomically (`PENDING`/retryable `FAILED` -> `SENDING` with `attempt_count` increment and lease timestamp) before calling Resend. Multiple workers therefore cannot both claim the same row.
- Resend is called via `POST https://api.resend.com/emails` with `Authorization: Bearer $RESEND_API_KEY` and the `Idempotency-Key` header (Resend supports idempotency keys, valid for 24 hours). This protects against a crash between provider acceptance and database update.
- Retry policy: network errors, `429`, and `5xx` are retried up to 3 attempts with backoff, respecting `Retry-After`; other `4xx` responses are permanent failures. Stale `SENDING` rows are recovered after a lease timeout.
- On success, store Resend's message ID, `sent_at`, and status `SENT`. On failure, store a sanitized error code/message and `FAILED`; never log the API key or full email body.
- `RESEND_API_KEY` exists only in the worker's environment/secret store. It is never prefixed with `NEXT_PUBLIC_` and never present in frontend code.

### 10.4 API

- `GET /api/v1/reminders/preferences` -> `{ enabled, updated_at }`.
- `PUT /api/v1/reminders/preferences` with `{ enabled: boolean }`.
- Registration UI includes an explicit checkbox (default checked) that creates the preference with the user's consent. At the API/database level the safe default is `enabled = false` when no preference exists: silence means no email, and only an explicit opt-in enables sending.

---

## 11. API conventions

- Base path: `/api/v1`. Health endpoints: `/healthz` (process up), `/readyz` (database ping).
- JSON only, UTF-8, `Content-Type: application/json`, except multipart uploads for imports and `204` responses.
- Unknown JSON fields are rejected (`DisallowUnknownFields`); bodies are size-limited; all inputs validated server-side.
- Pagination for lists: `page` (1-based) and `page_size` (default 20, max 100); responses include `items`, `page`, `page_size`, `total`.
- Dates in API payloads use ISO `YYYY-MM-DD`; timestamps use RFC 3339 with offset (stored as `timestamptz`). "Today" responses include `today_ist`.
- Status codes: `200`, `201`, `204`; `400` malformed request; `401` unauthenticated; `403` forbidden; `404` not found (also used to avoid leaking existence of others' private resources); `409` state conflict; `422` field/semantic validation; `429` rate limited; `500` unexpected.
- `GET` responses are cache-safe and side-effect free. Unsafe methods require CSRF as described.

### 11.1 Endpoint catalogue

| Area | Endpoints |
|---|---|
| Public | `GET /public/landing` |
| Auth | `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`, `GET /auth/me` |
| Profile | `PATCH /users/me`, `PUT /users/me/password` |
| Dashboard | `GET /dashboard/today` |
| Schedule | `GET /schedule?track=&from_day=&to_day=`, `GET /schedule/day/{dayNumber}` |
| Curriculum | `GET /curriculum/subjects`, `GET /curriculum/topics/{topicId}` |
| Completions | `PUT /completions/{dayNumber}` |
| Progress | `GET /progress` |
| Reminders | `GET /reminders/preferences`, `PUT /reminders/preferences` |
| Whiteboards | `GET/POST /whiteboards`, `GET/PUT/DELETE /whiteboards/{id}` |
| Admin resources | `GET/POST /admin/resources`, `GET/PATCH/DELETE /admin/resources/{id}`, `POST /admin/resources/{id}/approve`, `POST /admin/resources/{id}/reject`, `PUT /admin/resources/{id}/topics` |
| Admin categories | `GET/POST /admin/resource-categories`, `PATCH/DELETE /admin/resource-categories/{id}` |
| Admin imports | `POST /admin/resource-imports`, `GET /admin/resource-imports`, `GET /admin/resource-imports/{id}`, `POST /admin/resource-imports/{id}/inspect`, `PUT /admin/resource-imports/{id}/mapping`, `GET /admin/resource-imports/{id}/preview`, `PATCH /admin/resource-imports/{id}/rows/{rowNumber}`, `POST /admin/resource-imports/{id}/commit`, `POST /admin/resource-imports/{id}/cancel` |

`GET /schedule/day/{dayNumber}` returns both tracks for the day, their resources, and the user's completion state; it is the deep-link target for previous/upcoming day views. `PUT /completions/{dayNumber}` is idempotent; `GET /public/landing` returns today's IST date, program phase, calendar progress, and the daily quote.

---

## 12. Frontend architecture

### 12.1 Routes

| Route | Access | Purpose |
|---|---|---|
| `/` | Public | Landing: branding, daily quote, IST date, 2027 calendar progress, Start Grinding, login/register. |
| `/login`, `/register` | Public | Auth forms. |
| `/dashboard` | USER | Today's Grind: date, day N/365, DSA and Core CS cards, resources, completion toggles, streak, overall progress. |
| `/schedule` | USER | 365-day timeline with filters and past/today/upcoming states. |
| `/days/[dayNumber]` | USER | Day detail with both tracks, resources, completion status; read-only unless today. |
| `/curriculum`, `/curriculum/[subject]`, `/topics/[topicId]` | USER | Browse topics/subtopics and their scheduled days and resources. |
| `/whiteboards`, `/whiteboards/[id]` | USER | Excalidraw workspace list and editor. |
| `/progress` | USER | Full metrics, streaks, and 365-day activity calendar. |
| `/settings` | USER | Profile, password, reminder toggle. |
| `/admin/resources` | ADMIN | Resource table, filters, edit/approve/delete, topic association. |
| `/admin/imports`, `/admin/imports/[id]` | ADMIN | Upload, header selection, column/value mapping, preview, commit, error report. |

### 12.2 Data access and route protection

- All browser calls use relative `/api/v1/...` URLs with `credentials: "same-origin"`. A small typed `apiFetch` wrapper adds `X-CSRF-Token` for unsafe methods, normalizes error envelopes, and handles `401` by redirecting to `/login`.
- Next.js layouts perform server-side auth checks for UX (calling the internal API with forwarded cookies) and redirect unauthenticated users. **The Go API remains the authority**; hiding a route never substitutes for authorization.
- The admin layout additionally requires `role === "ADMIN"` from `/auth/me`.
- Landing data is fetched without authentication. If the visitor is signed in, the page additionally requests `/progress` to show personal preparation progress. **Start Grinding** goes to `/dashboard` when signed in and to `/login?next=/dashboard` otherwise, with a register link alongside.
- Client components handle interactive pieces (completion toggles, whiteboard editor, import mapping/preview); server components render read-heavy pages where convenient. No global client state library is required initially.

### 12.3 UX direction

- The dashboard is the post-login home and follows the product philosophy: no "what should I study?" decisions. The top of the page answers date, day, streak, and two clear tasks.
- Daily flow: open dashboard -> open DSA resource -> mark DSA -> open Core CS resource -> mark Core CS -> day complete and streak updates.
- Visual language: focused study cockpit rather than a gamified arcade. Clear typographic hierarchy, calm neutral surfaces, one accent colour for progress/streak, strong empty/error/loading states, reduced-motion support, WCAG AA contrast, keyboard-operable controls, and mobile-first layout. Excalidraw is desktop-first but reachable on mobile.
- External resource links open in a new tab with `rel="noopener noreferrer"`; URLs come from imported data and are never rendered as HTML.

---

## 13. Security summary

| Threat | Control |
|---|---|
| Password theft | Argon2id hashing; never log or return hashes; password change requires current password. |
| Session theft / XSS | Opaque tokens hashed at rest; `HttpOnly`, `Secure`, `SameSite=Lax` cookie; no tokens in localStorage; React escaping; CSP at the proxy. |
| CSRF | Origin check + double-submit token on unsafe methods; `SameSite=Lax`. |
| SQL injection | sqlc-generated parameterized queries only; no user input concatenated into SQL; sort/filter fields allow-listed. |
| Broken access control | Role middleware plus ownership predicates in every user-scoped query; admins do not gain access to other users' private data. |
| Brute force | Rate limits, generic login errors, constant-time password verification. |
| Malicious uploads | `.xlsx` only, size cap, zip/decompression limits via excelize, parsed as data only, stored outside web root under random keys, deleted after commit/cancel/TTL; never executed or served raw. |
| SSRF via URL checks | Only `http`/`https`; reject credentials, localhost, private/link-local/loopback IPs and non-public DNS results; re-check every redirect; timeout and response-size cap; no fetching during plain Excel preview unless the admin explicitly runs availability checks. |
| XSS via resources/whiteboards | Resource URLs validated as `http`/`https`; all text rendered through React; Excalidraw scenes parsed by the library, element links allow-listed, no HTML rendering. |
| Secret leakage | Secrets only in backend/worker env; `.env` ignored; `.env.example` placeholders; no `NEXT_PUBLIC_` secrets; logs redact tokens and authorization headers. |
| Abuse of reminders | Per-user/date unique log, atomic claim, Resend idempotency key, explicit opt-in, only authenticated transactional content. |
| Error leakage | Centralized error envelope; internal error details only in logs. |

Deployment hardening: HTTPS only, HSTS, secure headers (`Content-Security-Policy`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`), database not exposed publicly, least-privilege DB role for API/worker, separate migration role if managed Postgres allows it.

---

## 14. Testing strategy

### 14.1 Unit tests (no database)

- IST day math and program phases: UTC instants around IST midnight, pre-start, active, post-end, leap-day quote selection.
- Streak and progress calculations: no completions, single task only, both tasks, gaps, unmarking, duplicate toggles, streak expiry, final-day behaviour.
- URL normalization/validation and import normalization/duplicate grouping/diff planning.
- Excel header disambiguation and mapping validation using in-memory fixtures.
- Reminder eligibility, template escaping, retry classification.
- Argon2id round trip and wrong-password rejection.
- Whiteboard scene validation (size, keys, link schemes, version conflict).

### 14.2 Integration tests (real PostgreSQL)

- Migrations apply cleanly on an empty database and all constraints behave as designed (unique completion, unique URL hash, `NULLS NOT DISTINCT` link uniqueness, composite subtopic/topic FKs, check constraints).
- Seed validation: exactly 365 DSA and 365 Core CS days, no gaps, track/topic consistency.
- Auth flow through `httptest`: register, cookie flags, CSRF rejection, login, logout, revocation, role checks.
- Ownership tests: user A cannot read/update user B's completions, progress, or whiteboards; non-admin gets 403/404 on admin routes.
- Completion mutation: idempotency, today-only window, streak/progress accuracy after toggles.
- Import pipeline: upload synthetic workbook, inspect, map, preview, commit, subsequent update preview, version-conflict abort, rollback on forced failure, duplicate grouping and topic union.
- Reminder worker with a fake email sender: claims, duplicate suppression, completed-day skip, retry, stale-lease recovery, window cutoff.

Integration tests use testcontainers-go where Docker is available; CI can instead point at a disposable `TEST_DATABASE_URL`. Tests never share the development database.

### 14.3 Frontend and E2E

- Vitest + React Testing Library for dashboard completion cards, schedule filters, import preview selection, and whiteboard save conflict handling.
- Playwright smoke (Phase 10): landing -> register -> dashboard -> mark both tasks -> streak updates -> whiteboard save/reload -> admin imports a fixture.
- `go vet`, `staticcheck` (or golangci-lint), `sqlc generate` diff check, TypeScript typecheck, lint, and production builds in CI.

---

## 15. Planned repository layout

```text
cs-grind-2027/
├── frontend/
│   ├── src/
│   │   ├── app/                 # App Router routes and layouts
│   │   ├── components/          # UI + feature components (shadcn/ui under components/ui)
│   │   ├── lib/                 # apiFetch, formatting, auth helpers
│   │   ├── hooks/
│   │   └── types/
│   ├── public/                  # static assets, self-hosted Excalidraw fonts
│   ├── package.json
│   └── ...
├── backend/
│   ├── cmd/
│   │   ├── api/                 # HTTP server
│   │   ├── worker/              # reminder scheduler and sender
│   │   ├── admin/               # create-admin CLI
│   │   └── seed/                # curriculum + quotes seed loader/validator
│   ├── internal/
│   │   ├── config/              # env loading + validation
│   │   ├── handlers/            # HTTP handlers and DTOs
│   │   ├── middleware/          # auth, CSRF, roles, rate limit, logging, CORS
│   │   ├── services/            # business logic
│   │   ├── repositories/        # sqlc/pgx data access
│   │   ├── models/              # domain types
│   │   ├── scheduler/           # cron + reminder worker logic
│   │   ├── auth/                # Argon2id, session tokens, CSRF helpers
│   │   ├── importer/            # Excel parsing, normalization, diffing
│   │   ├── calendar/            # IST clock, program day math
│   │   ├── email/               # Resend client + templates
│   │   ├── db/                  # pgxpool, tx helper, generated sqlc code
│   │   └── httpx/               # JSON helpers, AppError, response envelope
│   ├── migrations/              # golang-migrate SQL files (single migration source)
│   ├── queries/                 # sqlc query files
│   ├── seeds/                   # curriculum YAML + motivational quotes (no resources)
│   ├── sqlc.yaml
│   └── go.mod
├── resource-collector/          # editorial catalogue, link verification, and coverage reports
├── database/
│   └── erd/                     # exported ERD + schema notes; no duplicate migrations
├── docs/
│   ├── architecture.md
│   ├── database-design.md
│   └── resource-import.md
├── private/                     # gitignored drop folder for the user's Excel workbook
├── docker-compose.yml
└── README.md
```

Migrations live only in `backend/migrations/`. `database/` holds diagram artifacts rather than a second copy of SQL.

---

## 16. Planned local development and environment

### 16.1 Prerequisites (for Phase 2 onward)

- Go (current stable at scaffold time; pinned in `go.mod`)
- Node.js LTS + pnpm
- Docker + Docker Compose
- Optional: `sqlc`, `golang-migrate` CLIs (Compose/`go run` wrappers will also be provided)
- Resend account with a verified sending domain (needed only from Phase 9)

### 16.2 Environment configuration

Backend variables (all validated at startup; missing required secrets fail fast):

| Variable | Notes |
|---|---|
| `APP_ENV` | `development`, `test`, or `production`. |
| `HTTP_ADDR` | API listen address, default `:8080`. |
| `DATABASE_URL` | PostgreSQL DSN. |
| `APP_BASE_URL` | Public origin, e.g. `https://app.example.com`; used in emails and absolute links. |
| `ALLOWED_ORIGINS` | Comma-separated exact origins for CORS/Origin checks. |
| `COOKIE_SECURE` | `true` in production. |
| `SESSION_TTL_HOURS` | Default 720 (30 days). |
| `TRUSTED_PROXY_CIDRS` | Only these proxies may set forwarded client IP / request ID. |
| `LOG_LEVEL` | `debug`/`info`/`warn`/`error`. |
| `RESEND_API_KEY` | Worker only; never exposed to API or frontend. |
| `RESEND_FROM_EMAIL` | Verified sender, e.g. `CS Grind 2027 <reminders@example.com>`. |
| `REMINDER_CATCHUP_UNTIL` | Default `22:00` IST; must be at or after 20:30. The 20:30 IST cron itself is fixed to the product requirement. |
| `APP_DOMAIN` | Compose/Caddy profile only: public hostname for automatic TLS. |

Import staging variables (`IMPORT_STORAGE_DIR`, `IMPORT_MAX_BYTES`, `IMPORT_TTL_HOURS`) are deferred with Phase 6.

Frontend variable: `API_INTERNAL_URL` (server-side only, used by Next.js rewrites/server calls). No secret is ever placed in `NEXT_PUBLIC_*`.

### 16.3 Local topology (planned)

1. `docker compose up -d db` starts PostgreSQL.
2. Backend migration command applies `backend/migrations/`.
3. Seed command loads curriculum and quotes after validation.
4. Go API on `:8080`, Next.js on `:3000` with `/api` rewrite.
5. Worker runs only when testing reminders; uses a Resend test key or a fake sender in development.

No commands are runnable yet because scaffolding is Phase 2.

---

## 17. Delivery phases and approval gates

| Phase | Deliverable | Status |
|---|---|---|
| 1 | Architecture, database design, Excel import design, project setup plan | Complete |
| 2 | Repo scaffold, Compose stack, migrations, sqlc, seed command, health endpoints, base tests | Complete |
| 3 | Auth, sessions, CSRF, profile, admin bootstrap, route/role enforcement | Complete |
| 4 | Landing page, app shell, dashboard UI wired to API | Complete |
| 5 | DSA + Core CS 365-day curricula, seeded and validated; roadmap page | Complete |
| 6 | Excel resource import + admin resource management | **Deferred** (supplied workbook was a curriculum roadmap, not a resource URL sheet) |
| 7 | Completion toggles, streaks, progress, activity calendar | Complete |
| 8 | Excalidraw whiteboards with save/load, associations, versioning | Complete |
| 9 | Reminder scheduler, Resend, preferences, logs, retries | Complete (worker tested with a fake sender; live send needs a Resend key) |
| 10 | Hardening, tests, accessibility, deployment docs, CI | Complete |

Phase 6 remains deferred. The curriculum was initially skipped on 2026-12-29, then implemented after the user supplied the roadmap workbook and asked for the missing months plus Agentic AI to be added. The dashboard, reminders, and the new `/roadmap` page now use real topic content from the seed. The user subsequently authorized public resource collection. The curated catalogue, roadmap/dashboard resource controls, and repeatable loader are now implemented; generic Excel upload/admin screens remain deferred.

---

## 18. Decisions to confirm before scaffolding

1. **Backend stack:** Chi + sqlc + pgx + golang-migrate (recommended) instead of Gin + GORM.
2. **Auth:** database-backed sessions in `HttpOnly` cookies (recommended) instead of JWT.
3. **Completion window:** only today's IST day is editable; past and future days are read-only.
4. **Reminder policy:** skip the 8:30 PM email if both tasks are already complete; registration checkbox defaults to enabled and stores explicit consent.
5. **Overall progress:** `(DSA completed + Core CS completed) / 730`.
6. **Excel workbook:** required before final import mapping in Phase 6. Place it in `cs-grind-2027/private/` (gitignored) or share its column headers and a few anonymized rows if the full file cannot be shared.
7. **Deployment target:** Docker Compose + Caddy on a VPS is the reference; managed PostgreSQL and other hosts are supported. Not blocking for Phase 2.

---

## 19. External references checked (2026-12-29)

- Excalidraw license (MIT): <https://github.com/excalidraw/excalidraw/blob/master/LICENSE>
- `@excalidraw/excalidraw` package metadata (0.18.1, MIT, React 17–19 peers): <https://www.npmjs.com/package/@excalidraw/excalidraw>
- Excalidraw Next.js/SSR and self-hosted font notes: <https://github.com/excalidraw/excalidraw/tree/master/packages/excalidraw#nextjs--ssr-frameworks>
- Resend send-email API and idempotency key behavior (24-hour expiry): <https://resend.com/docs/api-reference/emails/send-email> and <https://resend.com/docs/dashboard/emails/idempotency-keys>
