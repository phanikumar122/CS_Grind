package middleware

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
)

// RequireOrigin rejects unsafe requests whose Origin (or Referer origin) is
// not in the allow-list. This complements SameSite cookies and blocks
// cross-site form/fetch requests before they reach handlers.
func RequireOrigin(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[strings.ToLower(strings.TrimSpace(strings.TrimRight(origin, "/")))] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isSafeMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}
			origin := requestOrigin(r)
			if origin == "" {
				httpx.WriteError(w, r, http.StatusForbidden, apperr.CodeOriginNotAllowed,
					"Origin is missing or not allowed.", nil)
				return
			}
			if _, ok := allowed[strings.ToLower(origin)]; !ok {
				httpx.WriteError(w, r, http.StatusForbidden, apperr.CodeOriginNotAllowed,
					"Origin is missing or not allowed.", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireCSRF enforces the double-submit token on unsafe methods: the
// non-HttpOnly csg_csrf cookie must equal the X-CSRF-Token header.
func RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(auth.CSRFCookieName)
		header := r.Header.Get(auth.CSRFHeaderName)
		if err != nil || cookie.Value == "" || header == "" ||
			subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
			httpx.WriteError(w, r, http.StatusForbidden, apperr.CodeCSRFFailed,
				"Security token is missing or invalid. Refresh the page and try again.", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

func requestOrigin(r *http.Request) string {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		return strings.TrimRight(origin, "/")
	}
	referer := strings.TrimSpace(r.Header.Get("Referer"))
	if referer == "" {
		return ""
	}
	u, err := url.Parse(referer)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
}
