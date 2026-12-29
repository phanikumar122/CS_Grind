package handlers

import (
	"log/slog"
	"net/http"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/services"
)

type reviewHandler struct {
	svc    *services.ReviewService
	logger *slog.Logger
}

func (h *reviewHandler) Get(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	v, err := h.svc.View(r.Context(), p.User.ID, r.URL.Query().Get("week"))
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, 200, v)
}
func (h *reviewHandler) SetCatchup(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	req, err := httpx.DecodeJSON[struct {
		Date      string       `json:"date"`
		Track     models.Track `json:"track"`
		Completed *bool        `json:"completed"`
	}](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil || req.Completed == nil {
		httpx.WriteServiceError(h.logger, w, r, apperr.BadRequest("Date, track, and completed are required."))
		return
	}
	if err := h.svc.SetCatchup(r.Context(), p.User.ID, req.Date, req.Track, *req.Completed); err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.WriteHeader(204)
}
func (h *reviewHandler) SaveReflection(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	req, err := httpx.DecodeJSON[struct {
		Week       string `json:"week_start"`
		Reflection string `json:"reflection"`
	}](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, apperr.BadRequest("Invalid reflection."))
		return
	}
	if err := h.svc.SaveReflection(r.Context(), p.User.ID, req.Week, req.Reflection); err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.WriteHeader(204)
}
