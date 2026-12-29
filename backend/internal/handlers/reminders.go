package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/services"
)

type reminderPreferenceDTO struct {
	Enabled   bool       `json:"enabled"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type reminderPreferenceRequest struct {
	Enabled *bool `json:"enabled"`
}

// ReminderHandler exposes reminder preference endpoints.
type ReminderHandler struct {
	svc    *services.ReminderService
	logger *slog.Logger
}

// NewReminderHandler creates a ReminderHandler.
func NewReminderHandler(svc *services.ReminderService, logger *slog.Logger) *ReminderHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &ReminderHandler{svc: svc, logger: logger}
}

func toReminderPreferenceDTO(p models.ReminderPreference) reminderPreferenceDTO {
	return reminderPreferenceDTO{Enabled: p.Enabled, UpdatedAt: p.UpdatedAt}
}

// GetPreference returns whether daily reminders are enabled.
func (h *ReminderHandler) GetPreference(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	pref, err := h.svc.Preference(r.Context(), principal.User.ID)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toReminderPreferenceDTO(pref))
}

// SetPreference enables or disables daily reminders.
func (h *ReminderHandler) SetPreference(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	req, err := httpx.DecodeJSON[reminderPreferenceRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	if req.Enabled == nil {
		httpx.WriteServiceError(h.logger, w, r, apperr.Validation(map[string]string{"enabled": "enabled is required"}))
		return
	}
	pref, err := h.svc.SetPreference(r.Context(), principal.User.ID, *req.Enabled)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toReminderPreferenceDTO(pref))
}
