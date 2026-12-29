package services

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/oauthclient"
	"csgrind/backend/internal/repositories"
	"golang.org/x/oauth2"
)

const OAuthFlowTTL = 10 * time.Minute

type OAuthProvider interface {
	AuthorizationURL(state, verifier string) string
	Identity(ctx context.Context, code, verifier string) (oauthclient.Identity, error)
}
type OAuthService struct {
	store     *repositories.Store
	auth      *AuthService
	providers map[string]OAuthProvider
}

func NewOAuthService(store *repositories.Store, authService *AuthService, providers map[string]OAuthProvider) *OAuthService {
	return &OAuthService{store: store, auth: authService, providers: providers}
}
func (s *OAuthService) Enabled(provider string) bool { return s != nil && s.providers[provider] != nil }

// SafeOAuthNext only accepts application pages. A caller cannot redirect to an
// external origin, an API endpoint, or recursively back into authentication.
func SafeOAuthNext(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.ContainsAny(raw, "\\\r\n\t ") {
		return "/dashboard"
	}
	for _, path := range []string{"/dashboard", "/progress", "/roadmap", "/settings", "/whiteboards"} {
		if u.Path == path || strings.HasPrefix(u.Path, path+"/") {
			return u.String()
		}
	}
	return "/dashboard"
}

func (s *OAuthService) Start(ctx context.Context, provider, next string, principal *auth.Principal) (authorizationURL, browserToken string, err error) {
	if !s.Enabled(provider) {
		return "", "", apperr.New(503, "OAUTH_UNAVAILABLE", "This sign-in provider is not available yet. Use email and password for now.", nil)
	}
	state, err := auth.NewToken()
	if err != nil {
		return "", "", apperr.Internal(err)
	}
	browserToken, err = auth.NewToken()
	if err != nil {
		return "", "", apperr.Internal(err)
	}
	verifier := oauth2.GenerateVerifier()
	flow := repositories.OAuthFlow{StateHash: auth.HashToken(state), BrowserHash: auth.HashToken(browserToken), Provider: provider, Verifier: verifier, NextPath: SafeOAuthNext(next), ExpiresAt: time.Now().UTC().Add(OAuthFlowTTL)}
	if principal != nil {
		flow.LinkUserID = &principal.User.ID
		flow.LinkSessionID = &principal.SessionID
		flow.NextPath = "/settings"
	}
	if err := s.store.Auth().CreateOAuthFlow(ctx, flow); err != nil {
		return "", "", apperr.Internal(err)
	}
	return s.providers[provider].AuthorizationURL(state, verifier), browserToken, nil
}

func (s *OAuthService) Consume(ctx context.Context, provider, state, browserToken string) (repositories.OAuthFlow, error) {
	if !s.Enabled(provider) || len(state) != 43 || len(browserToken) != 43 {
		return repositories.OAuthFlow{}, apperr.BadRequest("Sign-in expired. Please start again.")
	}
	flow, err := s.store.Auth().ConsumeOAuthFlow(ctx, auth.HashToken(state), auth.HashToken(browserToken), provider)
	if err != nil {
		if repositories.IsNoRows(err) {
			return repositories.OAuthFlow{}, apperr.BadRequest("Sign-in expired. Please start again.")
		}
		return repositories.OAuthFlow{}, apperr.Internal(err)
	}
	return flow, nil
}

// Finish only trusts an identity returned by the configured provider. Existing
// accounts are looked up by provider subject, never silently linked by email.
func (s *OAuthService) Finish(ctx context.Context, flow repositories.OAuthFlow, code string, principal *auth.Principal) (AuthSession, error) {
	if !s.Enabled(flow.Provider) || code == "" || len(code) > 4096 {
		return AuthSession{}, apperr.BadRequest("Sign-in could not be completed.")
	}
	if flow.LinkUserID != nil && (principal == nil || principal.User.ID != *flow.LinkUserID || flow.LinkSessionID == nil || principal.SessionID != *flow.LinkSessionID) {
		return AuthSession{}, apperr.Unauthorized("Sign in again before connecting this account.")
	}
	identity, err := s.providers[flow.Provider].Identity(ctx, code, flow.Verifier)
	if err != nil {
		if errors.Is(err, oauthclient.ErrVerifiedEmail) {
			return AuthSession{}, apperr.New(422, "OAUTH_EMAIL_UNVERIFIED", "Verify an email address with this provider, then try again.", nil)
		}
		return AuthSession{}, apperr.New(502, "OAUTH_FAILED", "The provider could not complete sign-in. Please try again.", nil)
	}
	email, err := auth.NormalizeEmail(identity.Email)
	if err != nil || identity.Subject == "" || len(identity.Subject) > 255 {
		return AuthSession{}, apperr.New(422, "OAUTH_EMAIL_UNVERIFIED", "A verified email address is required.", nil)
	}
	name := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, identity.Name))
	if name == "" {
		name = "Grinder"
	}
	runes := []rune(name)
	if len(runes) > 100 {
		name = string(runes[:100])
	}
	token, err := auth.NewToken()
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	csrf, err := auth.NewToken()
	if err != nil {
		return AuthSession{}, apperr.Internal(err)
	}
	expires := s.auth.now().UTC().Add(s.auth.sessionTTL)
	var user models.User
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		userID, findErr := tx.Auth().OAuthUserID(ctx, flow.Provider, identity.Subject)
		exists := findErr == nil
		if findErr != nil && !repositories.IsNoRows(findErr) {
			return findErr
		}
		if flow.LinkUserID != nil {
			if exists && userID != *flow.LinkUserID {
				return apperr.Conflict("OAUTH_ACCOUNT_IN_USE", "This provider account is already connected to another account.", nil)
			}
			userID = *flow.LinkUserID
		} else if !exists {
			// A collision requires the owner to sign in using their existing method,
			// then explicitly connect this provider from Settings.
			_, lookupErr := tx.Auth().GetCredentialsByEmail(ctx, email)
			if lookupErr == nil {
				return apperr.Conflict("OAUTH_LINK_REQUIRED", "Sign in with your existing method, then connect this provider in Settings.", nil)
			}
			if !repositories.IsNoRows(lookupErr) {
				return lookupErr
			}
			var createErr error
			userID, createErr = tx.Auth().CreateOAuthUser(ctx, email, name)
			if createErr != nil {
				return createErr
			}
		}
		if !exists {
			if err := tx.Auth().LinkOAuth(ctx, flow.Provider, identity.Subject, userID); err != nil {
				return err
			}
		}
		// Provider email ownership applies only when it matches this account.
		if emailUser, err := tx.Auth().GetUserByID(ctx, userID); err != nil {
			return err
		} else if emailUser.Email == email {
			if err := tx.Auth().VerifyEmail(ctx, userID); err != nil {
				return err
			}
		}
		var userErr error
		user, userErr = tx.Auth().GetUserByID(ctx, userID)
		if userErr != nil {
			return userErr
		}
		if !user.IsActive {
			return apperr.Unauthorized("This account is unavailable.")
		}
		if _, err := tx.Auth().CreateSession(ctx, userID, auth.HashToken(token), expires); err != nil {
			return err
		}
		return tx.Auth().MarkLogin(ctx, userID)
	})
	if err != nil {
		if appErr, ok := apperr.As(err); ok {
			return AuthSession{}, appErr
		}
		if repositories.IsUniqueViolation(err) {
			return AuthSession{}, apperr.Conflict("OAUTH_LINK_REQUIRED", "Sign in with your existing method, then check Connected accounts in Settings.", nil)
		}
		return AuthSession{}, apperr.Internal(err)
	}
	return AuthSession{User: user, Token: token, CSRFToken: csrf, ExpiresAt: expires}, nil
}

type OAuthConnections struct {
	Providers   []string `json:"providers"`
	HasPassword bool     `json:"has_password"`
}

func (s *OAuthService) Connections(ctx context.Context, user models.User) (OAuthConnections, error) {
	if s == nil || s.store == nil {
		return OAuthConnections{}, apperr.New(503, "OAUTH_UNAVAILABLE", "Account connections are unavailable.", nil)
	}
	providers, err := s.store.Auth().OAuthProviders(ctx, user.ID)
	if err != nil {
		return OAuthConnections{}, apperr.Internal(err)
	}
	creds, err := s.store.Auth().GetCredentialsByEmail(ctx, user.Email)
	if err != nil {
		return OAuthConnections{}, apperr.Internal(err)
	}
	return OAuthConnections{Providers: providers, HasPassword: creds.PasswordHash != ""}, nil
}
