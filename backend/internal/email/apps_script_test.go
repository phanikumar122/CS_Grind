package email

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAppsScriptClientSendWithRedirect(t *testing.T) {
	t.Parallel()

	var gotPayload appsScriptRequest
	var sawEchoGet bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exec":
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
				t.Errorf("decode payload: %v", err)
			}
			http.Redirect(w, r, "/echo", http.StatusFound)
		case "/echo":
			sawEchoGet = r.Method == http.MethodGet
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"id":"gas-msg-1"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewAppsScriptClient(srv.URL+"/exec", "super-secret-token", srv.Client())
	id, err := client.Send(context.Background(), Message{
		From:           "CS Grind Year <me@gmail.com>",
		To:             "friend@example.com",
		Subject:        "Day 1",
		Text:           "Plain",
		HTML:           "<p>HTML</p>",
		IdempotencyKey: "idem-1",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if !sawEchoGet || id != "gas-msg-1" {
		t.Fatalf("sawEchoGet=%v id=%q", sawEchoGet, id)
	}
	if gotPayload.Secret != "super-secret-token" || gotPayload.To != "friend@example.com" || gotPayload.Name != "CS Grind Year" || gotPayload.IdempotencyKey != "idem-1" {
		t.Fatalf("unexpected payload: %+v", gotPayload)
	}
}

func TestAppsScriptClientErrorHandlingAndScrubbing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		status    int
		body      string
		wantRetry bool
		wantSub   string
	}{
		{name: "unauthorized json", status: 200, body: `{"ok":false,"error":"unauthorized super-secret-token","retryable":false}`, wantRetry: false, wantSub: "unauthorized"},
		{name: "transient json", status: 200, body: `{"ok":false,"error":"temporary failure","retryable":true}`, wantRetry: true, wantSub: "temporary failure"},
		{name: "html sign-in page", status: 200, body: `<!doctype html><html>Sign in</html>`, wantRetry: false, wantSub: "Anyone"},
		{name: "http 503", status: 503, body: `oops`, wantRetry: true, wantSub: "HTTP 503"},
		{name: "http 404", status: 404, body: `missing`, wantRetry: false, wantSub: "HTTP 404"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			_, err := NewAppsScriptClient(srv.URL+"/exec", "super-secret-token", srv.Client()).Send(context.Background(), Message{
				From: "CS Grind Year", To: "u@example.com", Subject: "Hi", Text: "hi",
			})
			if err == nil {
				t.Fatal("expected error")
			}
			var sendErr *SendError
			if !errors.As(err, &sendErr) {
				t.Fatalf("got %T (%v), want *SendError", err, err)
			}
			if sendErr.Retryable != tt.wantRetry {
				t.Errorf("Retryable = %v, want %v", sendErr.Retryable, tt.wantRetry)
			}
			if !strings.Contains(sendErr.Message, tt.wantSub) {
				t.Errorf("Message = %q, want substring %q", sendErr.Message, tt.wantSub)
			}
			if strings.Contains(err.Error(), "super-secret-token") || strings.Contains(err.Error(), srv.URL) {
				t.Errorf("error leaked secret or URL: %v", err)
			}
		})
	}
}

func TestAppsScriptClientBlocksDisallowedRedirect(t *testing.T) {
	t.Parallel()
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"id":"nope"}`))
	}))
	defer evil.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL+"/steal", http.StatusFound)
	}))
	defer srv.Close()

	_, err := NewAppsScriptClient(srv.URL+"/exec", "secret", srv.Client()).Send(context.Background(), Message{
		From: "CS Grind Year", To: "u@example.com", Subject: "Hi", Text: "hi",
	})
	if err == nil {
		t.Fatal("expected redirect rejection error")
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), srv.URL) {
		t.Fatalf("error leaked secret or URL: %v", err)
	}
}
