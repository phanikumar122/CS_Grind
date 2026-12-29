// Package config loads and validates process configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"

	EmailProviderResend     = "resend"
	EmailProviderSMTP       = "smtp"
	EmailProviderAppsScript = "apps_script"

	defaultHTTPAddr        = ":8080"
	defaultAppBaseURL      = "http://localhost:3000"
	defaultAllowedOrigins  = "http://localhost:3000"
	defaultSessionTTLHours = 720
	defaultSMTPHost        = "smtp.gmail.com"
	defaultSMTPPort        = 587
)

// Config holds validated runtime configuration for the API process.
type Config struct {
	GoogleClientID       string
	GoogleClientSecret   string
	GitHubClientID       string
	GitHubClientSecret   string
	AppEnv               string
	HTTPAddr             string
	DatabaseURL          string
	AppBaseURL           string
	AllowedOrigins       []string
	CookieSecure         bool
	SessionTTL           time.Duration
	TrustedProxyCIDRs    []string
	LogLevel             slog.Level
	EmailProvider        string
	ResendAPIKey         string
	ResendFromEmail      string
	SMTPHost             string
	SMTPPort             int
	SMTPUsername         string
	SMTPPassword         string
	SMTPFromEmail        string
	GASWebhookURL        string
	GASWebhookSecret     string
	GASFromEmail         string
	ReminderCatchUpUntil string
}

// IsProduction reports whether the process is running in production mode.
func (c Config) IsProduction() bool {
	return c.AppEnv == EnvProduction
}

// Load reads configuration from the process environment.
func Load() (Config, error) {
	return LoadFrom(os.LookupEnv)
}

// LoadFrom reads configuration through the provided lookup function, which
// makes configuration tests independent of the real environment.
func LoadFrom(lookup func(string) (string, bool)) (Config, error) {
	get := func(key, fallback string) string {
		value, ok := lookup(key)
		if !ok {
			return fallback
		}
		return strings.TrimSpace(value)
	}

	cfg := Config{
		GoogleClientID:       get("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:   get("GOOGLE_CLIENT_SECRET", ""),
		GitHubClientID:       get("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret:   get("GITHUB_CLIENT_SECRET", ""),
		AppEnv:               strings.ToLower(get("APP_ENV", EnvDevelopment)),
		HTTPAddr:             get("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:          get("DATABASE_URL", ""),
		AppBaseURL:           get("APP_BASE_URL", defaultAppBaseURL),
		LogLevel:             slog.LevelInfo,
		EmailProvider:        strings.ToLower(get("EMAIL_PROVIDER", "")),
		ResendAPIKey:         get("RESEND_API_KEY", ""),
		ResendFromEmail:      get("RESEND_FROM_EMAIL", ""),
		SMTPHost:             get("SMTP_HOST", defaultSMTPHost),
		SMTPPort:             defaultSMTPPort,
		SMTPUsername:         get("SMTP_USERNAME", ""),
		SMTPPassword:         get("SMTP_PASSWORD", ""),
		SMTPFromEmail:        get("SMTP_FROM_EMAIL", ""),
		GASWebhookURL:        get("GAS_WEBHOOK_URL", ""),
		GASWebhookSecret:     get("GAS_WEBHOOK_SECRET", ""),
		GASFromEmail:         get("GAS_FROM_EMAIL", ""),
		ReminderCatchUpUntil: get("REMINDER_CATCHUP_UNTIL", "22:00"),
	}

	switch cfg.AppEnv {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		return Config{}, fmt.Errorf("APP_ENV must be one of %q, %q, %q; got %q", EnvDevelopment, EnvTest, EnvProduction, cfg.AppEnv)
	}
	production := cfg.IsProduction()

	if cfg.HTTPAddr == "" {
		return Config{}, errors.New("HTTP_ADDR must not be empty")
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if err := validateDatabaseURL(cfg.DatabaseURL); err != nil {
		return Config{}, fmt.Errorf("DATABASE_URL: %w", err)
	}

	baseURL, err := normalizeBaseURL(cfg.AppBaseURL, production)
	if err != nil {
		return Config{}, fmt.Errorf("APP_BASE_URL: %w", err)
	}
	cfg.AppBaseURL = baseURL

	origins := get("ALLOWED_ORIGINS", defaultAllowedOrigins)
	if production {
		if _, ok := lookup("ALLOWED_ORIGINS"); !ok {
			// ALLOWED_ORIGINS is required in production even though development has a default.
			origins = ""
		}
	}
	cfg.AllowedOrigins, err = parseOrigins(origins, production)
	if err != nil {
		return Config{}, fmt.Errorf("ALLOWED_ORIGINS: %w", err)
	}

	defaultSecure := "false"
	if production {
		defaultSecure = "true"
	}
	cookieSecure, err := parseBool(get("COOKIE_SECURE", defaultSecure))
	if err != nil {
		return Config{}, fmt.Errorf("COOKIE_SECURE: %w", err)
	}
	if production && !cookieSecure {
		return Config{}, errors.New("COOKIE_SECURE must be true in production")
	}
	cfg.CookieSecure = cookieSecure

	ttlHours := defaultSessionTTLHours
	if raw, ok := lookup("SESSION_TTL_HOURS"); ok && strings.TrimSpace(raw) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			return Config{}, fmt.Errorf("SESSION_TTL_HOURS: %w", err)
		}
		if parsed < 1 || parsed > 8760 {
			return Config{}, fmt.Errorf("SESSION_TTL_HOURS must be between 1 and 8760; got %d", parsed)
		}
		ttlHours = parsed
	}
	cfg.SessionTTL = time.Duration(ttlHours) * time.Hour

	cfg.TrustedProxyCIDRs, err = parseCIDRs(get("TRUSTED_PROXY_CIDRS", ""))
	if err != nil {
		return Config{}, fmt.Errorf("TRUSTED_PROXY_CIDRS: %w", err)
	}

	if raw, ok := lookup("LOG_LEVEL"); ok && strings.TrimSpace(raw) != "" {
		var level slog.Level
		if err := level.UnmarshalText([]byte(strings.ToLower(strings.TrimSpace(raw)))); err != nil {
			return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error: %w", err)
		}
		cfg.LogLevel = level
	}

	if production && !strings.HasPrefix(cfg.AppBaseURL, "https://") {
		return Config{}, errors.New("APP_BASE_URL must use https in production")
	}

	catchUp, err := time.Parse("15:04", cfg.ReminderCatchUpUntil)
	if err != nil {
		return Config{}, fmt.Errorf("REMINDER_CATCHUP_UNTIL must use HH:MM (24-hour): %w", err)
	}
	if catchUp.Hour()*60+catchUp.Minute() < 20*60+30 {
		return Config{}, errors.New("REMINDER_CATCHUP_UNTIL must be at or after 20:30 IST")
	}
	cfg.ReminderCatchUpUntil = catchUp.Format("15:04")

	if (cfg.GoogleClientID == "") != (cfg.GoogleClientSecret == "") {
		return Config{}, errors.New("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must be set together")
	}
	if (cfg.GitHubClientID == "") != (cfg.GitHubClientSecret == "") {
		return Config{}, errors.New("GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET must be set together")
	}

	switch cfg.EmailProvider {
	case "", EmailProviderResend, EmailProviderSMTP, EmailProviderAppsScript:
	default:
		return Config{}, fmt.Errorf("EMAIL_PROVIDER must be one of %q, %q, %q, or empty; got %q", EmailProviderResend, EmailProviderSMTP, EmailProviderAppsScript, cfg.EmailProvider)
	}
	if cfg.SMTPHost == "" {
		cfg.SMTPHost = defaultSMTPHost
	}
	if raw, ok := lookup("SMTP_PORT"); ok && strings.TrimSpace(raw) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			return Config{}, fmt.Errorf("SMTP_PORT: %w", err)
		}
		if parsed < 1 || parsed > 65535 {
			return Config{}, fmt.Errorf("SMTP_PORT must be between 1 and 65535; got %d", parsed)
		}
		cfg.SMTPPort = parsed
	}
	if (cfg.SMTPUsername == "") != (cfg.SMTPPassword == "") {
		return Config{}, errors.New("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}
	if cfg.SMTPFromEmail != "" {
		if err := validateEmailAddress(cfg.SMTPFromEmail); err != nil {
			return Config{}, fmt.Errorf("SMTP_FROM_EMAIL: %w", err)
		}
	}
	if (cfg.GASWebhookURL == "") != (cfg.GASWebhookSecret == "") {
		return Config{}, errors.New("GAS_WEBHOOK_URL and GAS_WEBHOOK_SECRET must be set together")
	}
	if cfg.GASWebhookURL != "" {
		u, err := url.Parse(cfg.GASWebhookURL)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return Config{}, errors.New("GAS_WEBHOOK_URL must be a valid https URL")
		}
	}
	if cfg.GASFromEmail != "" {
		if err := validateEmailAddress(cfg.GASFromEmail); err != nil {
			return Config{}, fmt.Errorf("GAS_FROM_EMAIL: %w", err)
		}
	}
	return cfg, nil
}

// ActiveEmailProvider returns the selected email provider ("resend", "apps_script", or "smtp"),
// or "" when no provider is configured. Explicit EMAIL_PROVIDER takes precedence;
// otherwise Resend is preferred when configured to preserve backward compatibility.
func (c Config) ActiveEmailProvider() string {
	switch c.EmailProvider {
	case EmailProviderResend, EmailProviderSMTP, EmailProviderAppsScript:
		return c.EmailProvider
	}
	if c.ResendAPIKey != "" {
		return EmailProviderResend
	}
	if c.GASWebhookURL != "" && c.GASWebhookSecret != "" {
		return EmailProviderAppsScript
	}
	if c.SMTPUsername != "" && c.SMTPPassword != "" {
		return EmailProviderSMTP
	}
	return ""
}

// EffectiveFromEmail returns the sender address for the active email provider.
func (c Config) EffectiveFromEmail() string {
	switch c.ActiveEmailProvider() {
	case EmailProviderAppsScript:
		if c.GASFromEmail != "" {
			return c.GASFromEmail
		}
		return "CS Grind Year"
	case EmailProviderSMTP:
		if c.SMTPFromEmail != "" {
			return c.SMTPFromEmail
		}
		return c.SMTPUsername
	case EmailProviderResend:
		return c.ResendFromEmail
	default:
		return ""
	}
}

// ReminderCatchUpHourMinute returns the validated catch-up cutoff.
func (c Config) ReminderCatchUpHourMinute() (hour, minute int) {
	t, err := time.Parse("15:04", c.ReminderCatchUpUntil)
	if err != nil {
		return 22, 0
	}
	return t.Hour(), t.Minute()
}

// ValidateWorker checks configuration required only by the reminder worker.
func (c Config) ValidateWorker() error {
	switch c.ActiveEmailProvider() {
	case EmailProviderAppsScript:
		if strings.TrimSpace(c.GASWebhookURL) == "" || strings.TrimSpace(c.GASWebhookSecret) == "" {
			return errors.New("GAS_WEBHOOK_URL and GAS_WEBHOOK_SECRET are required for apps_script email")
		}
		if c.GASFromEmail != "" {
			if err := validateEmailAddress(c.GASFromEmail); err != nil {
				return fmt.Errorf("GAS_FROM_EMAIL must be a valid address: %q", c.GASFromEmail)
			}
		}
		return nil
	case EmailProviderSMTP:
		if strings.TrimSpace(c.SMTPHost) == "" {
			return errors.New("SMTP_HOST is required for SMTP email")
		}
		if c.SMTPPort < 1 || c.SMTPPort > 65535 {
			return fmt.Errorf("SMTP_PORT must be between 1 and 65535; got %d", c.SMTPPort)
		}
		if strings.TrimSpace(c.SMTPUsername) == "" || strings.TrimSpace(c.SMTPPassword) == "" {
			return errors.New("SMTP_USERNAME and SMTP_PASSWORD are required for SMTP email")
		}
		from := c.EffectiveFromEmail()
		if err := validateEmailAddress(from); err != nil {
			return fmt.Errorf("SMTP_FROM_EMAIL must be a valid address: %q", from)
		}
		return nil
	case EmailProviderResend:
		if strings.TrimSpace(c.ResendAPIKey) == "" {
			return errors.New("RESEND_API_KEY is required for the worker")
		}
		if strings.TrimSpace(c.ResendFromEmail) == "" {
			return errors.New("RESEND_FROM_EMAIL is required for the worker")
		}
		if err := validateEmailAddress(c.ResendFromEmail); err != nil {
			return fmt.Errorf("RESEND_FROM_EMAIL must be a valid address: %q", c.ResendFromEmail)
		}
		return nil
	default:
		return errors.New("email provider is required for the worker (set RESEND_API_KEY/RESEND_FROM_EMAIL, GAS_WEBHOOK_URL/GAS_WEBHOOK_SECRET, or SMTP_USERNAME/SMTP_PASSWORD)")
	}
}

func validateEmailAddress(raw string) error {
	addr, err := mail.ParseAddress(raw)
	if err != nil || !strings.Contains(addr.Address, "@") {
		return fmt.Errorf("must be a valid address: %q", raw)
	}
	return nil
}

func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("not a valid URL: %w", err)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("scheme must be postgres or postgresql, got %q", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("host is required")
	}
	return nil
}

func normalizeBaseURL(raw string, production bool) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("not a valid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("scheme must be http or https, got %q", u.Scheme)
	}
	if u.Host == "" {
		return "", errors.New("host is required")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("must be an origin without credentials, query, or fragment")
	}
	if u.Path != "" && u.Path != "/" {
		return "", errors.New("must not include a path")
	}
	if production && u.Scheme != "https" {
		return "", errors.New("must use https in production")
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host), nil
}

func parseOrigins(raw string, production bool) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("at least one origin is required")
	}

	seen := make(map[string]struct{})
	var origins []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		u, err := url.Parse(part)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", part, err)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return nil, fmt.Errorf("%q: scheme must be http or https", part)
		}
		if u.Host == "" {
			return nil, fmt.Errorf("%q: host is required", part)
		}
		if u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
			return nil, fmt.Errorf("%q: must be an origin without credentials, path, query, or fragment", part)
		}
		if production && u.Scheme != "https" {
			return nil, fmt.Errorf("%q: must use https in production", part)
		}
		origin := strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		origins = append(origins, origin)
	}
	if len(origins) == 0 {
		return nil, errors.New("at least one origin is required")
	}
	return origins, nil
}

func parseBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	default:
		return false, fmt.Errorf("must be true or false, got %q", raw)
	}
}

func parseCIDRs(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var cidrs []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(part); err != nil {
			return nil, fmt.Errorf("%q: %w", part, err)
		}
		cidrs = append(cidrs, part)
	}
	return cidrs, nil
}
