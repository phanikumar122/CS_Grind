package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
)

// Authenticator resolves a session token to a principal.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (auth.Principal, error)
}

// RequireAuth rejects requests without a valid session cookie and attaches the
// authenticated principal to the request context.
func RequireAuth(logger *slog.Logger, authenticator Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(auth.SessionCookieName)
			if err != nil || cookie.Value == "" {
				httpx.WriteServiceError(logger, w, r, apperr.Unauthorized("Sign in to continue."))
				return
			}
			principal, err := authenticator.Authenticate(r.Context(), cookie.Value)
			if err != nil {
				httpx.WriteServiceError(logger, w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
		})
	}
}

// RequireAdmin rejects authenticated users who are not administrators.
func RequireAdmin(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := auth.PrincipalFromContext(r.Context())
			if !ok {
				httpx.WriteServiceError(logger, w, r, apperr.Unauthorized("Sign in to continue."))
				return
			}
			if principal.User.Role != "ADMIN" {
				httpx.WriteServiceError(logger, w, r, apperr.Forbidden(apperr.CodeForbidden, "You do not have permission to access this resource."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
