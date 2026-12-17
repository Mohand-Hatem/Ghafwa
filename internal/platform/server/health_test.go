package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakePinger struct{ err error }

func (f fakePinger) PingContext(context.Context) error { return f.err }

func TestHealthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{"database is up", nil, http.StatusOK, `"database":"ok"`},
		{"database is down", errors.New("connection refused"), http.StatusServiceUnavailable, `"database":"down"`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/health", HealthHandler(fakePinger{err: testCase.pingErr}))

			request := httptest.NewRequest(http.MethodGet, "/health", nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.wantStatus {
				t.Errorf("got status %d, want %d", recorder.Code, testCase.wantStatus)
			}
			if !strings.Contains(recorder.Body.String(), testCase.wantBody) {
				t.Errorf("got body %s, want it to contain %s", recorder.Body.String(), testCase.wantBody)
			}
		})
	}
}
