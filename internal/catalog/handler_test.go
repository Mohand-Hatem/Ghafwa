package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	NewProductHandler().RegisterRoutes(api)
	NewCategoryHandler().RegisterRoutes(api)
	return router
}

func TestGetProductByID_StatusCodes(t *testing.T) {
	router := newTestRouter()

	testCases := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"existing product", "/api/v1/products/1", http.StatusOK},
		{"product not found", "/api/v1/products/99", http.StatusNotFound},
		{"invalid product id", "/api/v1/products/abc", http.StatusBadRequest},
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

func TestGetProductByID_ReturnsVariants(t *testing.T) {
	router := newTestRouter()

	request := httptest.NewRequest(http.MethodGet, "/api/v1/products/1", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	var product Product
	if err := json.Unmarshal(recorder.Body.Bytes(), &product); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}

	if product.Name != "Ghafwa Comfort" {
		t.Errorf("got name %q, want %q", product.Name, "Ghafwa Comfort")
	}
	if len(product.Variants) != 2 {
		t.Fatalf("got %d variants, want 2", len(product.Variants))
	}
	if product.Variants[0].PriceInPiasters != 850000 {
		t.Errorf("got price %d, want 850000", product.Variants[0].PriceInPiasters)
	}
}

func TestListProducts_FilterByCategory(t *testing.T) {
	router := newTestRouter()

	testCases := []struct {
		name             string
		path             string
		wantStatus       int
		wantProductCount int
	}{
		{"no filter returns all products", "/api/v1/products", http.StatusOK, 2},
		{"mattresses category", "/api/v1/products?category_id=1", http.StatusOK, 1},
		{"category without products", "/api/v1/products?category_id=3", http.StatusOK, 0},
		{"category that does not exist", "/api/v1/products?category_id=99", http.StatusOK, 0},
		{"invalid category id", "/api/v1/products?category_id=abc", http.StatusBadRequest, 0},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, testCase.path, nil)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != testCase.wantStatus {
				t.Fatalf("GET %s: got status %d, want %d", testCase.path, recorder.Code, testCase.wantStatus)
			}
			if testCase.wantStatus != http.StatusOK {
				return
			}

			var products []Product
			if err := json.Unmarshal(recorder.Body.Bytes(), &products); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}
			if len(products) != testCase.wantProductCount {
				t.Errorf("GET %s: got %d products, want %d", testCase.path, len(products), testCase.wantProductCount)
			}
			// An empty result must be [] and not null.
			if testCase.wantProductCount == 0 && strings.TrimSpace(recorder.Body.String()) != "[]" {
				t.Errorf("GET %s: got body %s, want []", testCase.path, recorder.Body.String())
			}
		})
	}
}
