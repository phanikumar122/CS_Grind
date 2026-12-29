// Package httpx contains HTTP helpers shared by handlers and middleware.
package httpx

import (
	"context"

	"github.com/google/uuid"
)

type requestIDContextKey struct{}

// NewRequestID returns a new opaque request identifier.
func NewRequestID() string {
	return uuid.NewString()
}

// WithRequestID attaches a request ID to a context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDContextKey{}, requestID)
}

// RequestIDFromContext returns the request ID, or an empty string when absent.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDContextKey{}).(string)
	return id
}
