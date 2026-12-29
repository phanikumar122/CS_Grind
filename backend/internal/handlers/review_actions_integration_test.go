package handlers_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"csgrind/backend/internal/email"
	"csgrind/backend/internal/handlers"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/services"
	"csgrind/backend/internal/testutil"
)

type actionEmailSink struct{ messages []email.Message }

func (s *actionEmailSink) Send(_ context.Context, m email.Message) (string, error) {
	s.messages = append(s.messages, m)
	return "test", nil
}
func TestReviewAndAccountActionHTTPGuards(t *testing.T) {
	d := testutil.NewMigratedDB(t)
	store := repositories.New(d.Pool)
	box := &actionEmailSink{}
	svc := services.NewAuthService(store, time.Hour, services.WithAccountEmail(box, "test@example.com", testOrigin))
	router := handlers.NewRouter(handlers.Deps{Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Health: services.NewHealthService(store), Auth: svc, Review: services.NewReviewService(store), Progress: services.NewProgressService(store), Whiteboards: services.NewWhiteboardService(store), Reminders: services.NewReminderService(store), AllowedOrigins: []string{testOrigin}})
	client := newAPIClient(t, router)
	requireErrorCode(t, client.do("GET", "/api/v1/review", nil), 401, "UNAUTHORIZED")
	for _, endpoint := range []string{"forgot-password", "reset-password", "verify-email"} {
		requireErrorCode(t, client.do("POST", "/api/v1/auth/"+endpoint, map[string]string{"email": "test@example.com"}, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }), 403, "ORIGIN_NOT_ALLOWED")
	}
	if rec := register(client, "http-actions@example.com", "Test", false); rec.Code != 201 {
		t.Fatal(rec.Body.String())
	}
	if len(box.messages) != 1 {
		t.Fatal("registration did not send verification email")
	}
	for _, path := range []string{"/api/v1/review/catchup", "/api/v1/review/reflection", "/api/v1/auth/resend-verification"} {
		method := "PUT"
		if path == "/api/v1/auth/resend-verification" {
			method = "POST"
		}
		requireErrorCode(t, client.do(method, path, map[string]string{}, func(r *http.Request) { r.Header.Del("X-CSRF-Token") }), 403, "CSRF_FAILED")
	}
	requireErrorCode(t, client.do("PUT", "/api/v1/review/catchup", map[string]string{}), 400, "BAD_REQUEST")
	requireErrorCode(t, client.do("PUT", "/api/v1/review/reflection", map[string]string{"week_start": "2099-01-01", "reflection": "wrong week"}), 400, "BAD_REQUEST")
	requireErrorCode(t, client.do("GET", "/api/v1/review?week=invalid", nil), 400, "BAD_REQUEST")
	a := client.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "http-actions@example.com"})
	b := client.do("POST", "/api/v1/auth/forgot-password", map[string]string{"email": "unknown@example.com"})
	if a.Code != 204 || a.Code != b.Code || a.Body.String() != b.Body.String() {
		t.Fatal("reset request exposed account existence")
	}
	requireErrorCode(t, client.do("POST", "/api/v1/auth/reset-password", map[string]string{"token": "bad", "password": testPassword}), 400, "BAD_REQUEST")
	// Public account endpoints have a dedicated per-IP limit.
	for i := 0; i < 12; i++ {
		client.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": "bad"})
	}
	requireErrorCode(t, client.do("POST", "/api/v1/auth/verify-email", map[string]string{"token": "bad"}), 429, "RATE_LIMITED")
}
