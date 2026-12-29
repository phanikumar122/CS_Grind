// Package apperr defines application errors that carry a stable API code and
// HTTP status. Services return these errors; handlers map them to responses.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Error is a safe, client-facing application error with an optional cause.
type Error struct {
	Status  int
	Code    string
	Message string
	Details any
	Cause   error
}

func (e *Error) Error() string {
	msg := e.Code + ": " + e.Message
	if e.Details != nil {
		msg += fmt.Sprintf(": %v", e.Details)
	}
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Cause }

// Common machine-readable codes.
const (
	CodeValidation         = "VALIDATION_ERROR"
	CodeBadRequest         = "BAD_REQUEST"
	CodeUnauthorized       = "UNAUTHORIZED"
	CodeInvalidCredentials = "INVALID_CREDENTIALS"
	CodeEmailInUse         = "EMAIL_IN_USE"
	CodeForbidden          = "FORBIDDEN"
	CodeOriginNotAllowed   = "ORIGIN_NOT_ALLOWED"
	CodeCSRFFailed         = "CSRF_FAILED"
	CodeNotFound           = "NOT_FOUND"
	CodeRateLimited        = "RATE_LIMITED"
	CodeInternal           = "INTERNAL_ERROR"
	CodeConflict           = "CONFLICT"
	CodeCompletionClosed   = "COMPLETION_WINDOW_CLOSED"
	CodeWBVersionConflict  = "WHITEBOARD_VERSION_CONFLICT"
)

// New creates an Error.
func New(status int, code, message string, details any) *Error {
	return &Error{Status: status, Code: code, Message: message, Details: details}
}

// Validation returns a 422 error with per-field messages.
func Validation(fields map[string]string) *Error {
	return New(http.StatusUnprocessableEntity, CodeValidation, "Please correct the highlighted fields.", map[string]any{"fields": fields})
}

// BadRequest returns a 400 error.
func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, CodeBadRequest, message, nil)
}

// Unauthorized returns a 401 error.
func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, CodeUnauthorized, message, nil)
}

// InvalidCredentials is the generic login failure.
func InvalidCredentials() *Error {
	return New(http.StatusUnauthorized, CodeInvalidCredentials, "Invalid email or password.", nil)
}

// EmailInUse is returned when registration uses an existing email.
func EmailInUse() *Error {
	return New(http.StatusConflict, CodeEmailInUse, "An account with that email already exists.", nil)
}

// Forbidden returns a 403 error with a specific code.
func Forbidden(code, message string) *Error {
	return New(http.StatusForbidden, code, message, nil)
}

// NotFound returns a 404 error.
func NotFound(message string) *Error {
	return New(http.StatusNotFound, CodeNotFound, message, nil)
}

// Conflict returns a 409 error with a specific code.
func Conflict(code, message string, details any) *Error {
	return New(http.StatusConflict, code, message, details)
}

// RateLimited returns a 429 error.
func RateLimited(message string) *Error {
	return New(http.StatusTooManyRequests, CodeRateLimited, message, nil)
}

// Internal wraps an unexpected error without exposing it to the client.
func Internal(cause error) *Error {
	return &Error{
		Status:  http.StatusInternalServerError,
		Code:    CodeInternal,
		Message: "An unexpected error occurred.",
		Cause:   cause,
	}
}

// As extracts an *Error from err.
func As(err error) (*Error, bool) {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
