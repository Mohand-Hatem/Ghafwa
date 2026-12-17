package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type sampleQuery struct {
	Page     int `form:"page,default=1" binding:"min=1"`
	PageSize int `form:"page_size,default=20" binding:"min=1,max=100"`
}

func TestValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/", func(c *gin.Context) {
		var query sampleQuery
		if err := c.ShouldBindQuery(&query); err != nil {
			Validation(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	testCases := []struct {
		name       string
		query      string
		wantStatus int
		wantCode   string
		wantFields map[string]string
	}{
		{"valid", "?page=2&page_size=50", http.StatusNoContent, "", nil},
		{"defaults", "", http.StatusNoContent, "", nil},
		{"one failed rule", "?page_size=101", http.StatusBadRequest, CodeValidation, map[string]string{"page_size": "must be at most 100"}},
		{"two failed rules", "?page=0&page_size=0", http.StatusBadRequest, CodeValidation, map[string]string{"page": "must be at least 1", "page_size": "must be at least 1"}},
		{"not a number", "?page=abc", http.StatusBadRequest, CodeBadRequest, nil},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/"+testCase.query, nil))

			if recorder.Code != testCase.wantStatus {
				t.Fatalf("got status %d, want %d (%s)", recorder.Code, testCase.wantStatus, recorder.Body.String())
			}
			if testCase.wantCode == "" {
				return
			}
			var body ErrorBody
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not the error shape: %v", err)
			}
			if body.Error.Code != testCase.wantCode {
				t.Errorf("got code %q, want %q", body.Error.Code, testCase.wantCode)
			}
			got := map[string]string{}
			for _, field := range body.Error.Fields {
				got[field.Field] = field.Message
			}
			if len(got) != len(testCase.wantFields) {
				t.Fatalf("got fields %v, want %v", got, testCase.wantFields)
			}
			for name, message := range testCase.wantFields {
				if got[name] != message {
					t.Errorf("field %q: got %q, want %q", name, got[name], message)
				}
			}
		})
	}
}

func TestSnakeCase(t *testing.T) {
	for in, want := range map[string]string{"PageSize": "page_size", "CategoryID": "category_id", "Page": "page"} {
		if got := snakeCase(in); got != want {
			t.Errorf("snakeCase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestErrorResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name       string
		handler    gin.HandlerFunc
		wantStatus int
		wantCode   string
		wantText   string
	}{
		{"bad request", func(c *gin.Context) { BadRequest(c, "invalid id") }, http.StatusBadRequest, CodeBadRequest, "invalid id"},
		{"not found", func(c *gin.Context) { NotFound(c, "product not found") }, http.StatusNotFound, CodeNotFound, "product not found"},
		{"internal", func(c *gin.Context) { Internal(c, errors.New("secret-detail")) }, http.StatusInternalServerError, CodeInternal, "internal server error"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/", testCase.handler)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

			if recorder.Code != testCase.wantStatus {
				t.Errorf("got status %d, want %d", recorder.Code, testCase.wantStatus)
			}
			if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
				t.Errorf("got content type %q, want JSON", contentType)
			}
			var body ErrorBody
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not the error shape: %v", err)
			}
			if body.Error.Code != testCase.wantCode || body.Error.Message != testCase.wantText {
				t.Errorf("got %+v, want code %q and message %q", body.Error, testCase.wantCode, testCase.wantText)
			}
			if strings.Contains(recorder.Body.String(), "secret-detail") {
				t.Error("the internal error leaked to the client")
			}
		})
	}
}
