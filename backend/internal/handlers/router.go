// Package handlers builds the HTTP router and exposes handlers.
package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/middleware"
	"csgrind/backend/internal/ratelimit"
	"csgrind/backend/internal/services"
)

// Deps are the dependencies required to build the HTTP router.
type Deps struct {
	Review            *services.ReviewService
	OAuth             *services.OAuthService
	AppBaseURL        string
	Logger            *slog.Logger
	Health            *services.HealthService
	Auth              *services.AuthService
	Progress          *services.ProgressService
	Whiteboards       *services.WhiteboardService
	Reminders         *services.ReminderService
	AllowedOrigins    []string
	TrustedProxyCIDRs []string
	CookieSecure      bool
	SessionTTL        time.Duration
}

// NewRouter builds the API router with global and route-specific middleware.
func NewRouter(deps Deps) http.Handler {
	if deps.Health == nil || deps.Auth == nil || deps.Progress == nil || deps.Whiteboards == nil || deps.Reminders == nil {
		panic("handlers: all services are required")
	}
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	if deps.SessionTTL <= 0 {
		deps.SessionTTL = 720 * time.Hour
	}

	if deps.AppBaseURL == "" {
		deps.AppBaseURL = "http://localhost:3000"
	}
	if deps.OAuth == nil {
		deps.OAuth = services.NewOAuthService(nil, deps.Auth, nil)
	}
	deps.Logger = logger
	oauthHandler := newOAuthHandler(deps)
	health := NewHealthHandler(deps.Health, logger)
	authHandler := NewAuthHandler(deps.Auth, logger, deps.CookieSecure, deps.SessionTTL, deps.TrustedProxyCIDRs)
	progressHandler := NewProgressHandler(deps.Progress, logger)
	whiteboardHandler := NewWhiteboardHandler(deps.Whiteboards, logger)
	reminderHandler := NewReminderHandler(deps.Reminders, logger)

	r := chi.NewRouter()
	r.Use(
		middleware.RequestID,
		middleware.RequestLogger(logger),
		middleware.Recoverer(logger),
		middleware.SecurityHeaders,
		middleware.CORS(deps.AllowedOrigins),
	)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, "Resource not found.", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, http.StatusMethodNotAllowed, httpx.CodeMethodNotAllowed,
			"Method not allowed for this resource.", nil)
	})

	r.Get("/healthz", health.Live)
	r.Get("/readyz", health.Ready)

	apiLimiter := ratelimit.New(300, time.Minute)

	r.Route("/api/v1", func(r chi.Router) {
		// Broad per-IP limit; stricter auth and completion limits live below.
		r.Use(middleware.RateLimit(apiLimiter, deps.TrustedProxyCIDRs))
		r.Use(middleware.RequireOrigin(deps.AllowedOrigins))
		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, "Resource not found.", nil)
		})
		r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
			httpx.WriteError(w, r, http.StatusMethodNotAllowed, httpx.CodeMethodNotAllowed,
				"Method not allowed for this resource.", nil)
		})

		// Public endpoints.
		r.Get("/public/landing", progressHandler.Landing)
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)
		r.Get("/auth/email-status", authHandler.AccountEmailStatus)
		r.Post("/auth/forgot-password", authHandler.AccountAction)
		r.Post("/auth/reset-password", authHandler.AccountAction)
		r.Post("/auth/verify-email", authHandler.AccountAction)
		r.Get("/auth/providers", oauthHandler.Providers)
		r.Post("/auth/oauth/{provider}/start", oauthHandler.Start)
		r.Get("/auth/oauth/{provider}/callback", oauthHandler.Callback)

		// Authenticated endpoints (session cookie + CSRF on unsafe methods).
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(logger, deps.Auth))
			r.Use(middleware.RequireCSRF)

			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/resend-verification", authHandler.ResendVerification)
			r.Get("/auth/connections", oauthHandler.Connections)
			r.Post("/auth/oauth/{provider}/link", oauthHandler.Link)
			r.Post("/auth/logout", authHandler.Logout)
			r.Patch("/users/me", authHandler.UpdateProfile)
			r.Put("/users/me/password", authHandler.ChangePassword)

			r.Get("/dashboard/today", progressHandler.Today)
			r.Put("/completions/{dayNumber}", progressHandler.SetCompletion)
			r.Get("/progress", progressHandler.Progress)
			r.Get("/roadmap", progressHandler.Roadmap)
			if deps.Review != nil {
				review := &reviewHandler{svc: deps.Review, logger: logger}
				r.Get("/review", review.Get)
				r.Put("/review/catchup", review.SetCatchup)
				r.Put("/review/reflection", review.SaveReflection)
			}

			r.Get("/reminders/preferences", reminderHandler.GetPreference)
			r.Put("/reminders/preferences", reminderHandler.SetPreference)

			r.Get("/whiteboards", whiteboardHandler.List)
			r.Get("/whiteboards/options", whiteboardHandler.Options)
			r.Post("/whiteboards", whiteboardHandler.Create)
			r.Get("/whiteboards/{id}", whiteboardHandler.Get)
			r.Put("/whiteboards/{id}", whiteboardHandler.Update)
			r.Delete("/whiteboards/{id}", whiteboardHandler.Delete)
		})
	})

	return r
}
