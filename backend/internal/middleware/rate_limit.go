package middleware

import (
	"net/http"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/ratelimit"
)

// RateLimit applies a per-client-IP token bucket to every request that reaches
// it. It is used for the broad API limit, complementing stricter per-route
// limits inside handlers.
func RateLimit(limiter *ratelimit.Limiter, trustedProxyCIDRs []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow(httpx.ClientIP(r, trustedProxyCIDRs)) {
				w.Header().Set("Retry-After", "60")
				httpx.WriteError(w, r, http.StatusTooManyRequests, apperr.CodeRateLimited,
					"Too many requests. Please slow down and try again shortly.", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
