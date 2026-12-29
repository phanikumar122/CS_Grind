package handlers

import (
	"net/http"
	"net/url"
	"time"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/httpx"
	"csgrind/backend/internal/ratelimit"
	"csgrind/backend/internal/services"
	"github.com/go-chi/chi/v5"
)

const oauthCookieName = "csg_oauth"
const oauthCookiePath = "/api/v1/auth/oauth/"

type oauthStartRequest struct {
	Next string `json:"next"`
}

type OAuthHandler struct {
	svc     *services.OAuthService
	auth    *services.AuthService
	deps    Deps
	limiter *ratelimit.Limiter
}

func newOAuthHandler(deps Deps) *OAuthHandler {
	return &OAuthHandler{svc: deps.OAuth, auth: deps.Auth, deps: deps, limiter: ratelimit.New(20, 15*time.Minute)}
}
func (h *OAuthHandler) Providers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"google": h.svc.Enabled("google"), "github": h.svc.Enabled("github")})
}
func (h *OAuthHandler) Start(w http.ResponseWriter, r *http.Request) { h.start(w, r, false) }
func (h *OAuthHandler) Link(w http.ResponseWriter, r *http.Request)  { h.start(w, r, true) }
func (h *OAuthHandler) start(w http.ResponseWriter, r *http.Request, link bool) {
	if !h.limiter.Allow(httpx.ClientIP(r, h.deps.TrustedProxyCIDRs)) {
		httpx.WriteServiceError(h.deps.Logger, w, r, apperr.RateLimited("Too many sign-in attempts. Please try again later."))
		return
	}
	var principal *auth.Principal
	if link {
		p, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			httpx.WriteServiceError(h.deps.Logger, w, r, apperr.Unauthorized("Sign in to connect an account."))
			return
		}
		principal = &p
	}
	req, err := httpx.DecodeJSON[oauthStartRequest](w, r, httpx.DefaultMaxBodyBytes)
	if err != nil {
		httpx.WriteServiceError(h.deps.Logger, w, r, apperr.BadRequest("Invalid sign-in request."))
		return
	}
	authorizationURL, browserToken, err := h.svc.Start(r.Context(), chi.URLParam(r, "provider"), req.Next, principal)
	if err != nil {
		httpx.WriteServiceError(h.deps.Logger, w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: oauthCookieName, Value: browserToken, Path: oauthCookiePath, MaxAge: int(services.OAuthFlowTTL.Seconds()), Expires: time.Now().Add(services.OAuthFlowTTL), HttpOnly: true, Secure: h.deps.CookieSecure, SameSite: http.SameSiteLaxMode})
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"authorization_url": authorizationURL})
}
func (h *OAuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	cookie, err := r.Cookie(oauthCookieName)
	if err != nil {
		h.fail(w, r, "/login", "expired", "")
		return
	}
	flow, err := h.svc.Consume(r.Context(), chi.URLParam(r, "provider"), r.URL.Query().Get("state"), cookie.Value)
	if err != nil {
		h.fail(w, r, "/login", "expired", "")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: oauthCookieName, Path: oauthCookiePath, MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: true, Secure: h.deps.CookieSecure, SameSite: http.SameSiteLaxMode})
	failurePath := "/login"
	if flow.LinkUserID != nil {
		failurePath = "/settings"
	}
	if r.URL.Query().Get("error") != "" {
		h.fail(w, r, failurePath, "cancelled", flow.NextPath)
		return
	}
	var principal *auth.Principal
	if flow.LinkUserID != nil {
		if sessionCookie, e := r.Cookie(auth.SessionCookieName); e == nil {
			if p, e := h.auth.Authenticate(r.Context(), sessionCookie.Value); e == nil {
				principal = &p
			}
		}
	}
	session, err := h.svc.Finish(r.Context(), flow, r.URL.Query().Get("code"), principal)
	if err != nil {
		code := "failed"
		if appErr, ok := apperr.As(err); ok {
			switch appErr.Code {
			case "OAUTH_EMAIL_UNVERIFIED":
				code = "email_unverified"
			case "OAUTH_LINK_REQUIRED":
				code = "link_required"
			case "OAUTH_ACCOUNT_IN_USE":
				code = "account_in_use"
			case apperr.CodeUnauthorized:
				code = "session_expired"
			}
		}
		h.fail(w, r, failurePath, code, flow.NextPath)
		return
	}
	setAuthCookies(w, session, h.deps.CookieSecure, h.deps.SessionTTL)
	next := services.SafeOAuthNext(flow.NextPath)
	if flow.LinkUserID != nil {
		next = "/settings?oauth_connected=1"
	}
	http.Redirect(w, r, h.deps.AppBaseURL+next, http.StatusSeeOther)
}
func (h *OAuthHandler) fail(w http.ResponseWriter, r *http.Request, path, code, next string) {
	q := url.Values{"oauth_error": {code}}
	if path == "/login" && next != "" {
		q.Set("next", services.SafeOAuthNext(next))
	}
	http.Redirect(w, r, h.deps.AppBaseURL+path+"?"+q.Encode(), http.StatusSeeOther)
}
func (h *OAuthHandler) Connections(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	result, err := h.svc.Connections(r.Context(), principal.User)
	if err != nil {
		httpx.WriteServiceError(h.deps.Logger, w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, result)
}
