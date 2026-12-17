package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestWithRequestID(t *testing.T) {
	logLine := func(t *testing.T, log func(*slog.Logger)) string {
		t.Helper()
		var out bytes.Buffer
		log(slog.New(WithRequestID(slog.NewJSONHandler(&out, nil))))
		return out.String()
	}

	t.Run("adds the id found in the context", func(t *testing.T) {
		ctx := ContextWithRequestID(context.Background(), "ab12")
		out := logLine(t, func(l *slog.Logger) { l.InfoContext(ctx, "hello") })
		if !strings.Contains(out, `"request_id":"ab12"`) {
			t.Errorf("request_id missing: %s", out)
		}
	})

	t.Run("adds nothing without an id", func(t *testing.T) {
		out := logLine(t, func(l *slog.Logger) { l.InfoContext(context.Background(), "hello") })
		if strings.Contains(out, "request_id") {
			t.Errorf("unexpected request_id: %s", out)
		}
	})

	t.Run("does not repeat an id logged by hand", func(t *testing.T) {
		ctx := ContextWithRequestID(context.Background(), "ab12")
		out := logLine(t, func(l *slog.Logger) { l.InfoContext(ctx, "hello", "request_id", "ab12") })
		if n := strings.Count(out, "request_id"); n != 1 {
			t.Errorf("request_id appears %d times: %s", n, out)
		}
	})

	t.Run("still adds the id after logger.With", func(t *testing.T) {
		ctx := ContextWithRequestID(context.Background(), "ab12")
		out := logLine(t, func(l *slog.Logger) { l.With("module", "catalog").InfoContext(ctx, "hello") })
		if !strings.Contains(out, `"request_id":"ab12"`) {
			t.Errorf("request_id lost after With: %s", out)
		}
	})
}

// captureStdout runs fn and returns what it wrote to stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	defer func() { os.Stdout = original }()

	fn()
	_ = writer.Close()
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}

func TestNew(t *testing.T) {
	t.Run("json format writes one JSON object per line", func(t *testing.T) {
		out := captureStdout(t, func() { New("json").Info("hello", "key", "value") })

		var line map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &line); err != nil {
			t.Fatalf("output is not JSON: %v (%s)", err, out)
		}
		if line["msg"] != "hello" || line["key"] != "value" {
			t.Errorf("unexpected line: %v", line)
		}
	})

	for _, format := range []string{"text", "", "anything-else"} {
		t.Run("format "+format+" writes readable text", func(t *testing.T) {
			out := captureStdout(t, func() { New(format).Info("hello", "key", "value") })

			if !strings.Contains(out, "msg=hello") || !strings.Contains(out, "key=value") {
				t.Errorf("not the text format: %q", out)
			}
		})
	}
}
