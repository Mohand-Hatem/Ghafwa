package e2e

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/modules/cart"
	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestCustomerUsesTheCart(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := newRouter(t, db, sqlDB, slog.New(slog.DiscardHandler))

	insert := func(sql string, args ...any) int {
		t.Helper()
		var id int
		if err := db.Raw(sql+" RETURNING id", args...).Scan(&id).Error; err != nil {
			t.Fatalf("insert: %v", err)
		}
		return id
	}
	category := insert("INSERT INTO categories (name_en, name_ar, slug) VALUES ('c', 'c', 'c')")
	product := insert("INSERT INTO products (category_id, name_en, name_ar) VALUES (?, 'Comfort', 'كومفورت')", category)
	variant := insert("INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES (?, 'C-1', '{\"size\":\"120x200\"}', 1000, 3)", product)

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
	register := func(email string) string {
		t.Helper()
		account := `{"name":"X","email":"` + email + `","password":"a good password"}`
		var session session
		decode(t, call(http.MethodPost, "/auth/register", "", account, http.StatusCreated), &session)
		return session.AccessToken
	}
	view := func(token string) cart.Cart {
		t.Helper()
		var got cart.Cart
		decode(t, call(http.MethodGet, "/cart", token, "", http.StatusOK), &got)
		return got
	}
	mine, other := register("a@example.com"), register("b@example.com")
	item := "/cart/items/" + strconv.Itoa(variant)

	call(http.MethodGet, "/cart", "", "", http.StatusUnauthorized)
	call(http.MethodPut, item, "", `{"quantity":1}`, http.StatusUnauthorized)

	call(http.MethodPut, item, mine, `{"quantity":0}`, http.StatusBadRequest)
	call(http.MethodPut, item, mine, `{"quantity":11}`, http.StatusBadRequest)
	call(http.MethodPut, item, mine, `{"quantity":4}`, http.StatusConflict)
	call(http.MethodPut, "/cart/items/999999", mine, `{"quantity":1}`, http.StatusNotFound)
	call(http.MethodPut, "/cart/items/abc", mine, `{"quantity":1}`, http.StatusBadRequest)

	call(http.MethodPut, item, mine, `{"quantity":2}`, http.StatusOK)
	call(http.MethodPut, item, mine, `{"quantity":2}`, http.StatusOK) // sent twice: still 2
	got := view(mine)
	if len(got.Items) != 1 || got.Total != 2000 || got.Items[0].Quantity != 2 || !got.Items[0].Available ||
		got.Items[0].NameAr != "كومفورت" || got.Items[0].Options["size"] != "120x200" {
		t.Fatalf("unexpected cart: %+v", got)
	}
	if theirs := view(other); len(theirs.Items) != 0 {
		t.Errorf("another user sees the cart: %+v", theirs)
	}
	call(http.MethodDelete, item, other, "", http.StatusNoContent)

	// The product is hidden after it was added: the line stays, unavailable and not counted.
	if err := db.Exec("UPDATE products SET is_active = false WHERE id = ?", product).Error; err != nil {
		t.Fatal(err)
	}
	got = view(mine)
	if len(got.Items) != 1 || got.Items[0].Available || got.Total != 0 {
		t.Errorf("unexpected cart after hiding the product: %+v", got)
	}

	call(http.MethodDelete, item, mine, "", http.StatusNoContent)
	if got = view(mine); len(got.Items) != 0 {
		t.Errorf("the item was not removed: %+v", got)
	}
	call(http.MethodDelete, "/cart", mine, "", http.StatusNoContent)
}
