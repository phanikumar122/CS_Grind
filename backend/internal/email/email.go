// Package email contains the Resend client and reminder email templates.
package email

import (
	"context"
	"errors"
	"time"
)

// Message is a rendered transactional email.
type Message struct {
	From           string
	To             string
	Subject        string
	HTML           string
	Text           string
	IdempotencyKey string
}

// Sender delivers an email and returns the provider message ID.
type Sender interface {
	Send(ctx context.Context, msg Message) (providerMessageID string, err error)
}

// SendError classifies a delivery failure.
type SendError struct {
	StatusCode int
	Retryable  bool
	RetryAfter time.Duration
	Message    string
}

func (e *SendError) Error() string {
	if e.StatusCode > 0 {
		return "email provider error: " + e.Message
	}
	return "email delivery error: " + e.Message
}

// IsRetryable reports whether an error may succeed on retry. Unknown errors are
// treated as retryable so transient transport failures are not dropped.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var sendErr *SendError
	if errors.As(err, &sendErr) {
		return sendErr.Retryable
	}
	return true
}

// RetryAfter returns the provider-requested delay, if any.
func RetryAfter(err error) time.Duration {
	var sendErr *SendError
	if errors.As(err, &sendErr) {
		return sendErr.RetryAfter
	}
	return 0
}
