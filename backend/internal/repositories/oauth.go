package repositories

import (
	"context"
	"csgrind/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"time"
)

type OAuthFlow struct {
	StateHash, BrowserHash       []byte
	Provider, Verifier, NextPath string
	LinkUserID, LinkSessionID    *uuid.UUID
	ExpiresAt                    time.Time
}

func (r *AuthRepository) CreateOAuthUser(ctx context.Context, email, name string) (uuid.UUID, error) {
	return r.q.CreateOAuthUser(ctx, sqlc.CreateOAuthUserParams{Email: email, DisplayName: name})
}
func (r *AuthRepository) OAuthUserID(ctx context.Context, provider, subject string) (uuid.UUID, error) {
	return r.q.GetOAuthAccountUser(ctx, sqlc.GetOAuthAccountUserParams{Provider: provider, Subject: subject})
}
func (r *AuthRepository) OAuthProviders(ctx context.Context, userID uuid.UUID) ([]string, error) {
	return r.q.ListOAuthProvidersByUser(ctx, userID)
}
func (r *AuthRepository) LinkOAuth(ctx context.Context, provider, subject string, userID uuid.UUID) error {
	return r.q.LinkOAuthAccount(ctx, sqlc.LinkOAuthAccountParams{Provider: provider, Subject: subject, UserID: userID})
}
func (r *AuthRepository) CreateOAuthFlow(ctx context.Context, f OAuthFlow) error {
	if err := r.q.DeleteExpiredOAuthFlows(ctx); err != nil {
		return err
	}
	return r.q.CreateOAuthFlow(ctx, sqlc.CreateOAuthFlowParams{StateHash: f.StateHash, BrowserHash: f.BrowserHash, Provider: f.Provider, Verifier: f.Verifier, NextPath: f.NextPath, LinkUserID: f.LinkUserID, LinkSessionID: f.LinkSessionID, ExpiresAt: timestampParam(f.ExpiresAt)})
}
func (r *AuthRepository) ConsumeOAuthFlow(ctx context.Context, stateHash, browserHash []byte, provider string) (OAuthFlow, error) {
	row, err := r.q.ConsumeOAuthFlow(ctx, sqlc.ConsumeOAuthFlowParams{StateHash: stateHash, BrowserHash: browserHash, Provider: provider})
	if err != nil {
		return OAuthFlow{}, err
	}
	return OAuthFlow{Provider: row.Provider, Verifier: row.Verifier, NextPath: row.NextPath, LinkUserID: row.LinkUserID, LinkSessionID: row.LinkSessionID, ExpiresAt: row.ExpiresAt.Time}, nil
}
