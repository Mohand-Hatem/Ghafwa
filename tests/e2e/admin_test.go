package e2e

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestAdminManagesTheCatalog(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := newRouter(t, db, sqlDB, slog.New(slog.DiscardHandler))

	call := func(method, path, token, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("%s %s: got status %d, want %d: %s", method, path, recorder.Code, want, recorder.Body)
		}
		return recorder
	}
	// signIn makes an account with the role and returns its access token.
	signIn := func(email, role string) string {
		t.Helper()
		account := `{"name":"X","email":"` + email + `","password":"a good password"}`
		call(http.MethodPost, "/auth/register", "", account, http.StatusCreated)
		if err := db.Exec("UPDATE users SET role = ? WHERE email = ?", role, email).Error; err != nil {
			t.Fatal(err)
		}
		var session session
		decode(t, call(http.MethodPost, "/auth/login", "", account, http.StatusOK), &session)
		return session.AccessToken
	}
	admin := signIn("admin@example.com", "admin")
	assistant := signIn("assistant@example.com", "assistant")
	customer := signIn("customer@example.com", "customer")

	mattresses := `{"name_en":"Mattresses","name_ar":"مراتب","slug":"mattresses"}`
	call(http.MethodPost, "/admin/categories", "", mattresses, http.StatusUnauthorized)
	call(http.MethodPost, "/admin/categories", customer, mattresses, http.StatusForbidden)
	call(http.MethodPost, "/admin/categories", assistant, mattresses, http.StatusForbidden)
	call(http.MethodGet, "/admin/products", customer, "", http.StatusForbidden)
	call(http.MethodGet, "/admin/products", assistant, "", http.StatusOK)

	var category catalog.Category
	decode(t, call(http.MethodPost, "/admin/categories", admin, mattresses, http.StatusCreated), &category)
	call(http.MethodPost, "/admin/categories", admin, mattresses, http.StatusConflict)
	call(http.MethodPost, "/admin/categories", admin, `{"name_en":"X","name_ar":"س","slug":"Bad Slug"}`, http.StatusBadRequest)
	call(http.MethodPost, "/admin/categories", admin, `{"name_en":"X","name_ar":"س","slug":"x","image_url":"javascript:alert(1)"}`, http.StatusBadRequest)

	categoryPath := "/admin/categories/" + strconv.Itoa(category.ID)
	decode(t, call(http.MethodPatch, categoryPath, admin, `{"name_ar":"المراتب","slug":"other"}`, http.StatusOK), &category)
	if category.NameAr != "المراتب" || category.NameEn != "Mattresses" || category.Slug != "mattresses" {
		t.Errorf("unexpected category after the change: %+v", category)
	}
	call(http.MethodPatch, "/admin/categories/999", admin, `{"name_en":"Y"}`, http.StatusNotFound)

	// A product with a key the category does not allow is rejected, field by field.
	id := strconv.Itoa(category.ID)
	bad := call(http.MethodPost, "/admin/products", admin,
		`{"category_id":`+id+`,"name_en":"A","name_ar":"أ","specs":{"color":"red"}}`, http.StatusBadRequest)
	if !strings.Contains(bad.Body.String(), "specs.color") {
		t.Errorf("the wrong key is not named: %s", bad.Body)
	}
	call(http.MethodPost, "/admin/products", admin, `{"category_id":999,"name_en":"A","name_ar":"أ"}`, http.StatusBadRequest)
	call(http.MethodPost, "/admin/products", admin, `{"category_id":`+id+`,"name_en":"  ","name_ar":"أ"}`, http.StatusBadRequest)

	var product struct {
		ID       int             `json:"id"`
		NameEn   string          `json:"name_en"`
		NameAr   string          `json:"name_ar"`
		Specs    catalog.JSONMap `json:"specs"`
		IsActive bool            `json:"is_active"`
	}
	decode(t, call(http.MethodPost, "/admin/products", admin,
		`{"category_id":`+id+`,"name_en":"Comfort","name_ar":"كومفورت","specs":{"firmness":"soft"}}`, http.StatusCreated), &product)
	if product.IsActive {
		t.Error("a new product must be hidden")
	}
	public := "/products/" + strconv.Itoa(product.ID)
	path := "/admin" + public
	call(http.MethodGet, public, "", "", http.StatusNotFound)
	call(http.MethodPatch, path, admin, `{"is_active":true}`, http.StatusBadRequest) // nothing to sell yet

	variantBody := `{"sku":"MAT-C-120","options":{"size":"120x200","height_cm":25},"price_in_piasters":850000,"stock_quantity":10}`
	call(http.MethodPost, path+"/variants", assistant, variantBody, http.StatusForbidden)
	var variant struct {
		ID       int    `json:"id"`
		SKU      string `json:"sku"`
		Price    int64  `json:"price_in_piasters"`
		Stock    int    `json:"stock_quantity"`
		IsActive bool   `json:"is_active"`
	}
	decode(t, call(http.MethodPost, path+"/variants", admin, variantBody, http.StatusCreated), &variant)
	call(http.MethodPost, path+"/variants", admin, variantBody, http.StatusConflict)                                             // same sku
	call(http.MethodPost, path+"/variants", admin, strings.Replace(variantBody, "MAT-C-120", "MAT-C-2", 1), http.StatusConflict) // same options
	call(http.MethodPost, path+"/variants", admin, `{"sku":"bad sku","options":{},"price_in_piasters":0}`, http.StatusBadRequest)
	call(http.MethodPost, path+"/variants", admin, `{"sku":"OK-1","options":{"size":"1x1"},"price_in_piasters":5}`, http.StatusBadRequest)
	call(http.MethodPost, "/admin/products/999/variants", admin, variantBody, http.StatusNotFound)
	decode(t, call(http.MethodPatch, path, admin, `{"is_active":true}`, http.StatusOK), &product)
	call(http.MethodGet, public, "", "", http.StatusOK)

	// Changing one field leaves the others, including is_active.
	decode(t, call(http.MethodPatch, path, admin, `{"name_en":"Comfort Plus"}`, http.StatusOK), &product)
	if product.NameEn != "Comfort Plus" || product.NameAr != "كومفورت" || !product.IsActive || product.Specs["firmness"] != "soft" {
		t.Errorf("unexpected product after the change: %+v", product)
	}
	call(http.MethodPatch, path, admin, `{"specs":{"firmness":"rock"}}`, http.StatusBadRequest)
	call(http.MethodPatch, "/admin/products/999", admin, `{"name_en":"Y"}`, http.StatusNotFound)

	// The assistant changes price and stock, and nothing else.
	variantPath := "/admin/variants/" + strconv.Itoa(variant.ID)
	stockPath := variantPath + "/price-stock"
	call(http.MethodPatch, variantPath, assistant, `{"is_active":false}`, http.StatusForbidden)
	call(http.MethodPatch, stockPath, customer, `{"stock_change":1}`, http.StatusForbidden)
	decode(t, call(http.MethodPatch, stockPath, assistant, `{"price_in_piasters":900000,"stock_change":-4}`, http.StatusOK), &variant)
	if variant.Price != 900000 || variant.Stock != 6 {
		t.Errorf("got price %d and stock %d, want 900000 and 6", variant.Price, variant.Stock)
	}
	call(http.MethodPatch, stockPath, assistant, `{"stock_change":-7,"price_in_piasters":1}`, http.StatusBadRequest)
	call(http.MethodPatch, stockPath, assistant, `{}`, http.StatusBadRequest)
	call(http.MethodPatch, "/admin/variants/999/price-stock", assistant, `{"stock_change":1}`, http.StatusNotFound)

	// Changes made at the same moment must all count.
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			request := httptest.NewRequest(http.MethodPatch, "/api/v1"+stockPath, strings.NewReader(`{"stock_change":1}`))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Authorization", "Bearer "+assistant)
			router.ServeHTTP(httptest.NewRecorder(), request)
		})
	}
	group.Wait()
	decode(t, call(http.MethodPatch, stockPath, assistant, `{"stock_change":1}`, http.StatusOK), &variant)
	if variant.Stock != 27 || variant.Price != 900000 { // 6 + 20 + 1; the rejected change wrote nothing
		t.Errorf("got stock %d and price %d, want 27 and 900000", variant.Stock, variant.Price)
	}

	// Hiding the last active variant hides the product.
	decode(t, call(http.MethodPatch, variantPath, admin, `{"is_active":false}`, http.StatusOK), &variant)
	if variant.IsActive {
		t.Error("the variant is still active")
	}
	call(http.MethodGet, public, "", "", http.StatusNotFound)
	call(http.MethodPatch, path, admin, `{"is_active":true}`, http.StatusBadRequest)
	call(http.MethodPatch, variantPath, admin, `{"is_active":true}`, http.StatusOK)
	call(http.MethodGet, public, "", "", http.StatusNotFound) // showing the product again is a separate decision
	call(http.MethodPatch, path, admin, `{"is_active":true}`, http.StatusOK)

	// Hidden again: gone for customers, still listed for the admin.
	call(http.MethodPatch, path, admin, `{"is_active":false}`, http.StatusOK)
	call(http.MethodGet, public, "", "", http.StatusNotFound)
	if body := call(http.MethodGet, "/admin/products", admin, "", http.StatusOK).Body.String(); !strings.Contains(body, "Comfort Plus") {
		t.Errorf("the admin list misses the hidden product: %s", body)
	}
}

// The query string reaches the database, and bad values are refused.
func TestProductSearchParameters(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := newRouter(t, db, sqlDB, slog.New(slog.DiscardHandler))

	ok := "/api/v1/products?q=%D9%85%D8%B1%D8%AA%D8%A8%D9%87&size=160x200&min_price=0&max_price=100&sort=price_asc"
	for path, want := range map[string]int{
		ok:                                 http.StatusOK,
		"/api/v1/products?sort=name":       http.StatusBadRequest,
		"/api/v1/products?min_price=-1":    http.StatusBadRequest,
		"/api/v1/products?min_price=cheap": http.StatusBadRequest,
		"/api/v1/products?q=" + strings.Repeat("a", 101):     http.StatusBadRequest,
		"/api/v1/products?q=%27%3B+DROP+TABLE+products%3B--": http.StatusOK,
	} {
		if recorder := get(t, router, path); recorder.Code != want {
			t.Errorf("%s: got status %d, want %d: %s", path, recorder.Code, want, recorder.Body)
		}
	}
}
