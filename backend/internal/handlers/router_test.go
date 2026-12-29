package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/services"
)

type fakePinger struct {
	err   error
	calls int
}

func (f *fakePinger) Ping(context.Context) error {
	f.calls++
	return f.err
}

func testRouter(pinger *fakePinger) http.Handler {
	return NewRouter(Deps{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		Health:         services.NewHealthService(pinger),
		Auth:           services.NewAuthService(nil, time.Hour),
		Progress:       services.NewProgressService(nil),
		Whiteboards:    services.NewWhiteboardService(nil),
		Reminders:      services.NewReminderService(nil),
		AllowedOrigins: []string{"http://localhost:3000"},
		SessionTTL:     time.Hour,
	})
}

func doRequest(t *testing.T, router http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response body %q: %v", rec.Body.String(), err)
	}
	return out
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	pinger := &fakePinger{err: errors.New("database is down")}
	router := testRouter(pinger)
	rec := doRequest(t, router, http.MethodGet, "/healthz", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if pinger.calls != 0 {
		t.Fatalf("liveness called database %d times, want 0", pinger.calls)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, want DENY", got)
	}
	if id := rec.Header().Get("X-Request-ID"); id == "" {
		t.Error("X-Request-ID is empty")
	}

	body := decodeBody[map[string]string](t, rec)
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
}

func TestReadyz(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   map[string]any
	}{
		{
			name:       "ready",
			wantStatus: http.StatusOK,
			wantBody: map[string]any{
				"status": "ready",
				"checks": map[string]any{"database": "ok"},
			},
		},
		{
			name:       "database unavailable",
			pingErr:    errors.New("connection refused"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody: map[string]any{
				"status": "not_ready",
				"checks": map[string]any{"database": "unavailable"},
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pinger := &fakePinger{err: tt.pingErr}
			router := testRouter(pinger)
			rec := doRequest(t, router, http.MethodGet, "/readyz", nil)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if pinger.calls != 1 {
				t.Errorf("Ping calls = %d, want 1", pinger.calls)
			}
			if tt.pingErr != nil && strings.Contains(rec.Body.String(), tt.pingErr.Error()) {
				t.Errorf("response leaked internal error: %s", rec.Body.String())
			}
			if ct := rec.Header().Get("Cache-Control"); ct != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", ct)
			}
			body := decodeBody[map[string]any](t, rec)
			gotJSON, _ := json.Marshal(body)
			wantJSON, _ := json.Marshal(tt.wantBody)
			if string(gotJSON) != string(wantJSON) {
				t.Errorf("body = %s, want %s", gotJSON, wantJSON)
			}
		})
	}
}

func TestErrorEnvelopes(t *testing.T) {
	t.Parallel()

	router := testRouter(&fakePinger{})

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantCode   string
	}{
		{name: "unknown top-level route", method: http.MethodGet, target: "/nope", wantStatus: http.StatusNotFound, wantCode: httpx.CodeNotFound},
		{name: "unknown v1 route", method: http.MethodGet, target: "/api/v1/nope", wantStatus: http.StatusNotFound, wantCode: httpx.CodeNotFound},
		{name: "wrong method", method: http.MethodPost, target: "/healthz", wantStatus: http.StatusMethodNotAllowed, wantCode: httpx.CodeMethodNotAllowed},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := doRequest(t, router, tt.method, tt.target, nil)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			env := decodeBody[httpx.ErrorEnvelope](t, rec)
			if env.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", env.Error.Code, tt.wantCode)
			}
			if env.Error.Message == "" {
				t.Error("error message is empty")
			}
			if env.Error.RequestID == "" || env.Error.RequestID != rec.Header().Get("X-Request-ID") {
				t.Errorf("request_id = %q, header = %q", env.Error.RequestID, rec.Header().Get("X-Request-ID"))
			}
			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	t.Parallel()

	router := testRouter(&fakePinger{})

	t.Run("allowed preflight", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodOptions, "/api/v1/anything", map[string]string{
			"Origin":                         "http://localhost:3000",
			"Access-Control-Request-Method":  "POST",
			"Access-Control-Request-Headers": "content-type,x-csrf-token",
		})
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204; body=%s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
			t.Errorf("Access-Control-Allow-Origin = %q", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Errorf("Access-Control-Allow-Credentials = %q", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "X-CSRF-Token") {
			t.Errorf("Access-Control-Allow-Headers = %q, want X-CSRF-Token", got)
		}
	})

	t.Run("disallowed preflight", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodOptions, "/api/v1/anything", map[string]string{
			"Origin":                        "https://evil.example",
			"Access-Control-Request-Method": "POST",
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body=%s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
		}
		env := decodeBody[httpx.ErrorEnvelope](t, rec)
		if env.Error.Code != httpx.CodeForbidden {
			t.Errorf("code = %q, want %q", env.Error.Code, httpx.CodeForbidden)
		}
	})

	t.Run("allowed simple request", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, "/healthz", map[string]string{
			"Origin": "http://localhost:3000",
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
			t.Errorf("Access-Control-Allow-Origin = %q", got)
		}
	})

	t.Run("disallowed simple request has no allow-origin", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, "/healthz", map[string]string{
			"Origin": "https://evil.example",
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
		}
	})
}
