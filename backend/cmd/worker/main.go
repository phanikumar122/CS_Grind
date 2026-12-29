package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"

	"csgrind/backend/internal/calendar"
	"csgrind/backend/internal/config"
	"csgrind/backend/internal/db"
	"csgrind/backend/internal/email"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/scheduler"
)

const (
	batchTimeout    = 5 * time.Minute
	shutdownTimeout = 20 * time.Second
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("worker", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	runNow := fs.Bool("run-now", false, "run one reminder batch for the current IST date and exit (for testing)")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.ValidateWorker(); err != nil {
		return fmt.Errorf("worker config: %w", err)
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

	var sender email.Sender
	provider := cfg.ActiveEmailProvider()
	fromEmail := cfg.EffectiveFromEmail()
	switch provider {
	case config.EmailProviderAppsScript:
		sender = email.NewAppsScriptClient(cfg.GASWebhookURL, cfg.GASWebhookSecret, nil)
	case config.EmailProviderSMTP:
		sender = email.NewSMTPClient(email.SMTPConfig{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			Username: cfg.SMTPUsername,
			Password: cfg.SMTPPassword,
		})
	case config.EmailProviderResend:
		sender = email.NewResendClient(cfg.ResendAPIKey, "", nil)
	default:
		return fmt.Errorf("unsupported email provider: %q", provider)
	}

	catchUpHour, catchUpMinute := cfg.ReminderCatchUpHourMinute()
	runner := scheduler.NewRunner(scheduler.Options{
		Store:         repositories.New(pool),
		Sender:        sender,
		BaseURL:       cfg.AppBaseURL,
		FromEmail:     fromEmail,
		CatchUpHour:   catchUpHour,
		CatchUpMinute: catchUpMinute,
		Logger:        logger,
	})

	if *runNow {
		runCtx, cancel := context.WithTimeout(ctx, batchTimeout)
		defer cancel()
		if err := runner.RunForNow(runCtx); err != nil {
			return fmt.Errorf("manual reminder run: %w", err)
		}
		logger.Info("manual reminder run completed")
		return nil
	}

	// If the worker starts inside the 20:30–catch-up window, finish today's
	// batch before waiting for the next cron tick.
	catchUpCtx, cancelCatchUp := context.WithTimeout(ctx, batchTimeout)
	ran, err := runner.CatchUpIfDue(catchUpCtx)
	cancelCatchUp()
	if err != nil {
		logger.Error("startup catch-up failed", "error", err)
	} else if ran {
		logger.Info("startup catch-up completed")
	}

	cronLog := cronLogger{logger: logger}
	c := cron.New(
		cron.WithLocation(calendar.IST),
		cron.WithChain(cron.SkipIfStillRunning(cronLog), cron.Recover(cronLog)),
	)
	if _, err := c.AddFunc(scheduler.ReminderCron, func() {
		runCtx, cancel := context.WithTimeout(context.Background(), batchTimeout)
		defer cancel()
		if err := runner.RunForNow(runCtx); err != nil {
			logger.Error("scheduled reminder batch failed", "error", err)
		}
	}); err != nil {
		return fmt.Errorf("register reminder schedule: %w", err)
	}

	c.Start()
	logger.Info("reminder worker started", "schedule", scheduler.ReminderCron, "timezone", "Asia/Kolkata", "env", cfg.AppEnv)

	<-ctx.Done()
	logger.Info("shutdown signal received")

	stopCtx := c.Stop()
	select {
	case <-stopCtx.Done():
		logger.Info("reminder worker stopped")
	case <-time.After(shutdownTimeout):
		logger.Warn("reminder worker shutdown timed out; a batch may still be finishing")
	}
	return nil
}

type cronLogger struct {
	logger *slog.Logger
}

func (l cronLogger) Info(msg string, keysAndValues ...any) {
	l.logger.Info(msg, keysAndValues...)
}

func (l cronLogger) Error(err error, msg string, keysAndValues ...any) {
	if err == nil {
		l.logger.Error(msg, keysAndValues...)
		return
	}
	if errors.Is(err, context.Canceled) {
		return
	}
	l.logger.Error(msg, append([]any{"error", err}, keysAndValues...)...)
}
