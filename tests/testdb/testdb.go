// Package testdb gives tests a clean PostgreSQL database.
// It is used by the unit tests next to the code and by the end-to-end tests in tests/e2e.
package testdb

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/database"
)

// Open connects to the database named by TEST_DATABASE_URL and empties every table.
// The test is skipped when the variable is not set, and fails when the database
// name does not end with _test, because this function deletes data.
func Open(t *testing.T) *gorm.DB {
	t.Helper()

	loadEnvFile()
	testURL := os.Getenv("TEST_DATABASE_URL")
	if testURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	if err := checkTestDatabase(testURL); err != nil {
		t.Fatalf("refusing to run: %v", err)
	}

	db, err := database.Connect(testURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	lockDatabase(t, db)
	emptyAllTables(t, db)
	return db
}

// lockKey is an arbitrary number that identifies the test lock inside PostgreSQL.
const lockKey = 727274

// lockDatabase makes this test the only one using the database until it ends.
// `go test ./...` runs each package in its own process at the same time, and
// they all share one test database, so without a lock they would empty each
// other's tables. PostgreSQL frees the lock by itself if the process dies.
func lockDatabase(t *testing.T, db *gorm.DB) {
	t.Helper()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	// A lock belongs to one connection, so keep that connection until the test ends.
	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("get a connection for the test lock: %v", err)
	}

	waitCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := conn.ExecContext(waitCtx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		_ = conn.Close()
		t.Fatalf("wait for the test database lock: %v", err)
	}

	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", lockKey)
		_ = conn.Close()
	})
}

// checkTestDatabase makes sure the URL points at a database made for tests.
// The URL itself is never printed because it contains the password.
func checkTestDatabase(testURL string) error {
	parsed, err := url.Parse(testURL)
	if err != nil {
		return errors.New("TEST_DATABASE_URL is not a valid URL")
	}
	if !strings.HasSuffix(parsed.Path, "_test") {
		return errors.New("the test database name must end with _test")
	}
	return nil
}

// emptyAllTables removes every row from every table except the migrations table,
// so new tables added by later migrations are cleaned without changing this code.
func emptyAllTables(t *testing.T, db *gorm.DB) {
	t.Helper()

	var tables []string
	err := db.Raw("SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'schema_migrations'").
		Scan(&tables).Error
	if err != nil {
		t.Fatalf("list test tables: %v", err)
	}
	if len(tables) == 0 {
		return
	}

	quoted := make([]string, len(tables))
	for i, name := range tables {
		quoted[i] = `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
	if err := db.Exec("TRUNCATE " + strings.Join(quoted, ", ") + " RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("empty test tables: %v", err)
	}
}

// loadEnvFile loads .env from the project root (the folder that holds go.mod),
// whatever folder the test runs in.
func loadEnvFile() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			_ = godotenv.Load(filepath.Join(dir, ".env"))
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return // reached the top without finding go.mod
		}
		dir = parent
	}
}
