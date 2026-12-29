# Google and GitHub sign-in

The login and registration pages support Google and GitHub. Each provider is enabled independently when its client ID and secret are present in the **API process** environment. Email/password remains available. No provider credentials go into frontend variables.

For local testing, open **http://localhost:3000** consistently. `localhost` and `127.0.0.1` have different cookies. The application origin must match `APP_BASE_URL`.

## 1. Create the Google OAuth app

1. Open [Google Cloud Console](https://console.cloud.google.com/) and select or create a project.
2. Open **Google Auth Platform** (or **APIs & Services → OAuth consent screen**). Set the app name to **CS Grind Year**, choose a support email, and configure the audience. For a personal app, use External and add your Google email as a test user while the app is in Testing.
3. Create an **OAuth client ID** with application type **Web application**.
4. Set the authorized JavaScript origin to `http://localhost:3000`.
5. Add this exact authorized redirect URI:

   ```text
   http://localhost:3000/api/v1/auth/oauth/google/callback
   ```

6. Save the client ID as `GOOGLE_CLIENT_ID` and the client secret as `GOOGLE_CLIENT_SECRET` in your backend environment.

The app requests only `openid`, `email`, and `profile`. Your Google email must be verified. No Google API key is needed.

## 2. Create the GitHub OAuth app

1. Open [GitHub → Settings → Developer settings → OAuth Apps](https://github.com/settings/developers).
2. Select **New OAuth App**. Use **CS Grind Year** for the name and `http://localhost:3000` for the homepage URL.
3. Set this exact authorization callback URL:

   ```text
   http://localhost:3000/api/v1/auth/oauth/github/callback
   ```

4. Register the app, generate a client secret, and save the values as `GITHUB_CLIENT_ID` and `GITHUB_CLIENT_SECRET` in your backend environment.

Use an **OAuth App**, rather than a personal access token. The app requests only `read:user` and `user:email`; it does not request repository access. A private GitHub email works as long as at least one email is verified. The verified primary address is preferred.

## 3. Configure and restart

### Docker Compose

Copy `.env.example` to `.env` if you have not already created `.env`. Keep existing database and other settings. Set:

```dotenv
APP_BASE_URL=http://localhost:3000
ALLOWED_ORIGINS=http://localhost:3000
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GITHUB_CLIENT_ID=your-github-client-id
GITHUB_CLIENT_SECRET=your-github-client-secret
```

Then run:

```bash
docker compose run --rm migrate up
docker compose up -d --build api web
```

### Running Go directly

The Go API reads process environment variables; it does not load `.env` automatically. Export the four provider variables and keep your existing `DATABASE_URL` and `APP_BASE_URL`, then restart the API with `make backend-run`. You can also export them from your process manager. Changing a frontend environment file will not configure the backend.

The current local development app already has migration 9 applied. New environments must run `make migrate-up` before starting this API version.

After restarting, open `/login`: the configured provider buttons should be enabled. You can confirm the availability flags at `/api/v1/auth/providers`; this endpoint never returns credentials. Test each provider with a real account once configured.

## Existing accounts and reminders

If your email already belongs to a CS Grind account, first sign in using your existing method. Go to **Settings → Connected accounts** and select **Connect Google** or **Connect GitHub**. That provider will then sign in to the same account with its existing progress, streaks, and boards. Accounts are not automatically merged based on an email match.

New social accounts start with email reminders **off**. Enable reminders in Settings if you want them. Provider-only accounts manage passwords with their provider; existing local passwords still work after connecting a provider.

## Going live

Replace localhost with your HTTPS website origin in `APP_BASE_URL`, `ALLOWED_ORIGINS`, and the providers' callback settings. Set `COOKIE_SECURE=true` and use the existing production configuration. Prefer separate development and production OAuth apps, especially because a GitHub OAuth App has one callback URL. Configure Google's production audience/consent publishing requirements for your intended users.

## Recovery and verification

- **Provider button disabled:** the corresponding client ID/secret pair is missing from the API environment. Restart the API after adding it. Supplying just one value fails configuration validation.
- **Redirect URI mismatch:** compare the provider's registered callback with `APP_BASE_URL/api/v1/auth/oauth/{provider}/callback`, including scheme, hostname, port, path, and trailing slash.
- **Request expired:** start again in the same browser. Requests expire after ten minutes and are single-use. Starting another social sign-in replaces the pending request in that browser.
- **Email verification required:** verify an email with Google or GitHub before retrying.
- **Link required:** sign in using your existing method, then connect the provider in Settings.
- **Cancelled consent:** no account is created or linked; use the retry button or another sign-in method.

The backend uses authorization code flow with PKCE, provider-specific state, browser binding, and single-use database records. Linking also requires the original authenticated session and CSRF protection. Provider access tokens are used only for profile lookup and are not persisted. Query parameters containing authorization codes are omitted from application request logs.

Automated tests cover token exchange/profile parsing for both providers, verified emails (including private GitHub emails), callback state/cookies, replay/expiry/cancellation, local sessions, safe return URLs, email collision handling, explicit linking, and provider-subject continuity. They use local mocks and do not contact Google or GitHub. Real provider consent and production deployment must be tested after credentials are configured.
