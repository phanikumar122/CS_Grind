package auth

import (
	"context"

	"github.com/google/uuid"

	"csgrind/backend/internal/models"
)

// Cookie and header names used for session authentication and CSRF.
const (
	SessionCookieName = "csg_session"
	CSRFCookieName    = "csg_csrf"
	CSRFHeaderName    = "X-CSRF-Token"
)

// Principal is the authenticated user and session attached to a request.
type Principal struct {
	User      models.User
	SessionID uuid.UUID
}

type principalKey struct{}

// WithPrincipal attaches an authenticated principal to a context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFromContext returns the request principal, if present.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
