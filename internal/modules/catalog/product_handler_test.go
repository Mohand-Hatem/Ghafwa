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

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

// fakeProductReader is a stand-in for the store. It remembers how it was called.
type fakeProductReader struct {
	products  []Product
	total     int
	err       error
	called    bool
	gotFilter ProductFilter
}

func (f *fakeProductReader) ListProducts(_ context.Context, filter ProductFilter) ([]Product, int, error) {
	f.called = true
	f.gotFilter = filter
	return f.products, f.total, f.err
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
		ID: 1, CategoryID: 1, NameEn: "Ghafwa Comfort", IsActive: true,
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

func decodeError(t *testing.T, recorder *httptest.ResponseRecorder) httpx.ErrorDetail {
	t.Helper()
	var body httpx.ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not the error shape: %v (%s)", err, recorder.Body.String())
	}
	return body.Error
}

func TestListProducts_TurnsTheQueryIntoAStoreFilter(t *testing.T) {
	testCases := []struct {
		name       string
		path       string
		wantFilter ProductFilter
	}{
		{"defaults: first page of 20", "/api/v1/products", ProductFilter{Limit: 20, Offset: 0}},
		{"category filter", "/api/v1/products?category_id=7", ProductFilter{CategoryID: intPointer(7), Limit: 20, Offset: 0}},
		{"third page of 10", "/api/v1/products?page=3&page_size=10", ProductFilter{Limit: 10, Offset: 20}},
		{"largest page size", "/api/v1/products?page_size=100", ProductFilter{Limit: 100, Offset: 0}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			reader := &fakeProductReader{products: []Product{comfortMattress()}, total: 1}

			recorder := get(newProductTestRouter(reader), testCase.path)

			if recorder.Code != http.StatusOK {
				t.Fatalf("got status %d, want %d", recorder.Code, http.StatusOK)
			}
			got := reader.gotFilter
			sameCategory := (got.CategoryID == nil) == (testCase.wantFilter.CategoryID == nil) &&
				(got.CategoryID == nil || *got.CategoryID == *testCase.wantFilter.CategoryID)
			if !sameCategory || got.Limit != testCase.wantFilter.Limit || got.Offset != testCase.wantFilter.Offset {
				t.Errorf("store got %+v, want %+v", got, testCase.wantFilter)
			}
		})
	}
}

func TestListProducts_ResponseHasThePageAndTheTotal(t *testing.T) {
	reader := &fakeProductReader{products: []Product{comfortMattress()}, total: 41}

	recorder := get(newProductTestRouter(reader), "/api/v1/products?page=2&page_size=5")

	var list ProductList
	if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if list.Page != 2 || list.PageSize != 5 || list.Total != 41 || len(list.Items) != 1 {
		t.Errorf("unexpected list: page=%d page_size=%d total=%d items=%d", list.Page, list.PageSize, list.Total, len(list.Items))
	}
}

func TestListProducts_RejectsBadInputBeforeTheStore(t *testing.T) {
	testCases := []struct {
		name      string
		query     string
		wantCode  string
		wantField string // empty when the error does not name a field
	}{
		{"page zero", "page=0", httpx.CodeValidation, "page"},
		{"negative page", "page=-1", httpx.CodeValidation, "page"},
		{"page too large", "page=100001", httpx.CodeValidation, "page"},
		{"page size zero", "page_size=0", httpx.CodeValidation, "page_size"},
		{"page size over the limit", "page_size=101", httpx.CodeValidation, "page_size"},
		{"category zero", "category_id=0", httpx.CodeValidation, "category_id"},
		{"category is not a number", "category_id=abc", httpx.CodeBadRequest, ""},
		{"page is not a number", "page=abc", httpx.CodeBadRequest, ""},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			reader := &fakeProductReader{}

			recorder := get(newProductTestRouter(reader), "/api/v1/products?"+testCase.query)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if reader.called {
				t.Error("the store must not be called with invalid input")
			}
			detail := decodeError(t, recorder)
			if detail.Code != testCase.wantCode {
				t.Errorf("got code %q, want %q", detail.Code, testCase.wantCode)
			}
			if testCase.wantField != "" && (len(detail.Fields) != 1 || detail.Fields[0].Field != testCase.wantField) {
				t.Errorf("got fields %+v, want exactly the field %q", detail.Fields, testCase.wantField)
			}
		})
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
		wantCode   string // error code in the body, empty for a success
	}{
		{"existing product", "/api/v1/products/1", http.StatusOK, ""},
		{"product not found", "/api/v1/products/99", http.StatusNotFound, httpx.CodeNotFound},
		{"invalid product id", "/api/v1/products/abc", http.StatusBadRequest, httpx.CodeBadRequest},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			reader := &fakeProductReader{products: []Product{comfortMattress()}}

			recorder := get(newProductTestRouter(reader), testCase.path)

			if recorder.Code != testCase.wantStatus {
				t.Errorf("GET %s: got status %d, want %d", testCase.path, recorder.Code, testCase.wantStatus)
			}
			if testCase.wantCode != "" && decodeError(t, recorder).Code != testCase.wantCode {
				t.Errorf("got body %s, want error code %q", recorder.Body.String(), testCase.wantCode)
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
	if product.NameEn != "Ghafwa Comfort" || product.Specs["firmness"] != "medium" {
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
