package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"csgrind/backend/internal/apperr"
	"csgrind/backend/internal/models"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/testutil"
)

const testPassword = "correct-horse-battery-staple"

func requireAppError(t *testing.T, err error, status int, code string) *apperr.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want status %d code %s", status, code)
	}
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error type = %T (%v), want *apperr.Error", err, err)
	}
	if appErr.Status != status || appErr.Code != code {
		t.Fatalf("error = (%d, %s, %q), want (%d, %s)", appErr.Status, appErr.Code, appErr.Message, status, code)
	}
	return appErr
}

func validationFields(t *testing.T, err error) map[string]any {
	t.Helper()
	appErr := requireAppError(t, err, 422, apperr.CodeValidation)
	details, ok := appErr.Details.(map[string]any)
	if !ok {
		t.Fatalf("validation details type = %T", appErr.Details)
	}
	fields, ok := details["fields"].(map[string]string)
	if !ok {
		t.Fatalf("validation fields = %#v", details["fields"])
	}
	out := make(map[string]any, len(fields))
	for k, v := range fields {
		out[k] = v
	}
	return out
}

func TestAuthRegisterLoginLogoutLifecycle(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	svc := NewAuthService(store, 24*time.Hour)
	now := time.Date(2027, 3, 14, 9, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	sess, err := svc.Register(ctx, RegisterInput{
		DisplayName:      "  Asha  ",
		Email:            " Asha@Example.COM ",
		Password:         testPassword,
		RemindersEnabled: true,
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if sess.User.Email != "asha@example.com" || sess.User.DisplayName != "Asha" || sess.User.Role != models.RoleUser {
		t.Fatalf("unexpected user: %+v", sess.User)
	}
	if sess.Token == "" || sess.CSRFToken == "" || sess.Token == sess.CSRFToken {
		t.Fatal("register did not return distinct token and CSRF token")
	}
	if !sess.ExpiresAt.Equal(now.Add(24 * time.Hour)) {
		t.Fatalf("expires_at = %v, want %v", sess.ExpiresAt, now.Add(24*time.Hour))
	}

	principal, err := svc.Authenticate(ctx, sess.Token)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if principal.User.ID != sess.User.ID || principal.SessionID == uuid.Nil {
		t.Fatalf("unexpected principal: %+v", principal)
	}

	pref, err := NewReminderService(store).Preference(ctx, sess.User.ID)
	if err != nil || !pref.Enabled {
		t.Fatalf("reminder preference = %v, %v; want enabled", pref, err)
	}

	// Duplicate email (case-insensitive) is rejected.
	_, err = svc.Register(ctx, RegisterInput{DisplayName: "Other", Email: "ASHA@example.com", Password: testPassword})
	requireAppError(t, err, 409, apperr.CodeEmailInUse)

	// Validation surfaces every invalid field.
	_, err = svc.Register(ctx, RegisterInput{DisplayName: " ", Email: "not-an-email", Password: "short"})
	fields := validationFields(t, err)
	for _, field := range []string{"display_name", "email", "password"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("validation missing field %q: %v", field, fields)
		}
	}

	// Logout revokes the session immediately.
	if err := svc.Logout(ctx, principal.SessionID); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	_, err = svc.Authenticate(ctx, sess.Token)
	requireAppError(t, err, 401, apperr.CodeUnauthorized)

	// Login: generic failure for wrong password and unknown email.
	_, err = svc.Login(ctx, LoginInput{Email: "asha@example.com", Password: "wrong-password-123"})
	requireAppError(t, err, 401, apperr.CodeInvalidCredentials)
	_, err = svc.Login(ctx, LoginInput{Email: "nobody@example.com", Password: testPassword})
	requireAppError(t, err, 401, apperr.CodeInvalidCredentials)

	login, err := svc.Login(ctx, LoginInput{Email: " ASHA@example.com ", Password: testPassword})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if login.User.ID != sess.User.ID || login.Token == sess.Token {
		t.Fatal("login did not create a fresh session for the same user")
	}
	if _, err := svc.Authenticate(ctx, login.Token); err != nil {
		t.Fatalf("Authenticate(login token) error = %v", err)
	}

	// Expired sessions are rejected.
	now = now.Add(24 * time.Hour)
	_, err = svc.Authenticate(ctx, login.Token)
	requireAppError(t, err, 401, apperr.CodeUnauthorized)
	now = now.Add(-24 * time.Hour)

	// Deactivated users cannot log in or use existing sessions.
	if _, err := testDB.Pool.Exec(ctx, `UPDATE users SET is_active = false WHERE id = $1`, sess.User.ID); err != nil {
		t.Fatalf("deactivate user: %v", err)
	}
	_, err = svc.Login(ctx, LoginInput{Email: "asha@example.com", Password: testPassword})
	requireAppError(t, err, 401, apperr.CodeInvalidCredentials)
	_, err = svc.Authenticate(ctx, login.Token)
	requireAppError(t, err, 401, apperr.CodeUnauthorized)
}

func TestAuthProfileAndPasswordChange(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	svc := NewAuthService(store, 24*time.Hour)

	sess1, err := svc.Register(ctx, RegisterInput{DisplayName: "Asha", Email: "asha@example.com", Password: testPassword})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, err := svc.Login(ctx, LoginInput{Email: "asha@example.com", Password: testPassword}); err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	sess2, err := svc.Login(ctx, LoginInput{Email: "asha@example.com", Password: testPassword})
	if err != nil {
		t.Fatalf("second Login() error = %v", err)
	}
	principal1, err := svc.Authenticate(ctx, sess1.Token)
	if err != nil {
		t.Fatalf("Authenticate(session 1): %v", err)
	}

	updated, err := svc.UpdateProfile(ctx, sess1.User.ID, "  Asha Rao  ")
	if err != nil || updated.DisplayName != "Asha Rao" {
		t.Fatalf("UpdateProfile() = %+v, %v", updated, err)
	}
	_, err = svc.UpdateProfile(ctx, sess1.User.ID, "  ")
	requireAppError(t, err, 422, apperr.CodeValidation)

	// Wrong current password is a validation failure and changes nothing.
	err = svc.ChangePassword(ctx, principal1, "not-the-current-password", "a-brand-new-passphrase")
	fields := validationFields(t, err)
	if _, ok := fields["current_password"]; !ok {
		t.Fatalf("missing current_password field: %v", fields)
	}

	if err := svc.ChangePassword(ctx, principal1, testPassword, "a-brand-new-passphrase"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}

	// Current session survives; all other sessions are revoked.
	if _, err := svc.Authenticate(ctx, sess1.Token); err != nil {
		t.Fatalf("current session was revoked: %v", err)
	}
	_, err = svc.Authenticate(ctx, sess2.Token)
	requireAppError(t, err, 401, apperr.CodeUnauthorized)

	// Old password no longer works; new one does.
	_, err = svc.Login(ctx, LoginInput{Email: "asha@example.com", Password: testPassword})
	requireAppError(t, err, 401, apperr.CodeInvalidCredentials)
	if _, err := svc.Login(ctx, LoginInput{Email: "asha@example.com", Password: "a-brand-new-passphrase"}); err != nil {
		t.Fatalf("login with new password: %v", err)
	}

	// New password policy is enforced.
	err = svc.ChangePassword(ctx, principal1, "a-brand-new-passphrase", "short")
	fields = validationFields(t, err)
	if _, ok := fields["new_password"]; !ok {
		t.Fatalf("missing new_password field: %v", fields)
	}
}

func TestAdminServiceCreateAdmin(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	ctx := context.Background()
	store := repositories.New(testDB.Pool)
	svc := NewAdminService(store)

	admin, err := svc.CreateAdmin(ctx, "  Root  ", "Root@Example.com", testPassword)
	if err != nil {
		t.Fatalf("CreateAdmin() error = %v", err)
	}
	if admin.Email != "root@example.com" || admin.DisplayName != "Root" || admin.Role != models.RoleAdmin {
		t.Fatalf("unexpected admin: %+v", admin)
	}

	_, err = svc.CreateAdmin(ctx, "Root Two", "root@example.com", testPassword)
	requireAppError(t, err, 409, apperr.CodeEmailInUse)

	_, err = svc.CreateAdmin(ctx, "Root", "bad-email", "short")
	fields := validationFields(t, err)
	for _, field := range []string{"email", "password"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("validation missing %q: %v", field, fields)
		}
	}

	// Admin credentials work through the normal login path.
	authSvc := NewAuthService(store, time.Hour)
	session, err := authSvc.Login(ctx, LoginInput{Email: "root@example.com", Password: testPassword})
	if err != nil {
		t.Fatalf("admin login error = %v", err)
	}
	if session.User.Role != models.RoleAdmin {
		t.Fatalf("login role = %q, want ADMIN", session.User.Role)
	}
}
