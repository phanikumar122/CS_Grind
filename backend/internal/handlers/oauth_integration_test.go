package handlers_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"testing"
	"time"

	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/handlers"
	"csgrind/backend/internal/oauthclient"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/services"
	"csgrind/backend/internal/testutil"
)

type fakeOAuthProvider struct {
	email, subject string
	calls          int
}

func (f *fakeOAuthProvider) AuthorizationURL(state, verifier string) string {
	return "https://provider.example/authorize?state=" + url.QueryEscape(state)
}
func (f *fakeOAuthProvider) Identity(_ context.Context, code, verifier string) (oauthclient.Identity, error) {
	f.calls++
	return oauthclient.Identity{Email: f.email, Subject: f.subject, Name: "Social User"}, nil
}

func TestOAuthSignInAndLinking(t *testing.T) {
	db := testutil.NewMigratedDB(t)
	store := repositories.New(db.Pool)
	authService := services.NewAuthService(store, time.Hour)
	google := &fakeOAuthProvider{email: "social@example.com", subject: "google-123"}
	github := &fakeOAuthProvider{email: "social@example.com", subject: "github-456"}
	oauth := services.NewOAuthService(store, authService, map[string]services.OAuthProvider{"google": google, "github": github})
	router := handlers.NewRouter(handlers.Deps{Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Health: services.NewHealthService(store), Auth: authService, OAuth: oauth, AppBaseURL: testOrigin, Progress: services.NewProgressService(store), Whiteboards: services.NewWhiteboardService(store), Reminders: services.NewReminderService(store), AllowedOrigins: []string{testOrigin}, SessionTTL: time.Hour, CookieSecure: true})
	client := newAPIClient(t, router)
	start := func(c *apiClient, provider, action, next string) string {
		t.Helper()
		rec := c.do("POST", "/api/v1/auth/oauth/"+provider+"/"+action, map[string]string{"next": next})
		if rec.Code != 200 {
			t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
		}
		body := decodeJSON[map[string]string](t, rec)
		u, err := url.Parse(body["authorization_url"])
		if err != nil {
			t.Fatal(err)
		}
		cookie := c.cookies["csg_oauth"]
		if cookie == nil || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 600 {
			t.Fatalf("oauth cookie: %+v", cookie)
		}
		return "/api/v1/auth/oauth/" + provider + "/callback?code=code&state=" + u.Query().Get("state")
	}
	// Cross-origin starts cannot plant a login request.
	rec := client.do("POST", "/api/v1/auth/oauth/google/start", map[string]string{"next": "/dashboard"}, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") })
	requireErrorCode(t, rec, 403, "ORIGIN_NOT_ALLOWED")
	callback := start(client, "google", "start", "https://evil.example")
	attacker := newAPIClient(t, router)
	rec = attacker.do("GET", callback, nil)
	if rec.Code != 303 || google.calls != 0 {
		t.Fatal("callback accepted without browser binding")
	}
	rec = client.do("GET", callback, nil)
	if rec.Code != 303 || rec.Header().Get("Location") != testOrigin+"/dashboard" {
		t.Fatalf("callback: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if client.cookies[auth.SessionCookieName] == nil || client.cookies[auth.CSRFCookieName] == nil {
		t.Fatal("missing app session")
	}
	replay := client.do("GET", callback, nil)
	if replay.Code != 303 || google.calls != 1 {
		t.Fatal("flow replayed")
	}
	status := client.do("GET", "/api/v1/auth/connections", nil)
	connections := decodeJSON[services.OAuthConnections](t, status)
	if connections.HasPassword || len(connections.Providers) != 1 || connections.Providers[0] != "google" {
		t.Fatalf("connections: %+v", connections)
	}
	me := client.do("GET", "/api/v1/auth/me", nil)
	user := decodeJSON[struct {
		User struct {
			ID string `json:"id"`
		}
	}](t, me)
	var reminders int
	if err := db.Pool.QueryRow(t.Context(), `SELECT count(*) FROM reminder_preferences WHERE user_id=$1 AND enabled`, user.User.ID).Scan(&reminders); err != nil || reminders != 0 {
		t.Fatalf("social sign-up reminders=%d err=%v", reminders, err)
	}
	// A different provider with the same email requires explicit account linking.
	stranger := newAPIClient(t, router)
	callback = start(stranger, "github", "start", "/progress")
	rec = stranger.do("GET", callback, nil)
	target, _ := url.Parse(rec.Header().Get("Location"))
	if target.Query().Get("oauth_error") != "link_required" || stranger.cookies[auth.SessionCookieName] != nil {
		t.Fatal("silently linked by email")
	}
	// Linking requires the existing session and CSRF token.
	rec = client.do("POST", "/api/v1/auth/oauth/github/link", map[string]string{"next": "/settings"}, func(r *http.Request) { r.Header.Del(auth.CSRFHeaderName) })
	requireErrorCode(t, rec, 403, "CSRF_FAILED")
	callback = start(client, "github", "link", "/settings")
	rec = client.do("GET", callback, nil)
	if rec.Header().Get("Location") != testOrigin+"/settings?oauth_connected=1" {
		t.Fatalf("link redirect: %s", rec.Header().Get("Location"))
	}
	// Subsequent GitHub sign-in resolves the original user, even if email changes.
	github.email = "changed@example.com"
	callback = start(stranger, "github", "start", "/roadmap")
	rec = stranger.do("GET", callback, nil)
	if rec.Header().Get("Location") != testOrigin+"/roadmap" {
		t.Fatal("return path lost")
	}
	me = stranger.do("GET", "/api/v1/auth/me", nil)
	again := decodeJSON[struct {
		User struct {
			ID string `json:"id"`
		}
	}](t, me)
	if again.User.ID != user.User.ID {
		t.Fatal("provider login created a duplicate user")
	}
	// A provider-only account cannot sign in with an empty local password.
	login := stranger.do("POST", "/api/v1/auth/login", map[string]string{"email": "social@example.com", "password": ""})
	requireErrorCode(t, login, 401, "INVALID_CREDENTIALS")
	// Cancelled consent consumes the flow and does not exchange a token.
	callback = start(client, "google", "start", "/progress")
	before := google.calls
	rec = client.do("GET", callback+"&error=access_denied", nil)
	if google.calls != before {
		t.Fatal("cancelled consent exchanged token")
	}
	target, _ = url.Parse(rec.Header().Get("Location"))
	if target.Query().Get("oauth_error") != "cancelled" {
		t.Fatal("missing cancellation feedback")
	}
	// Expired requests are rejected before contacting a provider.
	callback = start(client, "google", "start", "/progress")
	if _, err := db.Pool.Exec(t.Context(), `UPDATE oauth_flows SET expires_at=now()-interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	rec = client.do("GET", callback, nil)
	if google.calls != before {
		t.Fatal("expired request exchanged token")
	}
	// Connecting must finish in the exact session that initiated it.
	callback = start(client, "google", "link", "/settings")
	client.cookies[auth.SessionCookieName] = stranger.cookies[auth.SessionCookieName]
	before = google.calls
	rec = client.do("GET", callback, nil)
	target, _ = url.Parse(rec.Header().Get("Location"))
	if target.Query().Get("oauth_error") != "session_expired" || google.calls != before {
		t.Fatal("connected account despite a changed initiating session")
	}
	// A local account retains its password after explicitly connecting Google.
	local := newAPIClient(t, router)
	if response := register(local, "local-existing@example.com", "Local User", false); response.Code != 201 {
		t.Fatalf("register local: %d %s", response.Code, response.Body.String())
	}
	original, err := store.Auth().GetCredentialsByEmail(t.Context(), "local-existing@example.com")
	if err != nil {
		t.Fatal(err)
	}
	google.subject, google.email = "google-local", "local-existing@example.com"
	callback = start(stranger, "google", "start", "/dashboard")
	rec = stranger.do("GET", callback, nil)
	target, _ = url.Parse(rec.Header().Get("Location"))
	if target.Query().Get("oauth_error") != "link_required" {
		t.Fatal("local email collision was auto-linked")
	}
	callback = start(local, "google", "link", "/settings")
	rec = local.do("GET", callback, nil)
	if rec.Header().Get("Location") != testOrigin+"/settings?oauth_connected=1" {
		t.Fatal("could not connect local user")
	}
	current, err := store.Auth().GetCredentialsByEmail(t.Context(), "local-existing@example.com")
	if err != nil || current.ID != original.ID || current.PasswordHash != original.PasswordHash {
		t.Fatal("connecting changed existing local credentials")
	}
	callback = start(local, "github", "link", "/settings")
	rec = local.do("GET", callback, nil)
	target, _ = url.Parse(rec.Header().Get("Location"))
	if target.Query().Get("oauth_error") != "account_in_use" {
		t.Fatal("provider account could be stolen by another user")
	}

}
