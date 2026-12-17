package httpx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/logging"
)

// jsonLogger returns a logger that writes JSON lines into the buffer.
func jsonLogger(buffer *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buffer, nil))
}

// logLines decodes every JSON line the logger wrote.
func logLines(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buffer.String()), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("log line is not JSON: %v (%s)", err, raw)
		}
		lines = append(lines, line)
	}
	return lines
}

func newTestEngine(middleware ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware...)
	router.GET("/items/:id", func(c *gin.Context) { c.String(http.StatusOK, RequestIDFrom(c)) })
	router.GET("/missing", func(c *gin.Context) { NotFound(c, "no such item") })
	router.GET("/boom", func(c *gin.Context) { panic("secret-detail") })
	return router
}

func serve(router *gin.Engine, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestRequestID(t *testing.T) {
	router := newTestEngine(RequestID())

	t.Run("a request without an id gets one", func(t *testing.T) {
		recorder := serve(router, http.MethodGet, "/items/1", nil)
		id := recorder.Header().Get(RequestIDHeader)
		if len(id) != 32 {
			t.Errorf("got id %q, want 32 hex characters", id)
		}
		if recorder.Body.String() != id {
			t.Errorf("the handler saw id %q, the response header has %q", recorder.Body.String(), id)
		}
	})

	t.Run("two requests get different ids", func(t *testing.T) {
		first := serve(router, http.MethodGet, "/items/1", nil).Header().Get(RequestIDHeader)
		second := serve(router, http.MethodGet, "/items/1", nil).Header().Get(RequestIDHeader)
		if first == second {
			t.Errorf("both requests got the id %q", first)
		}
	})

	t.Run("a plain id from the client is kept", func(t *testing.T) {
		recorder := serve(router, http.MethodGet, "/items/1", map[string]string{RequestIDHeader: "client-id_42"})
		if got := recorder.Header().Get(RequestIDHeader); got != "client-id_42" {
			t.Errorf("got %q, want the client's id", got)
		}
	})

	t.Run("an unsafe id from the client is replaced", func(t *testing.T) {
		for name, unsafe := range map[string]string{
			"line break":  "abc\nfake log line",
			"spaces":      "has spaces",
			"too long":    strings.Repeat("a", 65),
			"quotes":      `a"b`,
			"only dashes": "../../etc",
		} {
			recorder := serve(router, http.MethodGet, "/items/1", map[string]string{RequestIDHeader: unsafe})
			if got := recorder.Header().Get(RequestIDHeader); got == unsafe || len(got) != 32 {
				t.Errorf("%s: got %q, want a freshly generated id", name, got)
			}
		}
	})
}

func TestRequestID_IsInTheRequestContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestID())
	router.GET("/", func(c *gin.Context) { c.String(http.StatusOK, logging.RequestIDFrom(c.Request.Context())) })

	recorder := serve(router, http.MethodGet, "/", nil)

	id := recorder.Header().Get(RequestIDHeader)
	if id == "" || recorder.Body.String() != id {
		t.Errorf("the context holds %q, the response header has %q", recorder.Body.String(), id)
	}
}

func TestAccessLog(t *testing.T) {
	var buffer bytes.Buffer
	router := newTestEngine(RequestID(), AccessLog(jsonLogger(&buffer)))

	serve(router, http.MethodGet, "/items/42?token=secret-token", map[string]string{RequestIDHeader: "req-1"})
	serve(router, http.MethodGet, "/missing", nil)
	serve(router, http.MethodGet, "/no/such/route", nil)

	lines := logLines(t, &buffer)
	if len(lines) != 3 {
		t.Fatalf("got %d log lines, want 3", len(lines))
	}

	ok := lines[0]
	if ok["method"] != "GET" || ok["status"] != float64(200) || ok["request_id"] != "req-1" || ok["level"] != "INFO" {
		t.Errorf("unexpected line for the 200: %v", ok)
	}
	if ok["route"] != "/items/:id" {
		t.Errorf("got route %v, want the pattern /items/:id and not the raw path", ok["route"])
	}
	if _, hasDuration := ok["duration_ms"]; !hasDuration {
		t.Error("the line has no duration_ms")
	}
	if strings.Contains(buffer.String(), "secret-token") {
		t.Error("the query string reached the log")
	}

	if lines[1]["level"] != "WARN" || lines[1]["status"] != float64(404) {
		t.Errorf("a handled 404 must be logged as WARN: %v", lines[1])
	}
	if lines[2]["route"] != "unmatched" {
		t.Errorf("an unknown path must be logged as unmatched, got %v", lines[2]["route"])
	}
}

func TestRecovery(t *testing.T) {
	var buffer bytes.Buffer
	logger := jsonLogger(&buffer)
	// AccessLog sits outside Recovery, as in the real router, so it still sees the 500.
	router := newTestEngine(RequestID(), AccessLog(logger), Recovery(logger))

	recorder := serve(router, http.MethodGet, "/boom", map[string]string{RequestIDHeader: "req-9"})

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	var body ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Error.Code != CodeInternal {
		t.Errorf("the client must get the shared error shape, got %s", recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "secret-detail") {
		t.Error("the panic message leaked to the client")
	}
	if recorder.Header().Get(RequestIDHeader) != "req-9" {
		t.Error("the response lost its request id")
	}

	var panicLine, accessLine map[string]any
	for _, line := range logLines(t, &buffer) {
		switch line["msg"] {
		case "panic recovered":
			panicLine = line
		case "request":
			accessLine = line
		}
	}
	if panicLine == nil || !strings.Contains(panicLine["panic"].(string), "secret-detail") || panicLine["request_id"] != "req-9" {
		t.Errorf("the panic must be logged with its message and the request id: %v", panicLine)
	}
	if !strings.Contains(panicLine["stack"].(string), "middleware_test.go") {
		t.Error("the logged stack does not point at the code that panicked")
	}
	if accessLine == nil || accessLine["status"] != float64(500) || accessLine["level"] != "ERROR" {
		t.Errorf("the access log must record the 500 as ERROR: %v", accessLine)
	}
}

func TestRecovery_NextRequestStillWorks(t *testing.T) {
	var buffer bytes.Buffer
	router := newTestEngine(Recovery(jsonLogger(&buffer)))

	serve(router, http.MethodGet, "/boom", nil)
	recorder := serve(router, http.MethodGet, "/items/1", nil)

	if recorder.Code != http.StatusOK {
		t.Errorf("after a panic the server must keep serving, got status %d", recorder.Code)
	}
}
