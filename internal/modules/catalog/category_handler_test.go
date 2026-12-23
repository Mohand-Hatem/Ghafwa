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

type fakeCategoryLister struct {
	categories []Category
	err        error
}

func (f fakeCategoryLister) ListCategories(context.Context) ([]Category, error) {
	return f.categories, f.err
}

func newCategoryTestRouter(store categoryLister) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	newCategoryHandler(store).registerRoutes(router.Group("/api/v1"))
	return router
}

func TestListCategories(t *testing.T) {
	router := newCategoryTestRouter(fakeCategoryLister{categories: []Category{
		{ID: 1, NameEn: "Mattresses", NameAr: "Mattresses", Slug: "mattresses"},
		{ID: 2, NameEn: "Pillows", NameAr: "Pillows", Slug: "pillows"},
		{ID: 3, NameEn: "Bed Sheets", NameAr: "Bed Sheets", Slug: "bed-sheets"},
	}})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", recorder.Code, http.StatusOK)
	}

	var categories []Category
	if err := json.Unmarshal(recorder.Body.Bytes(), &categories); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(categories) != 3 {
		t.Fatalf("got %d categories, want 3", len(categories))
	}
	if categories[0].Slug != "mattresses" {
		t.Errorf("got slug %q, want %q", categories[0].Slug, "mattresses")
	}
}

func TestListCategories_StoreError(t *testing.T) {
	router := newCategoryTestRouter(fakeCategoryLister{err: errors.New("relation categories: secret-detail")})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if strings.Contains(recorder.Body.String(), "secret-detail") {
		t.Errorf("the internal error leaked to the client: %s", recorder.Body.String())
	}
}
