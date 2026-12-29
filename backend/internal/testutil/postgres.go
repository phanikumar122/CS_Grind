// Package testutil provides disposable PostgreSQL databases for integration tests.
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"csgrind/backend/internal/db"
	"csgrind/backend/internal/db/migrate"
)

// EnvTestDatabaseURL names the environment variable containing an admin DSN.
// The role must be allowed to CREATE DATABASE. Each test creates and drops its
// own uniquely named database.
const EnvTestDatabaseURL = "TEST_DATABASE_URL"

const operationTimeout = 30 * time.Second

// DB is a disposable test database and an open pool connected to it.
type DB struct {
	DSN  string
	Pool *pgxpool.Pool
}

// NewEmptyDB creates a fresh database from TEST_DATABASE_URL without applying
// migrations. The database is dropped (WITH FORCE) when the test finishes.
func NewEmptyDB(t *testing.T) *DB {
	t.Helper()

	adminDSN := os.Getenv(EnvTestDatabaseURL)
	if adminDSN == "" {
		t.Skipf("%s is not set; skipping PostgreSQL integration test", EnvTestDatabaseURL)
	}

	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()

	adminConn, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		t.Fatalf("connect to admin database: %v", err)
	}

	dbName := "csgrind_test_" + randomHex(t, 6)
	if _, err := adminConn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()); err != nil {
		_ = adminConn.Close(ctx)
		t.Fatalf("create test database %s: %v", dbName, err)
	}
	if err := adminConn.Close(ctx); err != nil {
		t.Logf("close admin connection after create: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), operationTimeout)
		defer cleanupCancel()
		conn, err := pgx.Connect(cleanupCtx, adminDSN)
		if err != nil {
			t.Logf("cleanup %s: connect admin database: %v", dbName, err)
			return
		}
		defer func() { _ = conn.Close(cleanupCtx) }()
		if _, err := conn.Exec(cleanupCtx, "DROP DATABASE IF EXISTS "+pgx.Identifier{dbName}.Sanitize()+" WITH (FORCE)"); err != nil {
			t.Logf("cleanup %s: drop database: %v", dbName, err)
		}
	})

	testDSN, err := replaceDatabaseName(adminDSN, dbName)
	if err != nil {
		t.Fatalf("build test database DSN: %v", err)
	}

	pool, err := db.Open(ctx, testDSN)
	if err != nil {
		t.Fatalf("open test database pool: %v", err)
	}
	t.Cleanup(pool.Close)

	return &DB{DSN: testDSN, Pool: pool}
}

// NewMigratedDB creates a fresh database and applies every migration.
func NewMigratedDB(t *testing.T) *DB {
	t.Helper()
	testDB := NewEmptyDB(t)
	if _, err := migrate.Up(testDB.DSN); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return testDB
}

func randomHex(t *testing.T, n int) string {
	t.Helper()
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("generate random database name: %v", err)
	}
	return hex.EncodeToString(buf)
}

func replaceDatabaseName(dsn, dbName string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("parse TEST_DATABASE_URL: %w", err)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", fmt.Errorf("TEST_DATABASE_URL must use postgres or postgresql scheme, got %q", u.Scheme)
	}
	u.Path = "/" + dbName
	u.RawPath = ""
	return u.String(), nil
}
