package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"csgrind/backend/internal/config"
	"csgrind/backend/internal/db"
	"csgrind/backend/internal/email"
	"csgrind/backend/internal/handlers"
	"csgrind/backend/internal/oauthclient"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/services"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	store := repositories.New(pool)
	health := services.NewHealthService(store)

	var sender email.Sender
	fromEmail := cfg.EffectiveFromEmail()
	switch cfg.ActiveEmailProvider() {
	case config.EmailProviderAppsScript:
		if cfg.GASWebhookURL != "" && cfg.GASWebhookSecret != "" {
			sender = email.NewAppsScriptClient(cfg.GASWebhookURL, cfg.GASWebhookSecret, nil)
		}
	case config.EmailProviderSMTP:
		if fromEmail != "" {
			sender = email.NewSMTPClient(email.SMTPConfig{
				Host:     cfg.SMTPHost,
				Port:     cfg.SMTPPort,
				Username: cfg.SMTPUsername,
				Password: cfg.SMTPPassword,
			})
		}
	case config.EmailProviderResend:
		if cfg.ResendAPIKey != "" && fromEmail != "" {
			sender = email.NewResendClient(cfg.ResendAPIKey, "", nil)
		}
	}
	authService := services.NewAuthService(store, cfg.SessionTTL, services.WithAccountEmail(sender, fromEmail, cfg.AppBaseURL))
	providers := make(map[string]services.OAuthProvider)
	if cfg.GoogleClientID != "" {
		providers["google"] = oauthclient.New("google", cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.AppBaseURL+"/api/v1/auth/oauth/google/callback")
	}
	if cfg.GitHubClientID != "" {
		providers["github"] = oauthclient.New("github", cfg.GitHubClientID, cfg.GitHubClientSecret, cfg.AppBaseURL+"/api/v1/auth/oauth/github/callback")
	}
	handler := handlers.NewRouter(handlers.Deps{
		Logger:            logger,
		Health:            health,
		Auth:              authService,
		OAuth:             services.NewOAuthService(store, authService, providers),
		AppBaseURL:        cfg.AppBaseURL,
		Progress:          services.NewProgressService(store),
		Review:            services.NewReviewService(store),
		Whiteboards:       services.NewWhiteboardService(store),
		Reminders:         services.NewReminderService(store),
		AllowedOrigins:    cfg.AllowedOrigins,
		TrustedProxyCIDRs: cfg.TrustedProxyCIDRs,
		CookieSecure:      cfg.CookieSecure,
		SessionTTL:        cfg.SessionTTL,
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.HTTPAddr, err)
	}

	logger.Info("api starting", "addr", ln.Addr().String(), "env", cfg.AppEnv)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(ln)
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http: %w", err)
		}
		return nil

	case <-ctx.Done():
		logger.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown http server: %w", err)
		}
		if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http: %w", err)
		}
		logger.Info("api stopped")
		return nil
	}
}
