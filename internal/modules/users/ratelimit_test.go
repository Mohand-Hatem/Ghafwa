package users

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type countingLimiter struct {
	counts map[string]int
	err    error
}

func (l *countingLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (time.Duration, error) {
	if l.err != nil {
		return 0, l.err
	}
	if l.counts[key]++; l.counts[key] > limit {
		return window, nil
	}
	return 0, nil
}

func TestLoginIsRateLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := &countingLimiter{counts: map[string]int{}}
	h := &handler{service: newService(&fakeStore{users: map[string]User{}}, Config{}), limiter: limiter}
	router := gin.New()
	h.registerRoutes(router.Group("/"))

	login := func(email string) *httptest.ResponseRecorder {
		body := `{"email":"` + email + `","password":"a wrong password"}`
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body)))
		return recorder
	}

	for i := range loginLimit {
		if code := login("ali@example.com").Code; code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: got status %d, want 401", i+1, code)
		}
	}
	blocked := login(" ALI@example.com") // another spelling is the same account
	if blocked.Code != http.StatusTooManyRequests || blocked.Header().Get("Retry-After") != "60" {
		t.Errorf("got status %d and Retry-After %q, want 429 and 60", blocked.Code, blocked.Header().Get("Retry-After"))
	}
	if code := login("sara@example.com").Code; code != http.StatusUnauthorized {
		t.Errorf("another email: got status %d, want 401", code)
	}
	for key := range limiter.counts {
		if strings.Contains(key, "@") {
			t.Errorf("an email is stored in Redis: %q", key)
		}
	}

	for range perIPLimit {
		login("someone@example.com")
	}
	if code := login("new@example.com").Code; code != http.StatusTooManyRequests {
		t.Errorf("per IP limit: got status %d, want 429", code)
	}

	limiter.err = errors.New("redis is down")
	if code := login("ali@example.com").Code; code != http.StatusUnauthorized {
		t.Errorf("limiter down: got status %d, want the request to go on", code)
	}
}
