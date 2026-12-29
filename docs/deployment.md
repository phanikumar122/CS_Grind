# Deployment Guide

This guide covers the reference deployment for CS Grind 2027: one small Linux host running Docker Compose behind Caddy, with PostgreSQL, the Go API, the reminder worker, and Next.js. Managed PostgreSQL is also supported; only `DATABASE_URL` changes.

> **Scope note (2026-12-29):** Phase 5 is implemented: the 365-day DSA and Core CS curriculum (including the Agentic AI extension) and the in-app roadmap page are part of this build. Phase 6 (Excel resource import and admin resource management) remains deferred; the supplied workbook was a curriculum roadmap, not a resource URL sheet. Resources will attach to the existing schedule once Phase 6 is built.

---

## 1. Topology

```text
Internet :80/:443
   -> caddy (TLS, HTTP->HTTPS, gzip/zstd)
        /api/*, /healthz, /readyz -> api:8080
        everything else           -> web:3000
   api     -> db:5432
   worker  -> db:5432 and https://api.resend.com
   web     -> api:8080 (internal rewrite fallback)
```

- Only Caddy publishes ports `80` and `443`. The Compose file binds `db`, `api`, and `web` ports to `127.0.0.1` for local verification; remove those `ports:` entries in a hardened production override if you do not need host access.
- `worker` and `caddy` are behind Compose profiles so a basic local `docker compose up` does not require a Resend key or a public domain.
- The database volume is mounted at `/var/lib/postgresql`, which is where PostgreSQL 18+ official images keep versioned data directories.

---

## 2. Prerequisites

1. A Linux host with Docker Engine and Docker Compose v2.
2. A DNS `A`/`AAAA` record for your domain pointing at the host. Ports 80 and 443 must be reachable so Caddy can obtain a certificate.
3. A [Resend](https://resend.com) account with a verified sending domain and an API key that can send email. Verify SPF/DKIM records as Resend instructs before enabling the worker.
4. This repository checked out on the host.

---

## 3. Production environment

Copy `.env.example` to `.env` and set at least:

```dotenv
POSTGRES_DB=csgrind
POSTGRES_USER=csgrind
POSTGRES_PASSWORD=<long random URL-safe password>

APP_ENV=production
APP_BASE_URL=https://grind.example.com
ALLOWED_ORIGINS=https://grind.example.com
COOKIE_SECURE=true
SESSION_TTL_HOURS=720
LOG_LEVEL=info
TRUSTED_PROXY_CIDRS=172.16.0.0/12

APP_DOMAIN=grind.example.com
RESEND_API_KEY=re_<secret>
RESEND_FROM_EMAIL=CS Grind 2027 <reminders@grind.example.com>
REMINDER_CATCHUP_UNTIL=22:00
```

Notes:

- `APP_ENV=production` makes the API require HTTPS origins, `COOKIE_SECURE=true`, and an explicit `ALLOWED_ORIGINS`.
- `TRUSTED_PROXY_CIDRS` defaults to `172.16.0.0/12` in Compose so the API trusts `X-Forwarded-For` from Caddy/web containers for client IPs and rate limiting. If you use a custom Docker network outside that range, set the actual CIDR. Do not trust public ranges.
- `POSTGRES_PASSWORD` is interpolated into a URL; use a URL-safe value or percent-encode reserved characters. If you prefer a fully custom DSN, set `DATABASE_URL` for direct `go run` usage and keep Compose's constructed URL consistent.
- `.env` is gitignored. Never commit it. Prefer a secret manager or host-level secret files for `RESEND_API_KEY` and the database password in production.
- The browser only ever talks to the public HTTPS origin. `RESEND_API_KEY` exists only in the `worker` container.

---

## 4. First deploy

```bash
cp .env.example .env
# edit .env with production values
docker compose --profile proxy --profile worker up --build -d
```

On startup Compose:

1. Starts PostgreSQL and waits for its health check.
2. Runs `migrate up` once (embedded SQL migrations).
3. Runs `seed` once: validates and loads the 365-day DSA + Core CS curriculum (730 daily sessions) and 366 quotes (idempotent).
4. Starts the API and waits for `/readyz`.
5. Starts the web container and Caddy.
6. Starts the reminder worker (profile `worker`); it catches up today's batch if the host clock is inside 20:30–22:00 IST.

Verify:

```bash
docker compose ps
curl -fsS https://grind.example.com/healthz
curl -fsS https://grind.example.com/readyz
curl -fsS https://grind.example.com/api/v1/public/landing | jq .
```

Open `https://grind.example.com`, register an account, and confirm the landing quote, dashboard, and whiteboard editor load.

### Create an administrator

There is no default admin. Create one with the CLI (password is read interactively; nothing is passed on the command line):

```bash
docker compose run --rm --entrypoint /app/admin api create-admin \
  --email you@example.com --name "Your Name"
```

Admin-only web screens (resource management/imports) are not part of this cut because Phase 6 is deferred; the `ADMIN` role and middleware are ready for them.

### Test a real reminder send

Reminders normally send at **20:30 IST**. To test the configured Resend credentials immediately during a 2027 date, run one batch manually (this bypasses the 20:30–22:00 window but still respects preferences, completed-day skips, and idempotent claims):

```bash
docker compose --profile worker run --rm worker -run-now
```

Then check the `reminder_logs` table for `SENT`/`FAILED` and the Resend dashboard for the message ID. Re-running the command the same day will not send a second email to the same user.

---

## 5. Day-to-day operations

| Task | Command |
|---|---|
| Start/update stack | `docker compose --profile proxy --profile worker up --build -d` |
| Logs | `docker compose logs -f --tail=100 api worker caddy web` |
| Apply new migrations | `docker compose run --rm migrate up` (or a normal `up --build`) |
| Check migration version | `docker compose run --rm --entrypoint /app/migrate api version` |
| Reload curriculum + quotes after changing seeds | `docker compose run --rm --entrypoint /app/seed api` |
| Reload only quotes (keeps curriculum untouched) | `docker compose run --rm --entrypoint /app/seed api -quotes-only` |
| Stop stack | `docker compose --profile proxy --profile worker down` |
| Database shell | `docker compose exec db psql -U csgrind -d csgrind` |

### Backups

Take a logical backup before every upgrade and on a schedule:

```bash
docker compose exec -T db pg_dump -U csgrind -d csgrind -Fc > csgrind-$(date +%F).dump
# restore into a fresh database:
docker compose exec -T db pg_restore -U csgrind -d csgrind --clean --if-exists < csgrind-YYYY-MM-DD.dump
```

Also back up the `caddy_data` volume if you want to avoid re-issuing TLS certificates, and store dumps off the host. Test a restore periodically.

### Upgrades

1. Back up the database.
2. Pull the new code and review migrations.
3. `docker compose --profile proxy --profile worker up --build -d` (the `migrate` one-shot job runs first; API/worker/web wait for it).
4. Check `/readyz`, logs, and a quick landing/login/whiteboard smoke test.
5. Roll back the image and restore the backup if a migration is destructive; down migrations exist for development but are not a substitute for backups in production.

---

## 6. Reminder worker behaviour

- Cron: `30 20 * * *` in `Asia/Kolkata` (fixed). Timezone data is embedded in the binary.
- Catch-up: on startup, if the current IST time is between 20:30 and `REMINDER_CATCHUP_UNTIL` (default 22:00) on a 2027 date, the worker runs that day's batch before waiting for the next tick.
- Eligibility: active users with `reminder_preferences.enabled = true`. Users who completed both tasks are logged `SKIPPED` with reason `ALREADY_COMPLETED`.
- Content: day quote, the day's DSA topic and Core CS topic from the seeded curriculum, dashboard link, and settings link. If schedule rows are ever absent, the email falls back to generic track lines.
- Duplicate prevention: `UNIQUE (user_id, reminder_date, reminder_type)`, atomic claim (`FOR UPDATE`-style conditional upsert), stable Resend `Idempotency-Key`, and retry cap (3 claims). A crash after provider acceptance but before the DB update cannot produce a second send inside Resend's 24-hour idempotency window.
- Failures are recorded as `FAILED` with a sanitized error; transient errors (`429`, `5xx`, network) retry up to 3 HTTP attempts per claim with backoff. Permanent `4xx` errors do not retry inside the run.
- Run only one worker replica unless you rely on the claim logic; the claim makes multiple workers safe, but one is sufficient for this scale.

---

## 7. Security checklist

- [ ] HTTPS only via Caddy; HSTS header enabled; HTTP redirects to HTTPS.
- [ ] `APP_ENV=production`, `COOKIE_SECURE=true`, exact HTTPS `ALLOWED_ORIGINS`, `APP_BASE_URL` HTTPS.
- [ ] `POSTGRES_PASSWORD` and `RESEND_API_KEY` are strong, unique, and not committed.
- [ ] Host firewall exposes only 22 (restricted), 80, and 443. Database/API/web host ports are loopback-only or removed.
- [ ] `TRUSTED_PROXY_CIDRS` covers only your reverse-proxy network.
- [ ] One API replica (the rate limiter is in-memory per instance); scale horizontally only after moving rate limits to a shared store.
- [ ] Backups run on a schedule and a restore has been tested.
- [ ] Admin accounts are created via the CLI and limited to people who need them.
- [ ] Review `reminder_logs` and worker logs for repeated failures.
- [ ] Dependency updates: `go get -u` in a branch, `pnpm update`, rerun the test suite and production build.

### Current security limitations to know

- **No CSP header yet.** Next.js and Excalidraw rely on inline styles/scripts; a nonce-based Content-Security-Policy should be added with a dedicated Next.js middleware pass. The app currently sets `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, and Caddy strips the `Server` header.
- **No email verification or password reset.** Password change requires the current password while signed in.
- **Rate limiting is per API instance and in-memory.** It resets on restart.
- **Session cleanup is not automated.** Expired/revoked sessions are rejected on use but remain in the table until a future maintenance task.
- **No object storage.** Excalidraw images are embedded in scene JSON and capped at 5 MB per scene. Large image-heavy boards are intentionally rejected.
- **No admin web UI, Excel resource import, or admin resource management.** These are deferred with Phase 6; the `ADMIN` role and middleware exist, and the resource tables are ready.
- **No student resource library yet.** The curriculum and roadmap are live, but imported learning resources will only appear on day cards after Phase 6 is built.
