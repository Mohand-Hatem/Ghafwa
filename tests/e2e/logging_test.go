package e2e

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/app"
	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

// useJSONLogsAsDefault makes slog write JSON into the returned buffer.
// GORM reads the default logger when a connection opens, so call this before testdb.Open.
func useJSONLogsAsDefault(t *testing.T) (*slog.Logger, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	previous := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(previous) })
	return logger, &logs
}

// A failing query must be logged through slog (and not printed straight to stdout
// by GORM), and the value passed to it must not appear in the log.
func TestDatabaseErrorsGoThroughSlogWithoutQueryValues(t *testing.T) {
	_, logs := useJSONLogsAsDefault(t)
	db := testdb.Open(t)

	err := db.Exec("SELECT * FROM table_that_does_not_exist WHERE email = ?", "private@example.com").Error
	if err == nil {
		t.Fatal("the query was expected to fail")
	}

	output := logs.String()
	if !strings.Contains(output, "table_that_does_not_exist") {
		t.Errorf("the failing query did not reach slog (GORM wrote it somewhere else):\n%q", output)
	}
	if strings.Contains(output, "private@example.com") {
		t.Errorf("a query value reached the logs:\n%s", output)
	}
}

// A request that finds no row is normal: it must leave one access line and no SQL.
func TestAMissingProductLogsOnlyTheAccessLine(t *testing.T) {
	logger, logs := useJSONLogsAsDefault(t)
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := app.NewRouter(db, sqlDB, logger)

	recorder := get(t, router, "/api/v1/products/987654")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d", recorder.Code, http.StatusNotFound)
	}

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], `"msg":"request"`) {
		t.Errorf("want exactly one access line, got %d:\n%s", len(lines), logs.String())
	}
	if strings.Contains(logs.String(), "SELECT") {
		t.Errorf("SQL reached the logs:\n%s", logs.String())
	}
}
