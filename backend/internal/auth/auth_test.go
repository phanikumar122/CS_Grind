package auth

import (
	"strings"
	"testing"
)

func TestPasswordHashAndVerify(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Fatalf("unexpected PHC prefix: %q", hash)
	}
	if strings.Contains(hash, "correct horse") {
		t.Fatal("hash contains the plaintext password")
	}

	ok, err := VerifyPassword("correct horse battery staple", hash)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword(correct) = %v, %v; want true, nil", ok, err)
	}
	ok, err = VerifyPassword("wrong password entirely", hash)
	if err != nil || ok {
		t.Fatalf("VerifyPassword(wrong) = %v, %v; want false, nil", ok, err)
	}

	second, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("second HashPassword() error = %v", err)
	}
	if second == hash {
		t.Fatal("two hashes of the same password are identical; salt is not random")
	}
}

func TestVerifyPasswordRejectsMalformedHashes(t *testing.T) {
	t.Parallel()

	tests := []string{
		"",
		"plaintext",
		"$argon2i$v=19$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0c2FsdA$aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"$argon2id$v=18$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0c2FsdA$aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"$argon2id$v=19$m=999999999,t=3,p=2$c2FsdHNhbHRzYWx0c2FsdA$aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"$argon2id$v=19$m=65536,t=3,p=2$!!!$aaaa",
		"$argon2id$v=19$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0c2FsdA$",
		"$argon2id$v=19$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0c2FsdA$!!!!",
	}
	for _, encoded := range tests {
		if _, err := VerifyPassword("whatever password", encoded); err == nil {
			t.Errorf("VerifyPassword(%q) error = nil, want error", encoded)
		}
	}
}

func TestVerifyDummyPassword(t *testing.T) {
	t.Parallel()
	// Must not panic and must not report a match for arbitrary input.
	VerifyDummyPassword("anything at all")
}

func TestValidatePassword(t *testing.T) {
	t.Parallel()

	if err := ValidatePassword("short"); err == nil {
		t.Error("short password accepted")
	}
	if err := ValidatePassword("12345678901"); err == nil {
		t.Error("11-character password accepted")
	}
	if err := ValidatePassword("123456789012"); err != nil {
		t.Errorf("12-character password rejected: %v", err)
	}
	if err := ValidatePassword(strings.Repeat("a", 129)); err == nil {
		t.Error("129-character password accepted")
	}
	if err := ValidatePassword("            "); err == nil {
		t.Error("whitespace-only password accepted")
	}
	if err := ValidatePassword("pass word with spaces"); err != nil {
		t.Errorf("passphrase with spaces rejected: %v", err)
	}
}

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"  Person@Example.COM ":  "person@example.com",
		"a.b+tag@sub.example.in": "a.b+tag@sub.example.in",
	}
	for in, want := range valid {
		got, err := NormalizeEmail(in)
		if err != nil {
			t.Errorf("NormalizeEmail(%q) error = %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizeEmail(%q) = %q, want %q", in, got, want)
		}
	}

	invalid := []string{"", "plain", "a@b", "a@b.", "a@.b", "a@b..com", "a b@c.com", "a@b c.com", "@example.com", "a@", strings.Repeat("a", 250) + "@b.com"}
	for _, in := range invalid {
		if _, err := NormalizeEmail(in); err == nil {
			t.Errorf("NormalizeEmail(%q) error = nil, want error", in)
		}
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	t.Parallel()

	got, err := NormalizeDisplayName("  Phani  ")
	if err != nil || got != "Phani" {
		t.Fatalf("NormalizeDisplayName = %q, %v", got, err)
	}
	for _, in := range []string{"", "   ", "bad\x00name", strings.Repeat("a", 101)} {
		if _, err := NormalizeDisplayName(in); err == nil {
			t.Errorf("NormalizeDisplayName(%q) error = nil, want error", in)
		}
	}
}

func TestTokens(t *testing.T) {
	t.Parallel()

	t1, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken() error = %v", err)
	}
	t2, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken() error = %v", err)
	}
	if len(t1) != 43 {
		t.Errorf("token length = %d, want 43", len(t1))
	}
	if t1 == t2 {
		t.Error("two tokens are identical")
	}
	h := HashToken(t1)
	if len(h) != 32 {
		t.Errorf("hash length = %d, want 32", len(h))
	}
	if !TokensEqual(t1, t1) {
		t.Error("TokensEqual(token, token) = false")
	}
	if TokensEqual(t1, t2) || TokensEqual("", "") || TokensEqual(t1, "") {
		t.Error("TokensEqual accepted different/empty tokens")
	}
}
