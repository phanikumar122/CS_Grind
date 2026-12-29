// Package migrate runs the embedded golang-migrate migrations.
package migrate

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"csgrind/backend/migrations"
)

// Status is the applied migration state after an operation.
type Status struct {
	Version uint
	Dirty   bool
}

// Up applies every pending migration.
func Up(databaseURL string) (Status, error) {
	return withMigrator(databaseURL, func(m *migrate.Migrate) error {
		return m.Up()
	})
}

// DownSteps reverts migrations. steps <= 0 reverts every applied migration.
func DownSteps(databaseURL string, steps int) (Status, error) {
	return withMigrator(databaseURL, func(m *migrate.Migrate) error {
		if steps <= 0 {
			return m.Down()
		}
		return m.Steps(-steps)
	})
}

// Version reports the current migration version without changing it.
func Version(databaseURL string) (Status, error) {
	return withMigrator(databaseURL, func(_ *migrate.Migrate) error { return nil })
}

func withMigrator(databaseURL string, fn func(*migrate.Migrate) error) (Status, error) {
	if databaseURL == "" {
		return Status{}, errors.New("database URL is required")
	}

	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return Status{}, fmt.Errorf("load embedded migrations: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, databaseURL)
	if err != nil {
		_ = src.Close()
		return Status{}, fmt.Errorf("initialize migrator: %w", err)
	}
	defer func() {
		_, _ = m.Close()
	}()

	if err := fn(m); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		status, versionErr := currentStatus(m)
		if versionErr == nil && status.Dirty {
			return status, fmt.Errorf("migrate: %w (database is dirty at version %d)", err, status.Version)
		}
		return Status{}, fmt.Errorf("migrate: %w", err)
	}

	return currentStatus(m)
}

func currentStatus(m *migrate.Migrate) (Status, error) {
	version, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return Status{Version: 0, Dirty: false}, nil
	}
	if err != nil {
		return Status{}, fmt.Errorf("read migration version: %w", err)
	}
	return Status{Version: version, Dirty: dirty}, nil
}
