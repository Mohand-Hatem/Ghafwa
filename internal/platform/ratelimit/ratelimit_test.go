package ratelimit

import (
	"context"
	"crypto/rand"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

// testLimiter uses the Redis named by TEST_REDIS_URL, and skips without one.
func testLimiter(t *testing.T) *Limiter {
	t.Helper()
	_ = godotenv.Load("../../../.env")
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}
	limiter, err := Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = limiter.Close() })
	if err := limiter.Ping(context.Background()); err != nil {
		t.Skipf("Redis is not running: %v", err)
	}
	return limiter
}

func TestAllow(t *testing.T) {
	limiter := testLimiter(t)
	ctx := context.Background()
	key := "test:" + rand.Text() // unique, so nothing needs to be emptied first
	const window = time.Second

	allow := func(key string) time.Duration {
		t.Helper()
		wait, err := limiter.Allow(ctx, key, 3, window)
		if err != nil {
			t.Fatal(err)
		}
		return wait
	}

	for i := range 3 {
		if wait := allow(key); wait != 0 {
			t.Fatalf("attempt %d was blocked", i+1)
		}
	}
	if wait := allow(key); wait <= 0 || wait > window {
		t.Errorf("the 4th attempt: got a wait of %v, want between 0 and %v", wait, window)
	}
	if wait := allow(key + ":other"); wait != 0 {
		t.Error("another key was blocked too")
	}

	time.Sleep(window + 200*time.Millisecond)
	if wait := allow(key); wait != 0 {
		t.Errorf("still blocked after the window: %v", wait)
	}
}

func TestAllowFailsFastWhenRedisIsDown(t *testing.T) {
	limiter, err := Connect("redis://127.0.0.1:1/0") // nothing listens on port 1
	if err != nil {
		t.Fatal(err)
	}
	defer limiter.Close()

	start := time.Now()
	if _, err := limiter.Allow(context.Background(), "key", 1, time.Minute); err == nil {
		t.Fatal("want an error")
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("took %v, sign in would hang", took)
	}
}
