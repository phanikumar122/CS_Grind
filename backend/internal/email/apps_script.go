package email

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

const (
	defaultAppsScriptSenderName = "CS Grind Year"
	maxAppsScriptRedirects      = 3
)

// AppsScriptClient delivers email through a Google Apps Script Web App deployed
// over HTTPS (port 443), avoiding blocked outbound SMTP ports.
type AppsScriptClient struct {
	webhookURL string
	secret     string
	client     *http.Client
}

// NewAppsScriptClient creates an AppsScriptClient. httpClient may be nil.
func NewAppsScriptClient(webhookURL, secret string, httpClient *http.Client) *AppsScriptClient {
	webhookURL = strings.TrimSpace(webhookURL)
	secret = strings.TrimSpace(secret)

	var baseTransport http.RoundTripper
	timeout := 20 * time.Second
	var allowedHosts map[string]bool
	if httpClient != nil {
		baseTransport = httpClient.Transport
		if httpClient.Timeout > 0 {
			timeout = httpClient.Timeout
		}
		// Allow redirects back to the caller's test server host:port when a custom client is supplied.
		if parsed, err := url.Parse(webhookURL); err == nil && parsed.Host != "" {
			allowedHosts = map[string]bool{
				strings.ToLower(parsed.Host): true,
			}
		}
	}

	client := &http.Client{
		Timeout:   timeout,
		Transport: baseTransport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxAppsScriptRedirects {
				return errors.New("too many redirects from apps script relay")
			}
			host := strings.ToLower(req.URL.Hostname())
			if req.URL.Scheme == "https" && (host == "script.google.com" || host == "script.googleusercontent.com") {
				return nil
			}
			if allowedHosts != nil && allowedHosts[strings.ToLower(req.URL.Host)] {
				return nil
			}
			return errors.New("disallowed redirect target from apps script relay")
		},
	}

	return &AppsScriptClient{
		webhookURL: webhookURL,
		secret:     secret,
		client:     client,
	}
}

type appsScriptRequest struct {
	Secret         string `json:"secret"`
	To             string `json:"to"`
	Name           string `json:"name"`
	Subject        string `json:"subject"`
	Text           string `json:"text"`
	HTML           string `json:"html"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type appsScriptResponse struct {
	OK        bool   `json:"ok"`
	ID        string `json:"id"`
	Error     string `json:"error"`
	Retryable *bool  `json:"retryable"`
}

// Send posts the email payload to the Apps Script Web App.
// Neither the webhook URL nor the shared secret is leaked in errors.
func (c *AppsScriptClient) Send(ctx context.Context, msg Message) (string, error) {
	if c.webhookURL == "" || c.secret == "" {
		return "", errors.New("apps script email relay is not configured")
	}
	if strings.TrimSpace(msg.To) == "" {
		return "", errors.New("recipient is required")
	}
	if err := rejectHeaderInjection(msg.From, msg.To, msg.Subject, msg.IdempotencyKey); err != nil {
		return "", &SendError{Retryable: false, Message: err.Error()}
	}

	toAddr, err := mail.ParseAddress(strings.TrimSpace(msg.To))
	if err != nil {
		return "", &SendError{Retryable: false, Message: "invalid recipient address"}
	}
	senderName := defaultAppsScriptSenderName
	if fromRaw := strings.TrimSpace(msg.From); fromRaw != "" {
		if fromAddr, err := mail.ParseAddress(fromRaw); err == nil && strings.TrimSpace(fromAddr.Name) != "" {
			senderName = strings.TrimSpace(fromAddr.Name)
		} else if !strings.Contains(fromRaw, "@") {
			senderName = fromRaw
		}
	}

	body, err := json.Marshal(appsScriptRequest{
		Secret:         c.secret,
		To:             toAddr.Address,
		Name:           senderName,
		Subject:        msg.Subject,
		Text:           msg.Text,
		HTML:           msg.HTML,
		IdempotencyKey: msg.IdempotencyKey,
	})
	if err != nil {
		return "", fmt.Errorf("encode apps script request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(body))
	if err != nil {
		return "", &SendError{Retryable: false, Message: "invalid apps script webhook URL"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cs-grind-year-relay/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", &SendError{Retryable: true, Message: truncate(c.scrub(err.Error()))}
	}
	defer func() { _ = resp.Body.Close() }()

	data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &SendError{
			StatusCode: resp.StatusCode,
			Retryable:  resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
			Message:    fmt.Sprintf("HTTP %d from apps script relay", resp.StatusCode),
		}
	}
	if readErr != nil {
		return "", &SendError{Retryable: true, Message: "failed reading apps script relay response"}
	}

	var parsed appsScriptResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", &SendError{
			StatusCode: resp.StatusCode,
			Retryable:  false,
			Message:    "apps script returned non-JSON response (verify Web App access is set to Anyone)",
		}
	}
	if !parsed.OK {
		retryable := false
		if parsed.Retryable != nil {
			retryable = *parsed.Retryable
		}
		errMsg := strings.TrimSpace(parsed.Error)
		if errMsg == "" {
			errMsg = "apps script relay rejected send"
		}
		return "", &SendError{
			StatusCode: resp.StatusCode,
			Retryable:  retryable,
			Message:    truncate(c.scrub(errMsg)),
		}
	}
	return strings.TrimSpace(parsed.ID), nil
}

func (c *AppsScriptClient) scrub(s string) string {
	if c.secret != "" {
		s = strings.ReplaceAll(s, c.secret, "[redacted]")
	}
	if c.webhookURL != "" {
		s = strings.ReplaceAll(s, c.webhookURL, "[redacted-url]")
	}
	return s
}
