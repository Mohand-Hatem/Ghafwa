package e2e

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	docs "github.com/Mohand-Hatem/ghafwa/docs/swagger"
	"github.com/Mohand-Hatem/ghafwa/internal/app"
)

type fakePinger struct{}

func (fakePinger) PingContext(context.Context) error { return nil }

var ginParameter = regexp.MustCompile(`:([A-Za-z_]+)`)

// TestSwaggerDocsMatchTheRoutes fails when an endpoint is added, changed or removed
// without running `go generate ./...`, so the docs imported into Postman cannot go stale.
func TestSwaggerDocsMatchTheRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := app.NewRouter(nil, fakePinger{}, slog.New(slog.DiscardHandler))

	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(docs.SwaggerInfo.ReadDoc()), &spec); err != nil {
		t.Fatalf("the generated swagger spec is not valid JSON: %v", err)
	}

	routed := map[string]bool{}
	for _, route := range router.Routes() {
		if strings.HasPrefix(route.Path, "/swagger") {
			continue // the docs page itself is not part of the API
		}
		// Gin writes /products/:id, Swagger writes /products/{id}.
		path := ginParameter.ReplaceAllString(route.Path, "{$1}")
		key := strings.ToLower(route.Method) + " " + path
		routed[key] = true

		if _, documented := spec.Paths[path][strings.ToLower(route.Method)]; !documented {
			t.Errorf("%s %s has no Swagger docs: add @ comments and run go generate ./...", route.Method, path)
		}
	}

	for path, methods := range spec.Paths {
		for method := range methods {
			if !routed[method+" "+path] {
				t.Errorf("Swagger documents %s %s but the router has no such route: run go generate ./...", strings.ToUpper(method), path)
			}
		}
	}
}
