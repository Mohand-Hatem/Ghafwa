// Package e2e tests the API from the outside, the way Postman does:
// real router, real PostgreSQL test database, real HTTP requests.
package e2e

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func get(t *testing.T, router http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func decode(t *testing.T, recorder *httptest.ResponseRecorder, into any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), into); err != nil {
		t.Fatalf("response is not the expected JSON (%v): %s", err, recorder.Body.String())
	}
}

// TestCatalogBrowsingFlow follows a customer: see the categories, open one,
// look at a product, pick a size, and hit the cases that must not work.
func TestCatalogBrowsingFlow(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := newRouter(t, db, sqlDB, slog.New(slog.DiscardHandler))

	// The shop already has data: a mattress with two sizes, and a product that was discontinued.
	mattresses := catalog.Category{NameEn: "Mattresses", NameAr: "Mattresses", Slug: "mattresses"}
	pillows := catalog.Category{NameEn: "Pillows", NameAr: "Pillows", Slug: "pillows"}
	for _, category := range []*catalog.Category{&mattresses, &pillows} {
		if err := db.Create(category).Error; err != nil {
			t.Fatalf("insert category: %v", err)
		}
	}
	comfort := catalog.Product{
		CategoryID: mattresses.ID, NameEn: "Ghafwa Comfort", IsActive: true,
		Specs: catalog.JSONMap{"type": "spring", "firmness": "medium"},
		Variants: []catalog.ProductVariant{
			{SKU: "MAT-COMF-120", Options: catalog.JSONMap{"size": "120x200"}, PriceInPiasters: 850000, StockQuantity: 5, IsActive: true},
			{SKU: "MAT-COMF-160", Options: catalog.JSONMap{"size": "160x200"}, PriceInPiasters: 1150000, StockQuantity: 0, IsActive: true},
		},
	}
	discontinued := catalog.Product{CategoryID: mattresses.ID, NameEn: "Old Mattress", IsActive: false}
	for _, product := range []*catalog.Product{&comfort, &discontinued} {
		if err := db.Create(product).Error; err != nil {
			t.Fatalf("insert product: %v", err)
		}
	}
	image := catalog.ProductImage{ProductID: comfort.ID, URL: "https://example.com/comfort.jpg", AltTextEn: "Ghafwa Comfort"}
	if err := db.Create(&image).Error; err != nil {
		t.Fatalf("insert image: %v", err)
	}

	t.Run("the health check sees the database", func(t *testing.T) {
		recorder := get(t, router, "/health")
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"database":"ok"`) {
			t.Errorf("got %d %s", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("the customer sees the categories", func(t *testing.T) {
		recorder := get(t, router, "/api/v1/categories")
		var categories []catalog.Category
		decode(t, recorder, &categories)
		if recorder.Code != http.StatusOK || len(categories) != 2 || categories[0].Slug != "mattresses" {
			t.Errorf("got %d %+v", recorder.Code, categories)
		}
	})

	t.Run("a category lists only its active products", func(t *testing.T) {
		recorder := get(t, router, "/api/v1/products?category_id="+strconv.Itoa(mattresses.ID))
		var list catalog.ProductList
		decode(t, recorder, &list)
		if len(list.Items) != 1 || list.Items[0].NameEn != "Ghafwa Comfort" || list.Total != 1 {
			t.Errorf("got %+v, want only Ghafwa Comfort and total 1 (the discontinued product must be hidden)", list)
		}
		if list.Page != 1 || list.PageSize != 20 {
			t.Errorf("got page %d and page_size %d, want the defaults 1 and 20", list.Page, list.PageSize)
		}
	})

	t.Run("a category without products gives an empty page", func(t *testing.T) {
		recorder := get(t, router, "/api/v1/products?category_id="+strconv.Itoa(pillows.ID))
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"items":[]`) || !strings.Contains(recorder.Body.String(), `"total":0`) {
			t.Errorf("got %d %s, want 200 with items [] and total 0", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("pages split the list and keep the total", func(t *testing.T) {
		// Two active products in total: Ghafwa Comfort and a second one created here.
		extra := catalog.Product{CategoryID: mattresses.ID, NameEn: "Ghafwa Premium", IsActive: true}
		if err := db.Create(&extra).Error; err != nil {
			t.Fatalf("insert product: %v", err)
		}
		defer db.Delete(&extra)

		first := get(t, router, "/api/v1/products?page=1&page_size=1")
		second := get(t, router, "/api/v1/products?page=2&page_size=1")
		beyond := get(t, router, "/api/v1/products?page=3&page_size=1")

		var firstList, secondList, beyondList catalog.ProductList
		decode(t, first, &firstList)
		decode(t, second, &secondList)
		decode(t, beyond, &beyondList)

		if len(firstList.Items) != 1 || len(secondList.Items) != 1 || firstList.Items[0].ID == secondList.Items[0].ID {
			t.Errorf("pages 1 and 2 must each hold a different product: %+v %+v", firstList.Items, secondList.Items)
		}
		if firstList.Total != 2 || secondList.Total != 2 || beyondList.Total != 2 {
			t.Errorf("the total must stay 2 on every page, got %d %d %d", firstList.Total, secondList.Total, beyondList.Total)
		}
		if len(beyondList.Items) != 0 {
			t.Errorf("page 3 must be empty, got %+v", beyondList.Items)
		}
	})

	t.Run("the product page shows sizes, prices, stock and images", func(t *testing.T) {
		recorder := get(t, router, "/api/v1/products/"+strconv.Itoa(comfort.ID))
		var product catalog.Product
		decode(t, recorder, &product)

		if recorder.Code != http.StatusOK || len(product.Variants) != 2 || len(product.Images) != 1 {
			t.Fatalf("got %d %+v", recorder.Code, product)
		}
		small, large := product.Variants[0], product.Variants[1]
		if small.Options["size"] != "120x200" || small.PriceInPiasters != 850000 || small.StockQuantity != 5 {
			t.Errorf("unexpected 120x200 variant: %+v", small)
		}
		if large.Options["size"] != "160x200" || large.StockQuantity != 0 {
			t.Errorf("the out-of-stock 160x200 variant must still be listed with stock 0: %+v", large)
		}
		if product.Specs["firmness"] != "medium" {
			t.Errorf("unexpected specs: %v", product.Specs)
		}
	})

	t.Run("a discontinued product is not found", func(t *testing.T) {
		recorder := get(t, router, "/api/v1/products/"+strconv.Itoa(discontinued.ID))
		if recorder.Code != http.StatusNotFound {
			t.Errorf("got %d, want %d", recorder.Code, http.StatusNotFound)
		}
	})

	t.Run("bad input is rejected", func(t *testing.T) {
		for _, path := range []string{"/api/v1/products/abc", "/api/v1/products?category_id=abc", "/api/v1/products?page=0"} {
			if recorder := get(t, router, path); recorder.Code != http.StatusBadRequest {
				t.Errorf("GET %s: got %d, want %d", path, recorder.Code, http.StatusBadRequest)
			}
		}
	})

	t.Run("a too large page size says which field is wrong", func(t *testing.T) {
		recorder := get(t, router, "/api/v1/products?page_size=1000")
		var body httpx.ErrorBody
		decode(t, recorder, &body)
		if recorder.Code != http.StatusBadRequest || body.Error.Code != httpx.CodeValidation ||
			len(body.Error.Fields) != 1 || body.Error.Fields[0].Field != "page_size" {
			t.Errorf("got %d %s, want 400 validation_failed naming page_size", recorder.Code, recorder.Body.String())
		}
	})
}
