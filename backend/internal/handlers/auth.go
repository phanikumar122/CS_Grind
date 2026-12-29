package handlers

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/ratelimit"
	"csgrind/backend/internal/services"
)

type userDTO struct {
	EmailVerified bool        `json:"email_verified"`
	ID            string      `json:"id"`
	Email         string      `json:"email"`
	DisplayName   string      `json:"display_name"`
	Role          models.Role `json:"role"`
	CreatedAt     time.Time   `json:"created_at"`
}

func toUserDTO(u models.User) userDTO {
	return userDTO{
		EmailVerified: u.EmailVerifiedAt != nil,
		ID:            u.ID.String(),
		Email:         u.Email,
		DisplayName:   u.DisplayName,
		Role:          u.Role,
		CreatedAt:     u.CreatedAt,
	}
}

type authResponse struct {
	User userDTO `json:"user"`
}

type registerRequest struct {
	DisplayName      string `json:"display_name"`
	Email            string `json:"email"`
	Password         string `json:"password"`
	RemindersEnabled bool   `json:"reminders_enabled"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type updateProfileRequest struct {
	DisplayName string `json:"display_name"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// AuthHandler exposes registration, login, logout, and account endpoints.
type AuthHandler struct {
	svc               *services.AuthService
	logger            *slog.Logger
	cookieSecure      bool
	sessionTTL        time.Duration
	trustedProxyCIDRs []string

	loginIPEmailLimiter *ratelimit.Limiter
	loginIPLimiter      *ratelimit.Limiter
	registerIPLimiter   *ratelimit.Limiter
	passwordLimiter     *ratelimit.Limiter
	actionLimiter       *ratelimit.Limiter
}

// NewAuthHandler creates an AuthHandler with its rate limiters.
func NewAuthHandler(svc *services.AuthService, logger *slog.Logger, cookieSecure bool, sessionTTL time.Duration, trustedProxyCIDRs []string) *AuthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &AuthHandler{
		svc:               svc,
		logger:            logger,
		cookieSecure:      cookieSecure,
		sessionTTL:        sessionTTL,
		trustedProxyCIDRs: trustedProxyCIDRs,
		// Login: 10 attempts / 15 min per IP+email, 30 / 15 min per IP.
		loginIPEmailLimiter: ratelimit.New(10, 15*time.Minute),
		loginIPLimiter:      ratelimit.New(30, 15*time.Minute),
		// Registration: 5 / hour per IP.
		registerIPLimiter: ratelimit.New(5, time.Hour),
		// Password change: 5 / 15 min per user.
		passwordLimiter: ratelimit.New(5, 15*time.Minute),
		actionLimiter:   ratelimit.New(10, 15*time.Minute),
	}
}

func (h *AuthHandler) clientIP(r *http.Request) string {
	return httpx.ClientIP(r, h.trustedProxyCIDRs)
}

// Register creates an account and starts a session.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if !h.registerIPLimiter.Allow(h.clientIP(r)) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many registration attempts. Try again later."))
		return
	}
	req, err := httpx.DecodeJSON[registerRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	sess, err := h.svc.Register(r.Context(), services.RegisterInput{
		DisplayName:      req.DisplayName,
		Email:            req.Email,
		Password:         req.Password,
		RemindersEnabled: req.RemindersEnabled,
	})
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	if err := h.svc.SendVerification(r.Context(), sess.User.ID); err != nil {
		h.logger.Warn("registration verification email could not be sent")
	}
	setAuthCookies(w, sess, h.cookieSecure, h.sessionTTL)
	httpx.WriteJSON(w, http.StatusCreated, authResponse{User: toUserDTO(sess.User)})
}

// Login verifies credentials and starts a session.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ip := h.clientIP(r)
	if !h.loginIPLimiter.Allow(ip) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many login attempts. Try again later."))
		return
	}
	req, err := httpx.DecodeJSON[loginRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	if !h.loginIPEmailLimiter.Allow(ip + "|" + strings.ToLower(strings.TrimSpace(req.Email))) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many login attempts. Try again later."))
		return
	}
	sess, err := h.svc.Login(r.Context(), services.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	setAuthCookies(w, sess, h.cookieSecure, h.sessionTTL)
	httpx.WriteJSON(w, http.StatusOK, authResponse{User: toUserDTO(sess.User)})
}

// Logout revokes the current session and clears cookies.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	if err := h.svc.Logout(r.Context(), principal.SessionID); err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	clearAuthCookies(w, h.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the authenticated user.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, authResponse{User: toUserDTO(principal.User)})
}

// UpdateProfile changes the display name.
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	req, err := httpx.DecodeJSON[updateProfileRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	user, err := h.svc.UpdateProfile(r.Context(), principal.User.ID, req.DisplayName)
	if err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, authResponse{User: toUserDTO(user)})
}

// ChangePassword verifies the current password and stores a new one.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteServiceError(h.logger, w, r, apperr.Unauthorized("Sign in to continue."))
		return
	}
	if !h.passwordLimiter.Allow(principal.User.ID.String()) {
		httpx.WriteServiceError(h.logger, w, r, apperr.RateLimited("Too many password change attempts. Try again later."))
		return
	}
	req, err := httpx.DecodeJSON[changePasswordRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, apperr.CodeBadRequest, "Invalid request body.", nil)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), principal, req.CurrentPassword, req.NewPassword); err != nil {
		httpx.WriteServiceError(h.logger, w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
