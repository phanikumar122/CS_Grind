package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/db/sqlc"
)

func (r *AuthRepository) IssueAction(ctx context.Context, userID uuid.UUID, purpose string, hash []byte, now, expires time.Time) error {
	_, err := r.q.IssueAccountAction(ctx, sqlc.IssueAccountActionParams{UserID: userID, Purpose: purpose, TokenHash: hash, CreatedAt: timestampParam(now), ExpiresAt: timestampParam(expires)})
	return err
}
func (r *AuthRepository) ConsumeAction(ctx context.Context, purpose string, hash []byte, now time.Time) (uuid.UUID, error) {
	return r.q.ConsumeAccountAction(ctx, sqlc.ConsumeAccountActionParams{Purpose: purpose, TokenHash: hash, ExpiresAt: timestampParam(now)})
}
func (r *AuthRepository) DeleteActionHash(ctx context.Context, hash []byte) error {
	return r.q.DeleteAccountActionHash(ctx, hash)
}
func (r *AuthRepository) DeleteResetTokens(ctx context.Context, id uuid.UUID) error {
	return r.q.DeletePasswordResetTokens(ctx, id)
}
func (r *AuthRepository) VerifyEmail(ctx context.Context, id uuid.UUID) error {
	return r.q.VerifyUserEmail(ctx, id)
}
