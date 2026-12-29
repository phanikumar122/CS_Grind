package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func responseErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var env httpx.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}
	return env.Error.Code
}

func TestRequireOrigin(t *testing.T) {
	t.Parallel()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := RequireOrigin([]string{"http://localhost:3000"})(okHandler)

	tests := []struct {
		name       string
		method     string
		origin     string
		referer    string
		wantStatus int
		wantCode   string
	}{
		{"safe GET without origin", http.MethodGet, "", "", http.StatusNoContent, ""},
		{"POST allowed origin", http.MethodPost, "http://localhost:3000", "", http.StatusNoContent, ""},
		{"POST disallowed origin", http.MethodPost, "https://evil.example", "", http.StatusForbidden, apperr.CodeOriginNotAllowed},
		{"POST missing origin", http.MethodPost, "", "", http.StatusForbidden, apperr.CodeOriginNotAllowed},
		{"POST allowed referer fallback", http.MethodPost, "", "http://localhost:3000/login?next=/x", http.StatusNoContent, ""},
		{"POST evil referer", http.MethodPost, "", "https://evil.example/page", http.StatusForbidden, apperr.CodeOriginNotAllowed},
		{"DELETE missing origin", http.MethodDelete, "", "", http.StatusForbidden, apperr.CodeOriginNotAllowed},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.method, "/api/v1/test", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.referer != "" {
				req.Header.Set("Referer", tt.referer)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCode != "" && responseErrorCode(t, rec) != tt.wantCode {
				t.Fatalf("code = %q, want %q", responseErrorCode(t, rec), tt.wantCode)
			}
		})
	}
}

func TestRequireCSRF(t *testing.T) {
	t.Parallel()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := RequestID(RequireCSRF(okHandler))

	tests := []struct {
		name       string
		method     string
		cookie     string
		header     string
		wantStatus int
		wantCode   string
	}{
		{"safe GET needs no token", http.MethodGet, "", "", http.StatusNoContent, ""},
		{"POST valid token", http.MethodPost, "token-abc", "token-abc", http.StatusNoContent, ""},
		{"POST missing header", http.MethodPost, "token-abc", "", http.StatusForbidden, apperr.CodeCSRFFailed},
		{"POST missing cookie", http.MethodPost, "", "token-abc", http.StatusForbidden, apperr.CodeCSRFFailed},
		{"POST mismatched", http.MethodPost, "token-abc", "token-xyz", http.StatusForbidden, apperr.CodeCSRFFailed},
		{"DELETE valid", http.MethodDelete, "token-abc", "token-abc", http.StatusNoContent, ""},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.method, "/api/v1/test", nil)
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: tt.cookie})
			}
			if tt.header != "" {
				req.Header.Set(auth.CSRFHeaderName, tt.header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCode != "" && responseErrorCode(t, rec) != tt.wantCode {
				t.Fatalf("code = %q, want %q", responseErrorCode(t, rec), tt.wantCode)
			}
		})
	}
}

type fakeAuthenticator struct {
	principal auth.Principal
	err       error
	calls     int
}

func (f *fakeAuthenticator) Authenticate(_ context.Context, token string) (auth.Principal, error) {
	f.calls++
	if f.err != nil {
		return auth.Principal{}, f.err
	}
	if token != "valid-token" {
		return auth.Principal{}, apperr.Unauthorized("nope")
	}
	return f.principal, nil
}

func TestRequireAuthAndAdmin(t *testing.T) {
	t.Parallel()

	user := auth.Principal{User: models.User{Email: "u@example.com", Role: models.RoleUser}}
	admin := auth.Principal{User: models.User{Email: "a@example.com", Role: models.RoleAdmin}}

	tests := []struct {
		name       string
		auth       *fakeAuthenticator
		cookie     string
		requireAdm bool
		wantStatus int
		wantCode   string
	}{
		{"missing cookie", &fakeAuthenticator{principal: user}, "", false, http.StatusUnauthorized, apperr.CodeUnauthorized},
		{"invalid token", &fakeAuthenticator{principal: user}, "bad", false, http.StatusUnauthorized, apperr.CodeUnauthorized},
		{"valid user", &fakeAuthenticator{principal: user}, "valid-token", false, http.StatusNoContent, ""},
		{"user denied admin", &fakeAuthenticator{principal: user}, "valid-token", true, http.StatusForbidden, apperr.CodeForbidden},
		{"admin allowed", &fakeAuthenticator{principal: admin}, "valid-token", true, http.StatusNoContent, ""},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, ok := auth.PrincipalFromContext(r.Context()); !ok {
					t.Error("principal missing from context")
				}
				w.WriteHeader(http.StatusNoContent)
			})
			if tt.requireAdm {
				h = RequireAdmin(discardLogger())(h)
			}
			h = RequireAuth(discardLogger(), tt.auth)(h)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCode != "" && responseErrorCode(t, rec) != tt.wantCode {
				t.Fatalf("code = %q, want %q", responseErrorCode(t, rec), tt.wantCode)
			}
		})
	}

	// Unexpected authenticator errors become a 500 without leaking details.
	h := RequireAuth(discardLogger(), &fakeAuthenticator{err: errors.New("db exploded")})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "valid-token"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError || responseErrorCode(t, rec) != httpx.CodeInternalError {
		t.Fatalf("unexpected error response: %d %s", rec.Code, rec.Body.String())
	}
}
