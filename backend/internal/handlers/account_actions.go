package handlers

import (
	"net/http"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/services"
)

func (h *AuthHandler) AccountEmailStatus(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, 200, map[string]bool{"available": h.svc.AccountEmailAvailable()})
}
func (h *AuthHandler) AccountAction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !h.actionLimiter.Allow(h.clientIP(r)) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many account requests. Please try again in 15 minutes."))
		return
	}
	req, err := httpx.DecodeJSON[struct {
		Email    string `json:"email"`
		Token    string `json:"token"`
		Password string `json:"password"`
	}](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, apperr.BadRequest("Invalid request body."))
		return
	}
	switch r.URL.Path {
	case "/api/v1/auth/forgot-password":
		err = h.svc.RequestPasswordReset(r.Context(), req.Email)
		if err != nil {
			h.logger.Warn("password reset request could not be completed")
		}
		err = services.SafeResetRequestError(err)
	case "/api/v1/auth/reset-password":
		err = h.svc.ResetPassword(r.Context(), req.Token, req.Password)
	case "/api/v1/auth/verify-email":
		err = h.svc.VerifyEmail(r.Context(), req.Token)
	}
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	if !h.passwordLimiter.Allow("verify:" + p.User.ID.String()) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many verification requests. Please try again in 15 minutes."))
		return
	}
	if err := h.svc.SendVerification(r.Context(), p.User.ID); err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
