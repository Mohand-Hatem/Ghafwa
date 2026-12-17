package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakePinger struct{}

func (fakePinger) PingContext(context.Context) error { return nil }

// A panic must still leave an access log line with status 500 and the request id.
// That only works when AccessLog wraps Recovery, which this test pins down.
func TestNewEngine_AccessLogStillRecordsAPanickingRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	router := newEngine(slog.New(slog.NewJSONHandler(&logs, nil)))
	router.GET("/boom", func(c *gin.Context) { panic("boom") })

	request := httptest.NewRequest(http.MethodGet, "/boom", nil)
	request.Header.Set("X-Request-ID", "req-7")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	var accessLine map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err == nil && line["msg"] == "request" {
			accessLine = line
		}
	}
	if accessLine == nil {
		t.Fatalf("no access log line for the panicking request. Logs: %s", logs.String())
	}
	if accessLine["status"] != float64(500) || accessLine["request_id"] != "req-7" {
		t.Errorf("unexpected access log line: %v", accessLine)
	}
}

func TestNewRouter_EveryResponseCarriesARequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil, fakePinger{}, slog.New(slog.DiscardHandler))

	// Even an unknown route (404) must carry the id, so the client can quote it in a bug report.
	for _, path := range []string{"/health", "/no/such/route"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))

		if recorder.Header().Get("X-Request-ID") == "" {
			t.Errorf("GET %s: the response has no X-Request-ID", path)
		}
	}
}

func TestNewRouter_MountsHealthAndModules(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// No request below reaches the database, so a nil *gorm.DB is enough here.
	router := NewRouter(nil, fakePinger{}, slog.New(slog.DiscardHandler))

	testCases := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"health check", "/health", http.StatusOK},
		{"swagger spec for Postman and Apidog", "/swagger/doc.json", http.StatusOK},
		{"swagger UI", "/swagger/index.html", http.StatusOK},
		// 400 (not 404) proves the catalog route exists: the id is rejected before any database call.
		{"catalog products under /api/v1", "/api/v1/products/abc", http.StatusBadRequest},
		{"products are not served without the /api/v1 prefix", "/products/abc", http.StatusNotFound},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, testCase.path, nil)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.wantStatus {
				t.Errorf("GET %s: got status %d, want %d", testCase.path, recorder.Code, testCase.wantStatus)
			}
		})
	}
}
