package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeProductReader is a stand-in for the store. It remembers how it was called.
type fakeProductReader struct {
	products      []Product
	err           error
	called        bool
	gotCategoryID *int
}

func (f *fakeProductReader) ListProducts(_ context.Context, categoryID *int) ([]Product, error) {
	f.called = true
	f.gotCategoryID = categoryID
	return f.products, f.err
}

func (f *fakeProductReader) GetProduct(_ context.Context, id int) (Product, error) {
	f.called = true
	if f.err != nil {
		return Product{}, f.err
	}
	for _, product := range f.products {
		if product.ID == id {
			return product, nil
		}
	}
	return Product{}, ErrNotFound
}

func comfortMattress() Product {
	return Product{
		ID: 1, CategoryID: 1, Name: "Ghafwa Comfort", IsActive: true,
		Specs: JSONMap{"firmness": "medium"},
		Variants: []ProductVariant{
			{ID: 1, ProductID: 1, SKU: "MAT-COMF-120", Options: JSONMap{"size": "120x200"}, PriceInPiasters: 850000, StockQuantity: 5, IsActive: true},
			{ID: 2, ProductID: 1, SKU: "MAT-COMF-160", Options: JSONMap{"size": "160x200"}, PriceInPiasters: 1150000, IsActive: true},
		},
	}
}

func newProductTestRouter(reader productReader) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	newProductHandler(reader).registerRoutes(router.Group("/api/v1"))
	return router
}

func get(router *gin.Engine, path string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestListProducts_PassesTheCategoryFilterToTheStore(t *testing.T) {
	testCases := []struct {
		name         string
		path         string
		wantCategory *int
	}{
		{"no filter", "/api/v1/products", nil},
		{"category 1", "/api/v1/products?category_id=1", intPointer(1)},
		{"category 7", "/api/v1/products?category_id=7", intPointer(7)},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			reader := &fakeProductReader{products: []Product{comfortMattress()}}

			recorder := get(newProductTestRouter(reader), testCase.path)

			if recorder.Code != http.StatusOK {
				t.Fatalf("got status %d, want %d", recorder.Code, http.StatusOK)
			}
			switch {
			case testCase.wantCategory == nil && reader.gotCategoryID != nil:
				t.Errorf("store got category %d, want no filter", *reader.gotCategoryID)
			case testCase.wantCategory != nil && (reader.gotCategoryID == nil || *reader.gotCategoryID != *testCase.wantCategory):
				t.Errorf("store got category %v, want %d", reader.gotCategoryID, *testCase.wantCategory)
			}
		})
	}
}

func TestListProducts_InvalidCategoryIDIsRejectedBeforeTheStore(t *testing.T) {
	reader := &fakeProductReader{}

	recorder := get(newProductTestRouter(reader), "/api/v1/products?category_id=abc")

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if reader.called {
		t.Error("the store must not be called with an invalid category id")
	}
}

func TestProductEndpoints_StoreErrorIsHiddenFromTheClient(t *testing.T) {
	for _, path := range []string{"/api/v1/products", "/api/v1/products/1"} {
		t.Run(path, func(t *testing.T) {
			reader := &fakeProductReader{err: errors.New("relation products: secret-detail")}

			recorder := get(newProductTestRouter(reader), path)

			if recorder.Code != http.StatusInternalServerError {
				t.Fatalf("got status %d, want %d", recorder.Code, http.StatusInternalServerError)
			}
			if strings.Contains(recorder.Body.String(), "secret-detail") {
				t.Errorf("the internal error leaked to the client: %s", recorder.Body.String())
			}
		})
	}
}

func TestGetProductByID_StatusCodes(t *testing.T) {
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
			reader := &fakeProductReader{products: []Product{comfortMattress()}}

			recorder := get(newProductTestRouter(reader), testCase.path)

			if recorder.Code != testCase.wantStatus {
				t.Errorf("GET %s: got status %d, want %d", testCase.path, recorder.Code, testCase.wantStatus)
			}
		})
	}
}

func TestGetProductByID_ResponseShape(t *testing.T) {
	reader := &fakeProductReader{products: []Product{comfortMattress()}}

	recorder := get(newProductTestRouter(reader), "/api/v1/products/1")

	var product Product
	if err := json.Unmarshal(recorder.Body.Bytes(), &product); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if product.Name != "Ghafwa Comfort" || product.Specs["firmness"] != "medium" {
		t.Errorf("unexpected product: %+v", product)
	}
	if len(product.Variants) != 2 || product.Variants[0].Options["size"] != "120x200" {
		t.Errorf("unexpected variants: %+v", product.Variants)
	}

	// Internal columns must not become part of the public API.
	for _, internalField := range []string{"is_active", "product_id", "created_at", "updated_at"} {
		if strings.Contains(recorder.Body.String(), internalField) {
			t.Errorf("the response exposes the internal field %q", internalField)
		}
	}
}

func intPointer(value int) *int { return &value }
