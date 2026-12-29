package services

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"csgrind/backend/internal/email"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

type accountMailbox struct {
	messages []email.Message
	fail     bool
}

func (m *accountMailbox) Send(_ context.Context, msg email.Message) (string, error) {
	if m.fail {
		return "", errors.New("delivery failed")
	}
	m.messages = append(m.messages, msg)
	return "test-message", nil
}
func mailboxToken(t *testing.T, m *accountMailbox) string {
	t.Helper()
	if len(m.messages) == 0 {
		t.Fatal("no email delivered")
	}
	for _, line := range strings.Split(m.messages[len(m.messages)-1].Text, "\n") {
		if strings.HasPrefix(line, "https://") {
			u, err := url.Parse(line)
			if err != nil {
				t.Fatal(err)
			}
			q, _ := url.ParseQuery(u.Fragment)
			return q.Get("token")
		}
	}
	t.Fatal("no account action link in email")
	return ""
}
func TestAccountActionsLifecycle(t *testing.T) {
	d := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(d.Pool)
	box := &accountMailbox{}
	now := time.Now().UTC()
	s := NewAuthService(store, time.Hour, WithAccountEmail(box, "CS Grind <test@example.com>", "https://study.example.com"), WithAuthClock(func() time.Time { return now }))
	session, err := s.Register(ctx, RegisterInput{DisplayName: "Learner", Email: "learner@example.com", Password: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	if session.User.EmailVerifiedAt != nil {
		t.Fatal("new password account should not be verified")
	}
	if err := s.SendVerification(ctx, session.User.ID); err != nil {
		t.Fatal(err)
	}
	verify := mailboxToken(t, box)
	if len(verify) != 43 {
		t.Fatalf("unexpected token length: %d", len(verify))
	}
	var persisted []byte
	if err := d.Pool.QueryRow(ctx, `SELECT token_hash FROM account_action_tokens WHERE user_id=$1`, session.User.ID).Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	if string(persisted) == verify || len(persisted) != 32 {
		t.Fatal("token must be hashed")
	}
	if err := s.SendVerification(ctx, session.User.ID); err != nil {
		t.Fatal(err)
	}
	if len(box.messages) != 1 {
		t.Fatal("resend cooldown not enforced")
	}
	if err := s.ResetPassword(ctx, verify, "another-secure-passphrase"); err == nil {
		t.Fatal("verification token accepted as reset token")
	}
	if err := s.VerifyEmail(ctx, verify); err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyEmail(ctx, verify); err == nil {
		t.Fatal("verification token reused")
	}
	p, err := s.Authenticate(ctx, session.Token)
	if err != nil || p.User.EmailVerifiedAt == nil {
		t.Fatalf("verified state missing: %v", err)
	}
	if err := s.RequestPasswordReset(ctx, "missing@example.com"); err != nil {
		t.Fatal(err)
	}
	if len(box.messages) != 1 {
		t.Fatal("unknown user received email")
	}
	if err := s.RequestPasswordReset(ctx, "learner@example.com"); err != nil {
		t.Fatal(err)
	}
	reset := mailboxToken(t, box)
	if err := s.ResetPassword(ctx, reset, "short"); err == nil {
		t.Fatal("weak password accepted")
	}
	if err := s.ResetPassword(ctx, reset, "a-fresh-password-for-reset"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, session.Token); err == nil {
		t.Fatal("old session survived reset")
	}
	if err := s.ResetPassword(ctx, reset, "a-fresh-password-for-reset"); err == nil {
		t.Fatal("reset token reused")
	}
	if _, err := s.Login(ctx, LoginInput{Email: "learner@example.com", Password: testPassword}); err == nil {
		t.Fatal("old password accepted")
	}
	if _, err := s.Login(ctx, LoginInput{Email: "learner@example.com", Password: "a-fresh-password-for-reset"}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	if err := s.RequestPasswordReset(ctx, "learner@example.com"); err != nil {
		t.Fatal(err)
	}
	expired := mailboxToken(t, box)
	now = now.Add(time.Hour)
	if err := s.ResetPassword(ctx, expired, "another-safe-password"); err == nil {
		t.Fatal("expired reset token accepted")
	}
	// Changing a password invalidates outstanding reset links.
	if err := s.RequestPasswordReset(ctx, "learner@example.com"); err != nil {
		t.Fatal(err)
	}
	old := mailboxToken(t, box)
	login, err := s.Login(ctx, LoginInput{Email: "learner@example.com", Password: "a-fresh-password-for-reset"})
	if err != nil {
		t.Fatal(err)
	}
	principal, err := s.Authenticate(ctx, login.Token)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassword(ctx, principal, "a-fresh-password-for-reset", "changed-password-on-settings"); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetPassword(ctx, old, "attempt-with-outdated-link"); err == nil {
		t.Fatal("password change left reset token active")
	}
	// A failed delivery leaves no unusable token/cooldown behind.
	now = now.Add(2 * time.Minute)
	box.fail = true
	if err := s.RequestPasswordReset(ctx, "learner@example.com"); err == nil {
		t.Fatal("expected delivery failure")
	}
	var count int
	if err := d.Pool.QueryRow(ctx, `SELECT count(*) FROM account_action_tokens WHERE user_id=$1 AND purpose='reset'`, session.User.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed mail left token: %d %v", count, err)
	}
	box.fail = false
	if err := s.RequestPasswordReset(ctx, "learner@example.com"); err != nil {
		t.Fatal(err)
	}
	// Consumption is atomic even when two browsers submit at once.
	raceToken := mailboxToken(t, box)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- s.ResetPassword(ctx, raceToken, "concurrent-safe-password") }()
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent reset successes=%d", successes)
	}
}
func TestVerificationExpiryAndProviderOnlyReset(t *testing.T) {
	d := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(d.Pool)
	box := &accountMailbox{}
	now := time.Now()
	s := NewAuthService(store, time.Hour, WithAccountEmail(box, "test@example.com", "https://study.example.com"), WithAuthClock(func() time.Time { return now }))
	session, err := s.Register(ctx, RegisterInput{DisplayName: "Learner", Email: "expiry@example.com", Password: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SendVerification(ctx, session.User.ID); err != nil {
		t.Fatal(err)
	}
	token := mailboxToken(t, box)
	now = now.Add(24 * time.Hour)
	if err := s.VerifyEmail(ctx, token); err == nil {
		t.Fatal("expired verification accepted")
	}
	if _, err := d.Pool.Exec(ctx, `UPDATE users SET password_hash=NULL WHERE id=$1`, session.User.ID); err != nil {
		t.Fatal(err)
	}
	n := len(box.messages)
	if err := s.RequestPasswordReset(ctx, session.User.Email); err != nil {
		t.Fatal(err)
	}
	if len(box.messages) != n {
		t.Fatal("provider-only account got local reset link")
	}
}
