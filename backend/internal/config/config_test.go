package config

import (
	"log/slog"
	"reflect"
	"testing"
	"time"
)

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := values[key]
		return v, ok
	}
}

func baseEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL": "postgres://user:pass@localhost:5432/csgrind?sslmode=disable",
	}
}

func TestLoadFromDevelopmentDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFrom(lookupFrom(baseEnv()))
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.AppEnv != EnvDevelopment {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, EnvDevelopment)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.AppBaseURL != "http://localhost:3000" {
		t.Errorf("AppBaseURL = %q", cfg.AppBaseURL)
	}
	if !reflect.DeepEqual(cfg.AllowedOrigins, []string{"http://localhost:3000"}) {
		t.Errorf("AllowedOrigins = %v", cfg.AllowedOrigins)
	}
	if cfg.CookieSecure {
		t.Error("CookieSecure = true, want false")
	}
	if cfg.SessionTTL != 720*time.Hour {
		t.Errorf("SessionTTL = %v, want 720h", cfg.SessionTTL)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want info", cfg.LogLevel)
	}
}

func TestLoadFromNormalizesAndParses(t *testing.T) {
	t.Parallel()

	env := baseEnv()
	env["APP_ENV"] = " TEST "
	env["APP_BASE_URL"] = "http://LocalHost:3000/"
	env["ALLOWED_ORIGINS"] = "http://localhost:3000/, http://LOCALHOST:3000, https://app.example.com "
	env["COOKIE_SECURE"] = "1"
	env["SESSION_TTL_HOURS"] = "24"
	env["TRUSTED_PROXY_CIDRS"] = "127.0.0.1/32, 10.0.0.0/8"
	env["LOG_LEVEL"] = "DEBUG"

	cfg, err := LoadFrom(lookupFrom(env))
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.AppEnv != EnvTest {
		t.Errorf("AppEnv = %q, want test", cfg.AppEnv)
	}
	if cfg.AppBaseURL != "http://localhost:3000" {
		t.Errorf("AppBaseURL = %q", cfg.AppBaseURL)
	}
	wantOrigins := []string{"http://localhost:3000", "https://app.example.com"}
	if !reflect.DeepEqual(cfg.AllowedOrigins, wantOrigins) {
		t.Errorf("AllowedOrigins = %v, want %v", cfg.AllowedOrigins, wantOrigins)
	}
	if !cfg.CookieSecure {
		t.Error("CookieSecure = false, want true")
	}
	if cfg.SessionTTL != 24*time.Hour {
		t.Errorf("SessionTTL = %v, want 24h", cfg.SessionTTL)
	}
	if !reflect.DeepEqual(cfg.TrustedProxyCIDRs, []string{"127.0.0.1/32", "10.0.0.0/8"}) {
		t.Errorf("TrustedProxyCIDRs = %v", cfg.TrustedProxyCIDRs)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
	}
}

func TestLoadFromProductionRequiresSafeValues(t *testing.T) {
	t.Parallel()

	prod := map[string]string{
		"DATABASE_URL":    "postgres://user:pass@db:5432/csgrind",
		"APP_ENV":         "production",
		"APP_BASE_URL":    "https://grind.example.com",
		"ALLOWED_ORIGINS": "https://grind.example.com",
	}
	if _, err := LoadFrom(lookupFrom(prod)); err != nil {
		t.Fatalf("valid production config error = %v", err)
	}

	tests := []struct {
		name   string
		mutate func(map[string]string)
	}{
		{"missing base url explicit http is rejected", func(m map[string]string) { m["APP_BASE_URL"] = "http://grind.example.com" }},
		{"http origin rejected", func(m map[string]string) { m["ALLOWED_ORIGINS"] = "http://grind.example.com" }},
		{"missing allowed origins rejected", func(m map[string]string) { delete(m, "ALLOWED_ORIGINS") }},
		{"insecure cookie rejected", func(m map[string]string) { m["COOKIE_SECURE"] = "false" }},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := make(map[string]string, len(prod))
			for k, v := range prod {
				env[k] = v
			}
			tt.mutate(env)
			if _, err := LoadFrom(lookupFrom(env)); err == nil {
				t.Fatal("LoadFrom() error = nil, want error")
			}
		})
	}
}

func TestLoadFromRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  map[string]string
	}{
		{"missing database url", map[string]string{}},
		{"bad database scheme", map[string]string{"DATABASE_URL": "mysql://localhost/db"}},
		{"database without host", map[string]string{"DATABASE_URL": "postgres:///db"}},
		{"bad env", map[string]string{"DATABASE_URL": "postgres://localhost/db", "APP_ENV": "staging"}},
		{"bad log level", map[string]string{"DATABASE_URL": "postgres://localhost/db", "LOG_LEVEL": "verbose"}},
		{"bad cookie bool", map[string]string{"DATABASE_URL": "postgres://localhost/db", "COOKIE_SECURE": "yes"}},
		{"ttl zero", map[string]string{"DATABASE_URL": "postgres://localhost/db", "SESSION_TTL_HOURS": "0"}},
		{"ttl too large", map[string]string{"DATABASE_URL": "postgres://localhost/db", "SESSION_TTL_HOURS": "99999"}},
		{"ttl not a number", map[string]string{"DATABASE_URL": "postgres://localhost/db", "SESSION_TTL_HOURS": "soon"}},
		{"origin with path", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ALLOWED_ORIGINS": "http://localhost:3000/app"}},
		{"origin with credentials", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ALLOWED_ORIGINS": "http://user:pass@localhost:3000"}},
		{"empty origins", map[string]string{"DATABASE_URL": "postgres://localhost/db", "ALLOWED_ORIGINS": " , "}},
		{"bad cidr", map[string]string{"DATABASE_URL": "postgres://localhost/db", "TRUSTED_PROXY_CIDRS": "10.0.0.1"}},
		{"base url with path", map[string]string{"DATABASE_URL": "postgres://localhost/db", "APP_BASE_URL": "http://localhost:3000/home"}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := LoadFrom(lookupFrom(tt.env)); err == nil {
				t.Fatal("LoadFrom() error = nil, want error")
			}
		})
	}
}

func TestReminderConfiguration(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFrom(lookupFrom(baseEnv()))
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.ReminderCatchUpUntil != "22:00" {
		t.Errorf("ReminderCatchUpUntil = %q, want 22:00", cfg.ReminderCatchUpUntil)
	}
	if h, m := cfg.ReminderCatchUpHourMinute(); h != 22 || m != 0 {
		t.Errorf("ReminderCatchUpHourMinute = %d:%d, want 22:00", h, m)
	}

	env := baseEnv()
	env["REMINDER_CATCHUP_UNTIL"] = "21:30"
	env["RESEND_API_KEY"] = "re_test_key"
	env["RESEND_FROM_EMAIL"] = "CS Grind 2027 <reminders@example.com>"
	cfg, err = LoadFrom(lookupFrom(env))
	if err != nil {
		t.Fatalf("LoadFrom(reminder env) error = %v", err)
	}
	if cfg.ReminderCatchUpUntil != "21:30" {
		t.Errorf("ReminderCatchUpUntil = %q, want 21:30", cfg.ReminderCatchUpUntil)
	}
	if err := cfg.ValidateWorker(); err != nil {
		t.Fatalf("ValidateWorker() error = %v", err)
	}

	for _, raw := range []string{"25:00", "20:00", "8:30 PM", "22:61"} {
		bad := baseEnv()
		bad["REMINDER_CATCHUP_UNTIL"] = raw
		if _, err := LoadFrom(lookupFrom(bad)); err == nil {
			t.Errorf("REMINDER_CATCHUP_UNTIL=%q accepted", raw)
		}
	}

	noKey := baseEnv()
	if err := func() error {
		c, err := LoadFrom(lookupFrom(noKey))
		if err != nil {
			return err
		}
		return c.ValidateWorker()
	}(); err == nil {
		t.Error("ValidateWorker accepted missing Resend settings")
	}

	badFrom := baseEnv()
	badFrom["RESEND_API_KEY"] = "key"
	badFrom["RESEND_FROM_EMAIL"] = "not-an-address"
	c, err := LoadFrom(lookupFrom(badFrom))
	if err != nil {
		t.Fatalf("LoadFrom(bad from) error = %v", err)
	}
	if err := c.ValidateWorker(); err == nil {
		t.Error("ValidateWorker accepted an invalid From address")
	}
}

func TestOAuthCredentialsMustBePaired(t *testing.T) {
	for _, key := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GITHUB_CLIENT_ID", "GITHUB_CLIENT_SECRET"} {
		values := baseEnv()
		values[key] = "test"
		if _, err := LoadFrom(lookupFrom(values)); err == nil {
			t.Fatalf("accepted unpaired %s", key)
		}
	}
	values := baseEnv()
	for _, key := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GITHUB_CLIENT_ID", "GITHUB_CLIENT_SECRET"} {
		values[key] = "test"
	}
	cfg, err := LoadFrom(lookupFrom(values))
	if err != nil || cfg.GoogleClientID != "test" || cfg.GitHubClientSecret != "test" {
		t.Fatalf("paired config: %+v, %v", cfg, err)
	}
}

func TestSMTPEmailConfiguration(t *testing.T) {
	t.Parallel()

	env := baseEnv()
	env["SMTP_USERNAME"] = "me@gmail.com"
	env["SMTP_PASSWORD"] = "abcd1234efgh5678"
	cfg, err := LoadFrom(lookupFrom(env))
	if err != nil {
		t.Fatalf("LoadFrom(smtp) error = %v", err)
	}
	if cfg.SMTPHost != "smtp.gmail.com" || cfg.SMTPPort != 587 {
		t.Errorf("SMTP defaults = %s:%d, want smtp.gmail.com:587", cfg.SMTPHost, cfg.SMTPPort)
	}
	if got := cfg.ActiveEmailProvider(); got != EmailProviderSMTP {
		t.Errorf("ActiveEmailProvider() = %q, want smtp", got)
	}
	if got := cfg.EffectiveFromEmail(); got != "me@gmail.com" {
		t.Errorf("EffectiveFromEmail() = %q, want me@gmail.com", got)
	}
	if err := cfg.ValidateWorker(); err != nil {
		t.Errorf("ValidateWorker() error = %v", err)
	}

	// Explicit EMAIL_PROVIDER=smtp overrides a configured/placeholder RESEND_API_KEY.
	both := baseEnv()
	both["EMAIL_PROVIDER"] = "SMTP"
	both["RESEND_API_KEY"] = "re_placeholder"
	both["RESEND_FROM_EMAIL"] = "CS Grind <reminders@example.com>"
	both["SMTP_USERNAME"] = "me@gmail.com"
	both["SMTP_PASSWORD"] = "abcd1234efgh5678"
	both["SMTP_FROM_EMAIL"] = "CS Grind Year <me@gmail.com>"
	both["SMTP_PORT"] = "465"
	cfg, err = LoadFrom(lookupFrom(both))
	if err != nil {
		t.Fatalf("LoadFrom(both) error = %v", err)
	}
	if got := cfg.ActiveEmailProvider(); got != EmailProviderSMTP {
		t.Errorf("ActiveEmailProvider() = %q, want smtp", got)
	}
	if got := cfg.EffectiveFromEmail(); got != "CS Grind Year <me@gmail.com>" || cfg.SMTPPort != 465 {
		t.Errorf("from=%q port=%d", got, cfg.SMTPPort)
	}
	if err := cfg.ValidateWorker(); err != nil {
		t.Errorf("ValidateWorker(both) error = %v", err)
	}

	// Explicit EMAIL_PROVIDER=resend preserves Resend even when SMTP credentials exist.
	both["EMAIL_PROVIDER"] = "resend"
	cfg, err = LoadFrom(lookupFrom(both))
	if err != nil {
		t.Fatalf("LoadFrom(explicit resend) error = %v", err)
	}
	if got := cfg.ActiveEmailProvider(); got != EmailProviderResend {
		t.Errorf("ActiveEmailProvider() = %q, want resend", got)
	}

	// Invalid cases.
	for _, mutate := range []struct {
		name string
		env  map[string]string
	}{
		{"unpaired username", map[string]string{"SMTP_USERNAME": "me@gmail.com"}},
		{"unpaired password", map[string]string{"SMTP_PASSWORD": "secret"}},
		{"bad provider", map[string]string{"EMAIL_PROVIDER": "mailgun"}},
		{"bad port non-numeric", map[string]string{"SMTP_PORT": "smtp"}},
		{"bad port range", map[string]string{"SMTP_PORT": "70000"}},
		{"bad from address", map[string]string{"SMTP_FROM_EMAIL": "not-an-email"}},
	} {
		t.Run(mutate.name, func(t *testing.T) {
			t.Parallel()
			values := baseEnv()
			for k, v := range mutate.env {
				values[k] = v
			}
			if _, err := LoadFrom(lookupFrom(values)); err == nil {
				t.Fatalf("expected error for %s", mutate.name)
			}
		})
	}

	// Explicit EMAIL_PROVIDER=smtp without credentials fails ValidateWorker.
	missingSMTP := baseEnv()
	missingSMTP["EMAIL_PROVIDER"] = "smtp"
	cfg, err = LoadFrom(lookupFrom(missingSMTP))
	if err != nil {
		t.Fatalf("LoadFrom(missing smtp) error = %v", err)
	}
	if err := cfg.ValidateWorker(); err == nil {
		t.Error("ValidateWorker() accepted missing SMTP credentials")
	}
}

func TestAppsScriptEmailConfiguration(t *testing.T) {
	t.Parallel()

	env := baseEnv()
	env["GAS_WEBHOOK_URL"] = "https://script.google.com/macros/s/abc/exec"
	env["GAS_WEBHOOK_SECRET"] = "secret-hex-token"
	cfg, err := LoadFrom(lookupFrom(env))
	if err != nil {
		t.Fatalf("LoadFrom(apps_script) error = %v", err)
	}
	if got := cfg.ActiveEmailProvider(); got != EmailProviderAppsScript {
		t.Errorf("ActiveEmailProvider() = %q, want apps_script", got)
	}
	if got := cfg.EffectiveFromEmail(); got != "CS Grind Year" {
		t.Errorf("EffectiveFromEmail() = %q, want CS Grind Year", got)
	}
	if err := cfg.ValidateWorker(); err != nil {
		t.Errorf("ValidateWorker() error = %v", err)
	}

	// Explicit EMAIL_PROVIDER=apps_script overrides SMTP credentials.
	both := baseEnv()
	both["EMAIL_PROVIDER"] = "apps_script"
	both["SMTP_USERNAME"] = "me@gmail.com"
	both["SMTP_PASSWORD"] = "app-pass"
	both["GAS_WEBHOOK_URL"] = "https://script.google.com/macros/s/abc/exec"
	both["GAS_WEBHOOK_SECRET"] = "secret-hex-token"
	both["GAS_FROM_EMAIL"] = "CS Grind Year <me@gmail.com>"
	cfg, err = LoadFrom(lookupFrom(both))
	if err != nil {
		t.Fatalf("LoadFrom(both) error = %v", err)
	}
	if cfg.ActiveEmailProvider() != EmailProviderAppsScript || cfg.EffectiveFromEmail() != "CS Grind Year <me@gmail.com>" {
		t.Fatalf("unexpected apps_script override: provider=%q from=%q", cfg.ActiveEmailProvider(), cfg.EffectiveFromEmail())
	}

	for _, bad := range []struct {
		name string
		env  map[string]string
	}{
		{"unpaired url", map[string]string{"GAS_WEBHOOK_URL": "https://script.google.com/macros/s/abc/exec"}},
		{"unpaired secret", map[string]string{"GAS_WEBHOOK_SECRET": "secret"}},
		{"http url rejected", map[string]string{"GAS_WEBHOOK_URL": "http://script.google.com/macros/s/abc/exec", "GAS_WEBHOOK_SECRET": "secret"}},
		{"bad from", map[string]string{"GAS_WEBHOOK_URL": "https://script.google.com/macros/s/abc/exec", "GAS_WEBHOOK_SECRET": "secret", "GAS_FROM_EMAIL": "invalid"}},
	} {
		t.Run(bad.name, func(t *testing.T) {
			t.Parallel()
			values := baseEnv()
			for k, v := range bad.env {
				values[k] = v
			}
			if _, err := LoadFrom(lookupFrom(values)); err == nil {
				t.Fatalf("expected error for %s", bad.name)
			}
		})
	}
}
