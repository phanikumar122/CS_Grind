package email

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestResendClientSendSuccess(t *testing.T) {
	t.Parallel()

	var gotAuth, gotIdem, gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotIdem = r.Header.Get("Idempotency-Key")
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_123"}`))
	}))
	defer srv.Close()

	client := NewResendClient("re_test_key", srv.URL+"/", srv.Client())
	id, err := client.Send(context.Background(), Message{
		From: "CS Grind <reminders@example.com>", To: "user@example.com",
		Subject: "Day 73", HTML: "<p>hi</p>", Text: "hi", IdempotencyKey: "key-1",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if id != "msg_123" {
		t.Fatalf("id = %q, want msg_123", id)
	}
	if gotPath != "/emails" {
		t.Errorf("path = %q, want /emails", gotPath)
	}
	if gotAuth != "Bearer re_test_key" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotIdem != "key-1" {
		t.Errorf("Idempotency-Key = %q", gotIdem)
	}
	if gotBody["from"] != "CS Grind <reminders@example.com>" || gotBody["subject"] != "Day 73" || gotBody["html"] != "<p>hi</p>" || gotBody["text"] != "hi" {
		t.Errorf("body = %#v", gotBody)
	}
	to, ok := gotBody["to"].([]any)
	if !ok || len(to) != 1 || to[0] != "user@example.com" {
		t.Errorf("to = %#v", gotBody["to"])
	}
}

func TestResendClientSuccessWithUnreadableBodyIsStillSuccess(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()
	id, err := NewResendClient("key", srv.URL, srv.Client()).Send(context.Background(), Message{To: "u@example.com", From: "f@example.com"})
	if err != nil || id != "" {
		t.Fatalf("Send() = %q, %v; want empty id and nil error", id, err)
	}
}

func TestResendClientErrorClassification(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		body       string
		retryAfter string
		wantRetry  bool
		wantDelay  time.Duration
		wantMsg    string
	}{
		{name: "validation error", status: 422, body: `{"message":"Invalid from address"}`, wantRetry: false, wantMsg: "Invalid from address"},
		{name: "rate limited", status: 429, body: `{"message":"Too many requests"}`, retryAfter: "3", wantRetry: true, wantDelay: 3 * time.Second, wantMsg: "Too many requests"},
		{name: "server error", status: 503, body: `oops`, wantRetry: true, wantMsg: "HTTP 503"},
		{name: "unauthorized", status: 401, body: `{"message":"API key is invalid"}`, wantRetry: false, wantMsg: "API key is invalid"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.retryAfter != "" {
					w.Header().Set("Retry-After", tt.retryAfter)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			_, err := NewResendClient("secret-key", srv.URL, srv.Client()).Send(context.Background(), Message{To: "u@example.com", From: "f@example.com"})
			if err == nil {
				t.Fatal("Send() error = nil, want error")
			}
			var sendErr *SendError
			if !errors.As(err, &sendErr) {
				t.Fatalf("error type = %T (%v), want *SendError", err, err)
			}
			if sendErr.StatusCode != tt.status || sendErr.Retryable != tt.wantRetry {
				t.Errorf("SendError = %+v, want status=%d retryable=%v", sendErr, tt.status, tt.wantRetry)
			}
			if sendErr.RetryAfter != tt.wantDelay {
				t.Errorf("RetryAfter = %v, want %v", sendErr.RetryAfter, tt.wantDelay)
			}
			if !strings.Contains(sendErr.Message, tt.wantMsg) {
				t.Errorf("Message = %q, want substring %q", sendErr.Message, tt.wantMsg)
			}
			if strings.Contains(err.Error(), "secret-key") {
				t.Errorf("error leaked API key: %v", err)
			}
			if got := IsRetryable(err); got != tt.wantRetry {
				t.Errorf("IsRetryable = %v, want %v", got, tt.wantRetry)
			}
			if got := RetryAfter(err); got != tt.wantDelay {
				t.Errorf("RetryAfter() = %v, want %v", got, tt.wantDelay)
			}
		})
	}
}

func TestResendClientNetworkErrorIsRetryable(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close()

	_, err := NewResendClient("key", url, &http.Client{Timeout: time.Second}).Send(context.Background(), Message{To: "u@example.com", From: "f@example.com"})
	if err == nil {
		t.Fatal("Send() error = nil, want network error")
	}
	var sendErr *SendError
	if !errors.As(err, &sendErr) || !sendErr.Retryable {
		t.Fatalf("error = %v (%T), want retryable *SendError", err, err)
	}
	if IsRetryable(errors.New("unknown transport failure")) != true {
		t.Error("unknown errors should be treated as retryable")
	}
}

func TestResendClientRequiresKeyAndRecipient(t *testing.T) {
	t.Parallel()
	if _, err := NewResendClient("", "http://example.invalid", nil).Send(context.Background(), Message{To: "u@example.com"}); err == nil {
		t.Error("missing API key accepted")
	}
	if _, err := NewResendClient("key", "http://example.invalid", nil).Send(context.Background(), Message{}); err == nil {
		t.Error("missing recipient accepted")
	}
}
