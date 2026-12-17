package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakePinger struct{}

func (fakePinger) PingContext(context.Context) error { return nil }

func TestNewRouter_MountsHealthAndModules(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// No request below reaches the database, so a nil *gorm.DB is enough here.
	router := NewRouter(nil, fakePinger{})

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
