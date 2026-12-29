package email

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultResendBaseURL is the Resend API base URL.
	DefaultResendBaseURL = "https://api.resend.com"
	maxResponseBytes     = 64 << 10
	maxErrorChars        = 400
)

// ResendClient sends email through the Resend REST API.
type ResendClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewResendClient creates a Resend client. baseURL and httpClient may be empty/nil.
func NewResendClient(apiKey, baseURL string, httpClient *http.Client) *ResendClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultResendBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &ResendClient{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  httpClient,
	}
}

type resendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text"`
}

type resendResponse struct {
	ID string `json:"id"`
}

type resendErrorResponse struct {
	Message string `json:"message"`
	Name    string `json:"name"`
}

// Send delivers a message. The API key is never included in errors or logs.
func (c *ResendClient) Send(ctx context.Context, msg Message) (string, error) {
	if c.apiKey == "" {
		return "", errors.New("resend API key is not configured")
	}
	if strings.TrimSpace(msg.To) == "" {
		return "", errors.New("recipient is required")
	}

	body, err := json.Marshal(resendRequest{
		From:    msg.From,
		To:      []string{msg.To},
		Subject: msg.Subject,
		HTML:    msg.HTML,
		Text:    msg.Text,
	})
	if err != nil {
		return "", fmt.Errorf("encode resend request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/emails", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cs-grind-year-worker/1.0")
	if msg.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", msg.IdempotencyKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", &SendError{Retryable: true, Message: truncate(err.Error())}
	}
	defer func() { _ = resp.Body.Close() }()

	data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// The provider accepted the email. A malformed success body must not
		// trigger a resend, so the message ID is best-effort.
		var parsed resendResponse
		if readErr == nil && json.Unmarshal(data, &parsed) == nil {
			return parsed.ID, nil
		}
		return "", nil
	}

	message := extractErrorMessage(data, resp.StatusCode)
	return "", &SendError{
		StatusCode: resp.StatusCode,
		Retryable:  resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		Message:    message,
	}
}

func extractErrorMessage(data []byte, status int) string {
	var parsed resendErrorResponse
	if json.Unmarshal(data, &parsed) == nil && strings.TrimSpace(parsed.Message) != "" {
		return truncate(fmt.Sprintf("HTTP %d: %s", status, parsed.Message))
	}
	return fmt.Sprintf("HTTP %d", status)
}

func parseRetryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(raw); err == nil {
		if seconds < 0 {
			return 0
		}
		if seconds > 300 {
			seconds = 300
		}
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(raw); err == nil {
		d := time.Until(when)
		if d < 0 {
			return 0
		}
		if d > 5*time.Minute {
			return 5 * time.Minute
		}
		return d
	}
	return 0
}

func truncate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxErrorChars {
		return s
	}
	return s[:maxErrorChars] + "…"
}
