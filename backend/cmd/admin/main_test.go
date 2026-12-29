package main

import (
	"bytes"
	"strings"
	"testing"

	"csgrind/backend/internal/auth"
	"csgrind/backend/internal/testutil"
)

func TestCreateAdminCLI(t *testing.T) {
	testDB := testutil.NewMigratedDB(t)
	t.Setenv("DATABASE_URL", testDB.DSN)
	const password = "correct-horse-battery-staple"

	var out, errOut bytes.Buffer
	err := run([]string{"create-admin", "--email", "Root@Example.com", "--name", "Root"}, strings.NewReader(password+"\n"+password+"\n"), &out, &errOut)
	if err != nil {
		t.Fatalf("run() error = %v (stderr=%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "created admin: root@example.com") {
		t.Fatalf("unexpected output: %q", out.String())
	}
	if strings.Contains(out.String(), password) || strings.Contains(errOut.String(), password) {
		t.Fatal("CLI output leaked the password")
	}

	var role, displayName, hash, email string
	if err := testDB.Pool.QueryRow(t.Context(),
		`SELECT email, role::text, display_name, password_hash FROM users WHERE email = 'root@example.com'`).
		Scan(&email, &role, &displayName, &hash); err != nil {
		t.Fatalf("query admin: %v", err)
	}
	if role != "ADMIN" || displayName != "Root" {
		t.Fatalf("admin row = role %q name %q", role, displayName)
	}
	ok, err := auth.VerifyPassword(password, hash)
	if err != nil || !ok {
		t.Fatalf("stored admin password did not verify: ok=%v err=%v", ok, err)
	}

	// Duplicate email fails.
	err = run([]string{"create-admin", "--email", "root@example.com"}, strings.NewReader(password+"\n"+password+"\n"), &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate admin error = %v", err)
	}

	// Mismatched confirmation and short password fail.
	err = run([]string{"create-admin", "--email", "other@example.com"}, strings.NewReader(password+"\nnot-the-same-password\n"), &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "do not match") {
		t.Fatalf("mismatch error = %v", err)
	}
	err = run([]string{"create-admin", "--email", "short@example.com"}, strings.NewReader("short\nshort\n"), &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "at least 12") {
		t.Fatalf("short password error = %v", err)
	}
}
