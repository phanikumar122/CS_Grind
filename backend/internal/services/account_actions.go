package services

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/email"
	"csgrind/backend/internal/repositories"
)

// WithAccountEmail configures transactional account mail. Tokens never appear in logs or API responses.
func WithAccountEmail(sender email.Sender, from, baseURL string) AuthOption {
	return func(s *AuthService) {
		s.sender = sender
		s.emailFrom = from
		s.baseURL = strings.TrimRight(baseURL, "/")
	}
}
func (s *AuthService) AccountEmailAvailable() bool {
	return s.sender != nil && s.emailFrom != "" && s.baseURL != ""
}
func (s *AuthService) RequestPasswordReset(ctx context.Context, rawEmail string) error {
	if !s.AccountEmailAvailable() {
		return apperr.New(http.StatusServiceUnavailable, "EMAIL_UNAVAILABLE", "Account email is not configured yet. Please try again later.", nil)
	}
	address, err := auth.NormalizeEmail(rawEmail)
	if err != nil {
		return apperr.Validation(map[string]string{"email": err.Error()})
	}
	user, err := s.store.Auth().GetCredentialsByEmail(ctx, address)
	if repositories.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return apperr.Internal(err)
	}
	// Provider-only accounts recover access with their existing provider.
	if !user.IsActive || user.PasswordHash == "" {
		return nil
	}
	return s.sendAccountAction(ctx, user.ID, user.Email, "reset")
}
func (s *AuthService) SendVerification(ctx context.Context, id uuid.UUID) error {
	user, err := s.store.Auth().GetUserByID(ctx, id)
	if err != nil {
		return apperr.Internal(err)
	}
	if user.EmailVerifiedAt != nil || !user.IsActive {
		return nil
	}
	if !s.AccountEmailAvailable() {
		return apperr.New(503, "EMAIL_UNAVAILABLE", "Account email is not configured yet. Please try again later.", nil)
	}
	return s.sendAccountAction(ctx, id, user.Email, "verify")
}
func (s *AuthService) sendAccountAction(ctx context.Context, id uuid.UUID, address, purpose string) error {
	token, err := auth.NewToken()
	if err != nil {
		return apperr.Internal(err)
	}
	now := s.now().UTC()
	ttl := time.Hour
	path := "/reset-password"
	subject := "Reset your CS Grind password"
	action := "Reset password"
	if purpose == "verify" {
		ttl = 24 * time.Hour
		path = "/verify-email"
		subject = "Verify your CS Grind email"
		action = "Verify email"
	}
	hash := auth.HashToken(token)
	err = s.store.Auth().IssueAction(ctx, id, purpose, hash, now, now.Add(ttl))
	if repositories.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return apperr.Internal(err)
	}
	// A fragment stays out of HTTP access logs and Referer headers.
	link := s.baseURL + path + "#token=" + token
	text := fmt.Sprintf("%s\n\n%s\n\nThis link expires in %s and works once. If you did not request this, ignore this email.", subject, link, ttl)
	_, err = s.sender.Send(ctx, email.Message{From: s.emailFrom, To: address, Subject: subject, Text: text, HTML: "<h1>" + html.EscapeString(subject) + "</h1><p><a href=\"" + html.EscapeString(link) + "\">" + action + "</a></p><p>This link expires in " + ttl.String() + " and works once. If you did not request this, ignore this email.</p>", IdempotencyKey: "account-" + token})
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_ = s.store.Auth().DeleteActionHash(cleanup, hash)
		// Do not expose provider responses, recipient addresses, or tokens.
		return apperr.New(503, "EMAIL_DELIVERY_FAILED", "We could not send the email. Please try again shortly.", nil)
	}
	return nil
}
func invalidAccountLink() error {
	return apperr.BadRequest("This link is invalid or has expired. Request a new email and try again.")
}
func (s *AuthService) ResetPassword(ctx context.Context, token, password string) error {
	if len(token) != 43 {
		return invalidAccountLink()
	}
	if err := auth.ValidatePassword(password); err != nil {
		return apperr.Validation(map[string]string{"password": err.Error()})
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return apperr.Internal(err)
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		id, err := tx.Auth().ConsumeAction(ctx, "reset", auth.HashToken(token), s.now().UTC())
		if err != nil {
			return err
		}
		if err = tx.Auth().UpdatePassword(ctx, id, hash); err != nil {
			return err
		}
		if err = tx.Auth().DeleteResetTokens(ctx, id); err != nil {
			return err
		}
		return tx.Auth().RevokeOtherSessions(ctx, id, uuid.Nil)
	})
	if repositories.IsNoRows(err) {
		return invalidAccountLink()
	}
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}
func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	if len(token) != 43 {
		return invalidAccountLink()
	}
	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		id, err := tx.Auth().ConsumeAction(ctx, "verify", auth.HashToken(token), s.now().UTC())
		if err != nil {
			return err
		}
		return tx.Auth().VerifyEmail(ctx, id)
	})
	if repositories.IsNoRows(err) {
		return invalidAccountLink()
	}
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// SafeResetRequestError hides delivery and account existence behind the same response.
func SafeResetRequestError(err error) error {
	var app *apperr.Error
	if errors.As(err, &app) && app.Code == "EMAIL_DELIVERY_FAILED" {
		return nil
	}
	return err
}
