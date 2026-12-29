# CS Grind Year

> **Every Day. One Goal. Keep Grinding.**

A personal preparation platform for **every calendar year**: daily DSA, a software-engineering Core track from Java to system design, a complete **Agentic AI** track, streaks, an annual activity calendar (365 or 366 days), an open-source Excalidraw whiteboard, and 8:30 PM IST email reminders.

**Never waste time deciding what to study. Open CS Grind and start grinding.**

---

## Current status

**Phases 1–5 and 7–10 are implemented. Phase 6 (Excel resource import, admin resource management, resource discovery) remains deferred.**

| Phase | Outcome | Status |
|---|---|---|
| 1 | Architecture, database design, import design, setup plan | Complete |
| 2 | Repo scaffold, Compose, migrations, sqlc, seed command, health endpoints, base tests | Complete |
| 3 | Auth, sessions, CSRF, profile, admin CLI, authorization | Complete |
| 4 | Landing page, auth pages, app shell, dashboard UI | Complete (landing redesigned) |
| 5 | 365-day DSA + Core CS curriculum, Agentic AI extension, roadmap page | Complete |
| 6 | Excel resource import, admin resource management, discovery | **Deferred** |
| 7 | Completion toggles, streaks, progress, activity calendar | Complete |
| 8 | Excalidraw whiteboards: save/load, associations, versioning, conflicts | Complete |
| 9 | Reminder worker: Resend, preferences, logs, retries, catch-up | Complete (live send needs your Resend key) |
| 10 | Hardening, tests, deployment docs, Caddy profile, CI | Complete |

### Curriculum: workbook + extension through December

- **Source workbook:** `Software_Engineering_Beginner_Roadmap.xlsx` (`Daily Plan`, `Weekly Overview`, `Skills Checklist`), copied to gitignored `private/`. It is a **learning roadmap**, not a resource URL sheet, so it was used as the curriculum source rather than as a Phase 6 import.
- **Days 1–182 (Jan 1 – Jul 1, 2027):** the workbook's 182-day sequence, remapped to start on Jan 1 so no week is lost (the workbook originally started Dec 25, 2026; both starts are Fridays, so weekdays line up). `Core topic` becomes the daily Core subtopic, `DSA` becomes the daily DSA subtopic, and `Revision` becomes a daily Core objective.
- **Days 183–365 (Jul 2 – Dec 31, 2027), authored extension:**
  - Weeks 27–28: advanced backend & reliability (concurrency, caching, queues, idempotency, retries)
  - Weeks 29–31: AI foundations (LLMs, prompting & structured outputs, embeddings/retrieval/RAG)
  - Weeks 32–36: **Agentic AI** (agent loops, tool calling, Model Context Protocol, planning/orchestration, memory/context engineering, multi-agent patterns)
  - Weeks 37–39: production AI & safety (evaluations, prompt injection/tool abuse, operating LLM apps)
  - Weeks 40–42: three applied projects (RAG study assistant, tool-using personal agent, multi-agent workflow)
  - Weeks 43–44: distributed systems & design walkthroughs; weeks 45–46: Kubernetes, IaC, delivery; weeks 47–48: behavioral & AI engineer interviews
  - Weeks 49–50: capstone sprints; weeks 51–52: spaced revision; Day 365: program finale
- **Result:** 15 subjects, 106 topics, 730 daily subtopics, 365 days per track, plus 366 original quotes. Generated deterministically by [`scripts/build_curriculum.py`](scripts/build_curriculum.py) into `backend/seeds/curriculum/{dsa,core_cs}.yaml`; validated by the Go seed loader.
- **In the app:** today's dashboard shows the real daily subtopic as the card headline (with its unit/chapter underneath); the `/roadmap` page lists every day in the current year with search, month filter, AI-only filter, and expandable weeks.

### Landing page redesign

- New **blueprint / engineering-workbench** visual direction: a cobalt blueprint hero, a cool paper/ink palette, signal orange and mint accents, and **Bricolage Grotesque** display type (replacing the warm cream + serif look). The app's tokens and typography were updated to stay coherent with the landing page.
- The hero's central device is an interactive **year map**: 52 week tiles + Day 365, coloured by phase and highlightable by phase (Agentic AI selected by default). It also shows the live quote/date, personal progress when signed in, and real program phase.
- New sections: an animated syllabus ticker; "one day, three passes" (60 min DSA + 100 min Core + 20 min revision → day complete); a five-chapter route from foundations to Agentic AI with the AI block highlighted; a toolkit triptych (Excalidraw, streak, 20:30 reminder) with custom visuals; and a final CTA with the daily quote.
- Responsive down to 390px with no horizontal overflow; reduced-motion support; keyboard-focusable phase controls.
- **21st.dev MCP:** it is not configured in this environment (`claude mcp list` shows only Playwright), and its Magic MCP requires an API key. The redesign was built manually with the existing shadcn/ui + Tailwind setup. If you connect the 21st.dev MCP later, its components can be layered in.

### Implemented features

- **Landing:** branding, deterministic IST daily quote, date, program phase, interactive year map, live personal progress for signed-in users.
- **Authentication:** registration, login, logout, Argon2id, server-side sessions in `HttpOnly` cookies, CSRF double-submit, Origin checks, rate limits, profile, password change, admin CLI.
- **Daily Grind dashboard:** real daily DSA and Core topics, unit/chapter context, difficulty, minutes, learning objectives, approved resources when present (generic task fallback if no schedule rows exist), mark/unmark, streak, progress, preview/review phases.
- **Roadmap:** all 365 or 366 days in weekly sections; search across topics; month filter; AI & agents filter (weeks 29–42, 98 days); expandable weeks; current-week marker.
- **Progress:** current/longest/total streaks, completed days, overall/DSA/Core percentages, 12-month annual activity calendar.
- **Whiteboards:** Excalidraw 0.18.1 (MIT), self-hosted fonts, scene sanitization, ownership, subject/topic/subtopic association, autosave + manual save, optimistic concurrency with reload/overwrite, delete confirmation.
- **Reminders:** separate Go worker, 20:30 IST cron, Resend, skip-if-completed, DB + provider idempotency, retries/backoff, logs, 20:30–22:00 catch-up, `-run-now`.
- **Operations:** migrations, full seed, Dockerfiles, Compose (`db`, `migrate`, `seed`, `api`, `web`; optional `worker`, `caddy` profiles), Caddyfile, `.env.example`, Makefile, CI, deployment docs.

### Not implemented

- Phase 6: Excel **resource** upload/mapping/preview/commit, admin resource management, categories UI, and unrestricted resource discovery. The curated, checked catalogue is implemented separately. (The supplied workbook contained no resource URLs, so it was used for curriculum instead.)
- Admin-only web screens (the `ADMIN` role and middleware exist).

---

## Verified

| Check | Result |
|---|---|
| `go test -count=1 ./...` with `TEST_DATABASE_URL` | Pass — unit + PostgreSQL integration tests, including roadmap API and embedded full-seed validation |
| `go vet ./...`, `gofmt` | Pass |
| `sqlc generate` + build | Pass — generated code current |
| `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build` | Pass — 7 Vitest tests; production build includes `/roadmap` and all routes |
| Full seed load | Pass — `subjects=15 topics=106 subtopics=730 schedule_days=730 quotes=366`; boundary checks day 1 / 182 / 183 / 365 |
| Browser E2E (isolated headless Chromium, production build) | Pass — landing (desktop + mobile, no overflow) → register → dashboard with real Day 1 topics/objectives → roadmap search & AI filter (98 days) → create whiteboard → draw in Excalidraw → save → API scene persisted; no unexpected console errors or failed requests (whiteboard reload was verified in the earlier E2E pass) |
| Docker Compose runtime | **Not run** — Docker unavailable here; Compose and CI YAML syntax-checked |
| Live Resend delivery | **Not run** — needs your Resend API key and verified sender |

Temporary dev servers and the PostgreSQL test cluster were stopped; temporary browser artifacts were removed.

---

## Quick start

Prerequisites: Go 1.27+, Node.js 26+, pnpm 12+, PostgreSQL 16+ (tested on 18). Docker is optional.

### Option A — Docker Compose

```bash
cp .env.example .env          # set POSTGRES_PASSWORD; never commit .env
docker compose up --build -d  # db → migrate → full seed (curriculum + quotes) → api → web
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
# open http://localhost:3000
```

Optional profiles:

```bash
# Reminder worker (set RESEND_API_KEY and RESEND_FROM_EMAIL in .env first)
docker compose --profile worker up -d worker

# Caddy reverse proxy on ports 80/443 (set APP_DOMAIN; default localhost)
docker compose --profile proxy up -d caddy
```

### Option B — Run locally

```bash
createdb csgrind_dev
export DATABASE_URL='postgres://<user>:<password>@127.0.0.1:5432/csgrind_dev?sslmode=disable'

make migrate-up
make seed-load             # full curriculum (730 sessions) + 366 quotes
make backend-run           # API on :8080

# another terminal
make frontend-install      # first time only
make frontend-dev          # Next.js on :3000, proxies /api/* to :8080
```

Create an administrator:

```bash
cd backend
go run ./cmd/admin create-admin --email you@example.com --name "Your Name"
```

Tests:

```bash
export TEST_DATABASE_URL='postgres://<user>:<password>@127.0.0.1:5432/postgres?sslmode=disable'
make backend-test-integration
make frontend-lint frontend-typecheck frontend-test frontend-build
make test                  # backend vet/tests + seed validation + frontend checks
```

Regenerate curriculum after editing the generator:

```bash
# Requires Python 3 with openpyxl and PyYAML, plus private/Software_Engineering_Beginner_Roadmap.xlsx
python scripts/build_curriculum.py
cd backend && go run ./cmd/seed -validate-only
```

---

## Environment variables

See [`.env.example`](.env.example) and [`docs/deployment.md`](docs/deployment.md).

| Variable | Purpose |
|---|---|
| `DATABASE_URL` | PostgreSQL DSN for Go commands and Compose. |
| `APP_ENV`, `APP_BASE_URL`, `ALLOWED_ORIGINS`, `COOKIE_SECURE` | Runtime mode, public origin, Origin/CORS allow-list, cookie Secure flag. |
| `SESSION_TTL_HOURS` | Session lifetime (default 720 = 30 days). |
| `TRUSTED_PROXY_CIDRS` | Proxies whose `X-Forwarded-For` is trusted for client IPs/rate limits. |
| `RESEND_API_KEY`, `RESEND_FROM_EMAIL` | Server-only account email and reminder credentials; never exposed to the frontend. |
| `REMINDER_CATCHUP_UNTIL` | Latest IST catch-up time (default 22:00; must be ≥ 20:30). |
| `APP_DOMAIN` | Hostname for the optional Caddy profile. |

---

## Project structure

```text
cs-grind-2027/
├── frontend/                       # Next.js 16 App Router UI
│   ├── src/app/                    # /, /login, /register, (app)/dashboard, roadmap, progress, whiteboards, settings
│   ├── src/components/             # landing, roadmap, dashboard, progress, whiteboards, settings, auth, shadcn ui
│   ├── src/lib/                    # apiFetch, types, IST formatting (+ Vitest tests)
│   └── public/                     # Excalidraw fonts + MIT license
├── backend/
│   ├── cmd/{api,worker,admin,migrate,seed}/
│   ├── internal/                   # apperr, auth, calendar, config, db, email, handlers, httpx, middleware,
│   │                               # models, ratelimit, repositories, scheduler, seed, services, testutil, whiteboard
│   ├── migrations/                 # 7 up/down migrations + embedded FS
│   ├── queries/                    # sqlc queries
│   └── seeds/                      # generated dsa.yaml + core_cs.yaml + quotes.yaml
├── scripts/build_curriculum.py     # workbook parser + authored extension → seed YAML
├── deploy/Caddyfile
├── docs/{architecture,database-design,resource-import,deployment}.md
├── private/                        # gitignored workbook copy
├── docker-compose.yml
├── Makefile
└── .github/workflows/ci.yml
```

---

## Key decisions

| Area | Decision |
|---|---|
| Backend | Go + Chi + sqlc + pgx/v5 + golang-migrate |
| Database | PostgreSQL 16+ (18 tested), 18 domain/support tables |
| Auth | Database-backed sessions in `HttpOnly` cookies + CSRF + Origin checks |
| Frontend | Next.js 16, React 19, TypeScript, Tailwind 4, shadcn/ui (Radix), Lucide, Bricolage Grotesque + Geist |
| Curriculum | Generated seed YAML: workbook weeks 1–26 + authored weeks 27–52 + finale; 365 days per track |
| Whiteboard | `@excalidraw/excalidraw` 0.18.1 (MIT), scenes in JSONB |
| Reminders | Separate Go worker, 20:30 `Asia/Kolkata`, Resend, idempotent claims |
| Deferred | Generic Excel resource import and admin resource management |

### Product rules

- All dates, day numbers, streaks, quotes, and reminders use **Asia/Kolkata**.
- Completion can be changed **only for the current IST day**, every year.
- A day is complete only when **both** DSA and Core are marked done.
- Overall progress uses current-year completions divided by twice the days in that year (730 or 732 sessions).
- The original 365-day curriculum is a reusable template. Leap years add a February 29 review of February 28; March onward keeps its month/day topics.
- Calendars and annual progress follow the current IST year. Streaks continue across New Year and completion history is retained. Open pages refresh at IST midnight or when an idle tab resumes.
- Migration 8 removes fixed-year storage limits without deleting existing completions or changing claimed reminder idempotency keys.
- Streaks are recomputed from actual completed days on every mutation and never reset on logout or session expiry.
- Excalidraw scenes are validated and sanitized server-side; links are limited to `http`, `https`, and `mailto`.

---

## Learning resources

The roadmap and dashboard now expose an approved learning-resource catalogue: 264 links, including 28 YouTube videos, across all 106 topic groups. Expand **Resources** beside a topic to filter by source or type. Daily references and broader topic guides are labelled separately. Page and video metadata checks are timestamped; historical-version notes are shown. See [collection, verification, coverage, and loading details](resource-collector/README.md). Existing databases can load the catalogue with `make resources-load`; new embedded seed runs include it.

## Social sign-in

Google and GitHub sign-in are implemented with optional backend credentials. Login and registration show provider availability, and Settings supports explicitly connecting providers to an existing account. Follow [the setup guide](docs/social-sign-in.md) for OAuth app registration, exact callback URLs, local configuration, and production settings.

## Documentation

- [`docs/architecture.md`](docs/architecture.md) — architecture baseline, curriculum provenance, phase statuses.
- [`docs/database-design.md`](docs/database-design.md) — ERD, tables, constraints, indexes, migrations.
- [`docs/deployment.md`](docs/deployment.md) — production deployment, backups, worker operation, security checklist.
- [`docs/resource-import.md`](docs/resource-import.md) — design for the deferred Phase 6 import.
- [`backend/seeds/README.md`](backend/seeds/README.md) — seed formats and invariants.
- [`scripts/README.md`](scripts/README.md) — how the curriculum is generated.

## Weekly review, catch-up, and account recovery

The **Review** navigation item opens weekly reviews and a searchable missed-topic backlog. Reviews follow Monday–Sunday in IST, include sessions since registration, preserve private reflections per week, and preview the following week’s topics and estimated workload. Past missed sessions can be marked caught up or undone without changing daily streaks or annual completion percentages. History and catch-up work persist across calendar years.

Password reset is available from **Forgot password?** on login. Registration sends an email verification link when transactional email is configured; Settings shows verification status and supports resend. Reset links expire after one hour; verification links expire after 24 hours. Both are single use. A password reset signs out all existing sessions. Google/GitHub-only accounts recover through their provider.

Apply migration 10 before starting the updated API. Set `RESEND_API_KEY`, `RESEND_FROM_EMAIL` (a verified sender), and the correct `APP_BASE_URL` on the **API** service; the reminder worker is not required for account emails. Without email configuration, study features remain usable and account recovery reports that delivery is unavailable. See [review and account email details](docs/review-and-account-email.md).
