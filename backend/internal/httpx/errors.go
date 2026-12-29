package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"csgrind/backend/internal/apperr"
)

// WriteServiceError maps application errors to the standard error envelope.
// Unexpected errors are logged with the request ID and returned as a generic 500.
func WriteServiceError(logger *slog.Logger, w http.ResponseWriter, r *http.Request, err error) {
	if logger == nil {
		logger = slog.Default()
	}

	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		if appErr.Status >= http.StatusInternalServerError {
			logger.ErrorContext(r.Context(), "request failed",
				"request_id", RequestIDFromContext(r.Context()),
				"code", appErr.Code,
				"error", err,
			)
		}
		WriteError(w, r, appErr.Status, appErr.Code, appErr.Message, appErr.Details)
		return
	}

	logger.ErrorContext(r.Context(), "unhandled request error",
		"request_id", RequestIDFromContext(r.Context()),
		"error", err,
	)
	WriteError(w, r, http.StatusInternalServerError, CodeInternalError, "An unexpected error occurred.", nil)
}
