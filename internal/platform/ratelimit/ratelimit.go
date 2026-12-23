// Package ratelimit counts attempts in Redis, so the limit holds across restarts
// and across several copies of the app.
package ratelimit

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// timeout is short on purpose: a slow Redis must not slow down sign in.
const timeout = 500 * time.Millisecond

type Limiter struct {
	client *redis.Client
}

// Connect builds a limiter from a URL like redis://localhost:6379/0. It does not
// fail when Redis is down, only when the URL is wrong: the app runs without Redis.
func Connect(url string) (*Limiter, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse the Redis URL: %w", err)
	}
	options.DialTimeout, options.ReadTimeout, options.WriteTimeout = timeout, timeout, timeout
	options.MaxRetries, options.DialerRetries = -1, 1 // fail fast, do not retry
	redis.SetLogger(slogLogger{})
	return &Limiter{client: redis.NewClient(options)}, nil
}

func (l *Limiter) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return l.client.Ping(ctx).Err()
}

func (l *Limiter) Close() error { return l.client.Close() }

// Allow counts one attempt under key. It returns 0 while the key has made no more
// than limit attempts in the current window, and otherwise how long to wait.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	key = "ratelimit:" + key

	// One transaction, so a counter can never be left without an expiry.
	var count *redis.IntCmd
	var left *redis.DurationCmd
	_, err := l.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		count = pipe.Incr(ctx, key)
		pipe.ExpireNX(ctx, key, window) // only the first attempt starts the window
		left = pipe.PTTL(ctx, key)
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("count attempt: %w", err)
	}
	if count.Val() <= int64(limit) {
		return 0, nil
	}
	return max(left.Val(), time.Second), nil
}

// slogLogger keeps the library's own messages in the application's log format.
type slogLogger struct{}

func (slogLogger) Printf(ctx context.Context, format string, args ...any) {
	slog.WarnContext(ctx, "redis: "+fmt.Sprintf(format, args...))
}
