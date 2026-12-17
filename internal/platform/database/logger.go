package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const slowQuery = 200 * time.Millisecond

// slogLogger sends GORM's logs through slog together with the request context,
// so a failing or slow query carries the request_id of the request that ran it.
// It logs only failed and slow queries. A missing row is not an error.
type slogLogger struct{}

func newLogger() gormlogger.Interface { return slogLogger{} }

// LogMode is required by the interface; the levels are fixed above, so it changes nothing.
func (l slogLogger) LogMode(gormlogger.LogLevel) gormlogger.Interface { return l }

func (slogLogger) Info(context.Context, string, ...any) {}

func (slogLogger) Warn(ctx context.Context, msg string, args ...any) {
	slog.WarnContext(ctx, fmt.Sprintf(msg, args...))
}

func (slogLogger) Error(ctx context.Context, msg string, args ...any) {
	slog.ErrorContext(ctx, fmt.Sprintf(msg, args...))
}

func (slogLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	failed := err != nil && !errors.Is(err, gorm.ErrRecordNotFound)
	if !failed && elapsed < slowQuery {
		return
	}

	sql, rows := fc()
	attrs := []any{"sql", sql, "rows", rows, "duration_ms", float64(elapsed.Microseconds()) / 1000}
	if failed {
		slog.ErrorContext(ctx, "query failed", append(attrs, "error", err)...)
		return
	}
	slog.WarnContext(ctx, "slow query", attrs...)
}

// ParamsFilter is called by GORM before it builds the SQL for the log.
// Dropping the values leaves $1, $2 in the text: values can be personal data.
func (slogLogger) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}
