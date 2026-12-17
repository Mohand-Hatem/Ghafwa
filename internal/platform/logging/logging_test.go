package logging

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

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
