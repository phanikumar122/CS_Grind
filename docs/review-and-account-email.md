# Review and account email

## Study history

`/review` contains **Weekly review** and **Backlog**. Weeks run Monday–Sunday using Asia/Kolkata civil dates. Only scheduled sessions on or after the account’s IST registration date are included. Today’s unfinished sessions become missed only after the IST day ends. Earlier weeks can be reviewed back to the registration week.

Weekly summaries distinguish completed-on-time, missed, caught-up, and scheduled sessions. Scheduled totals include the entire week; on the current week, completion counts describe progress so far. The next-week preview lists topics, session count, and estimated minutes. Reflections are private, saved explicitly per week, and limited to 4,000 Unicode characters. A failed save retains the draft, and changing weeks prompts before discarding edits.

The backlog supports topic/date search, track and status filters, pagination, learning-resource links, marking caught up, and undo. Catch-up completions are stored in their own table. They never update `daily_completions`, streaks, or annual completion percentages. Sessions completed on their scheduled date cannot be recorded as catch-up. History follows the recurring annual curriculum, including February 29 review sessions, and remains available across years.

## Account email setup

Apply migration 10, regenerate queries with `make sqlc-generate` if editing SQL, and start the API with:

- `RESEND_API_KEY`: a real Resend API key.
- `RESEND_FROM_EMAIL`: a valid sender on a verified sending domain.
- `APP_BASE_URL`: the externally reachable site origin, using HTTPS in production.

The API sends account emails directly through the existing transactional sender. The optional reminder worker is independent. Compose passes the same server-only mail variables to both services. Without mail configuration, registration and studying remain available, Settings explains the unavailable delivery, and reset requests return `503 EMAIL_UNAVAILABLE`. No account email is sent until configuration is present. Registration is not rolled back when delivery fails; users can resend from Settings.

New password accounts start unverified. Registration requests verification automatically. Settings offers resend and status refresh; a banner links to it until verified. Verified provider identities confirm the account email only when the provider email matches the local account. Existing provider-only accounts are marked verified by the migration. Existing password accounts can verify through Settings. Unverified status does not block studying.

## Recovery behavior

- `/forgot-password` accepts an email and always gives the same successful response for existing, unknown, inactive, and provider-only accounts. Provider-only accounts should recover through Google or GitHub. Global email misconfiguration returns the same availability error for everyone.
- Reset tokens expire in one hour; verification tokens expire in 24 hours. New requests within 60 seconds reuse the cooldown without sending another email. A later request replaces the previous link.
- Raw tokens are included only in the email link’s URL fragment, keeping them out of HTTP access logs and referrers. The form submits the token by POST after user confirmation. No token is returned in the normal API response or application log.
- Only token hashes are stored. Purpose, expiry, active-account state, and single-use consumption are checked server-side. Consumption and the account update run in one transaction. Concurrent submissions cannot both consume the same link.
- Password reset uses the existing password policy, revokes every session, and requires a fresh login. A Settings password change invalidates pending reset links and revokes other sessions.
- Account requests are rate limited per IP; verification resends also have a per-account limit and persistent cooldown. Authenticated mutations retain the existing session, Origin, and CSRF protections.
- Delivery errors are sanitized. Failed sends remove the unsent token so the user can retry. Reset requests hide recipient-specific delivery failure behind the generic response to avoid revealing account existence; operators receive a generic warning in API logs.

## Persistence and endpoints

Migration 10 adds `users.email_verified_at`, `account_action_tokens`, `catchup_completions`, and `weekly_reflections`; its down migration removes those additions. Existing daily completion history is unchanged.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/api/v1/review?week=YYYY-MM-DD` | Review, backlog, reflection, and following-week preview; Monday date optional |
| PUT | `/api/v1/review/catchup` | `{date, track, completed}`; authenticated |
| PUT | `/api/v1/review/reflection` | `{week_start, reflection}`; authenticated |
| GET | `/api/v1/auth/email-status` | Global account email availability |
| POST | `/api/v1/auth/forgot-password` | `{email}`; public, generic success |
| POST | `/api/v1/auth/reset-password` | `{token, password}`; public |
| POST | `/api/v1/auth/verify-email` | `{token}`; public, explicit confirmation |
| POST | `/api/v1/auth/resend-verification` | Authenticated resend |

`auth/me`, login, registration, and profile responses now include `user.email_verified`.

## Verification

PostgreSQL integration coverage includes partial-day backlogs, account start dates, ownership isolation, idempotent catch-up and undo, unchanged annual progress, reflection persistence, invalid dates, year boundaries, leap days, hashed tokens, purpose separation, cooldown, expiry, replay, concurrent consumption, password/session invalidation, provider-only recovery, delivery failure, Origin, CSRF, and rate limits.

Browser checks use a separate synthetic database and local mailbox; they do not send real email. Live Resend delivery still needs configured credentials and a verified domain.
