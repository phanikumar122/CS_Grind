package handlers

import (
	"log/slog"
	"net/http"

	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/services"
)

// HealthHandler exposes /healthz and /readyz.
type HealthHandler struct {
	health *services.HealthService
	logger *slog.Logger
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(health *services.HealthService, logger *slog.Logger) *HealthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &HealthHandler{health: health, logger: logger}
}

type liveResponse struct {
	Status string `json:"status"`
}

type readyResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// Live reports that the process is running. It does not touch dependencies.
func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, liveResponse{Status: "ok"})
}

// Ready reports whether the API can serve traffic (currently: database ping).
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	if err := h.health.Ready(r.Context()); err != nil {
		h.logger.ErrorContext(r.Context(), "readiness check failed",
			"request_id", httpx.RequestIDFromContext(r.Context()),
			"error", err,
		)
		httpx.WriteJSON(w, http.StatusServiceUnavailable, readyResponse{
			Status: "not_ready",
			Checks: map[string]string{"database": "unavailable"},
		})
		return
	}

	httpx.WriteJSON(w, http.StatusOK, readyResponse{
		Status: "ready",
		Checks: map[string]string{"database": "ok"},
	})
}
