package e2e

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/app"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/users"
	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

// fakeImages records what would have been sent to the image host.
type fakeImages struct {
	uploaded [][]byte
	deleted  []string
	err      error
}

func (f *fakeImages) Upload(_ context.Context, file io.Reader) (string, string, error) {
	if f.err != nil {
		return "", "", f.err
	}
	data, err := io.ReadAll(file)
	f.uploaded = append(f.uploaded, data)
	id := "ghafwa/" + strconv.Itoa(len(f.uploaded))
	return "https://images.example/" + id, id, err
}

func (f *fakeImages) Delete(_ context.Context, publicID string) error {
	f.deleted = append(f.deleted, publicID)
	return f.err
}

func TestProductImages(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	auth := users.Config{JWTSecret: strings.Repeat("s", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour}
	images := &fakeImages{}
	build := func(storage catalog.ImageStorage) *gin.Engine {
		router, err := app.NewRouter(db, sqlDB, slog.New(slog.DiscardHandler), auth, storage)
		if err != nil {
			t.Fatal(err)
		}
		return router
	}
	router := build(images)

	account := `{"name":"X","email":"admin@example.com","password":"a good password"}`
	auths := func(path string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, strings.NewReader(account))
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		return recorder
	}
	auths("register")
	if err := db.Exec("UPDATE users SET role = 'admin'").Error; err != nil {
		t.Fatal(err)
	}
	var signedIn session
	decode(t, auths("login"), &signedIn)

	category := catalog.Category{NameEn: "Pillows", NameAr: "مخدات", Slug: "pillows"}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	product := catalog.Product{CategoryID: category.ID, NameEn: "P", NameAr: "م", IsActive: true}
	if err := db.Create(&product).Error; err != nil {
		t.Fatal(err)
	}

	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 600)...)
	alt := map[string]string{"alt_text_en": "A pillow", "alt_text_ar": "مخدة"}
	upload := func(router *gin.Engine, productID int, fields map[string]string, file []byte, want int) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		for name, value := range fields {
			if err := form.WriteField(name, value); err != nil {
				t.Fatal(err)
			}
		}
		if file != nil {
			part, err := form.CreateFormFile("file", "photo.png")
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write(file)
		}
		_ = form.Close()
		request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/products/"+strconv.Itoa(productID)+"/images", &body)
		request.Header.Set("Content-Type", form.FormDataContentType())
		request.Header.Set("Authorization", "Bearer "+signedIn.AccessToken)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("upload: got status %d, want %d: %s", recorder.Code, want, recorder.Body)
		}
		return recorder
	}

	// Everything refused here must never reach the image host.
	upload(router, product.ID, alt, nil, http.StatusBadRequest)
	upload(router, product.ID, alt, []byte("<script>alert(1)</script>"), http.StatusBadRequest)
	upload(router, product.ID, alt, append(png, make([]byte, 5<<20)...), http.StatusBadRequest)
	upload(router, product.ID, map[string]string{"alt_text_en": "A pillow"}, png, http.StatusBadRequest)
	upload(router, product.ID, map[string]string{"alt_text_en": "  ", "alt_text_ar": "مخدة"}, png, http.StatusBadRequest)
	upload(router, product.ID, map[string]string{"alt_text_en": "a", "alt_text_ar": "أ", "variant_id": "999"}, png, http.StatusBadRequest)
	upload(router, 999, alt, png, http.StatusNotFound)
	upload(build(nil), product.ID, alt, png, http.StatusServiceUnavailable)
	if len(images.uploaded) != 0 {
		t.Fatalf("%d refused files reached the image host", len(images.uploaded))
	}

	var image struct {
		ID        int    `json:"id"`
		URL       string `json:"url"`
		AltTextAr string `json:"alt_text_ar"`
	}
	created := upload(router, product.ID, alt, png, http.StatusCreated)
	decode(t, created, &image)
	if image.URL == "" || image.AltTextAr != "مخدة" || strings.Contains(created.Body.String(), "public_id") {
		t.Errorf("unexpected image: %s", created.Body)
	}
	if !bytes.Equal(images.uploaded[0], png) {
		t.Error("the uploaded bytes differ from the file")
	}
	public := get(t, router, "/api/v1/products/"+strconv.Itoa(product.ID)).Body.String()
	if !strings.Contains(public, image.URL) {
		t.Errorf("customers do not see the image: %s", public)
	}

	remove := func(want int) {
		t.Helper()
		request := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/images/"+strconv.Itoa(image.ID), nil)
		request.Header.Set("Authorization", "Bearer "+signedIn.AccessToken)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("delete: got status %d, want %d: %s", recorder.Code, want, recorder.Body)
		}
	}
	remove(http.StatusNoContent)
	remove(http.StatusNotFound)
	if !slices.Equal(images.deleted, []string{"ghafwa/1"}) {
		t.Errorf("deleted files: %v", images.deleted)
	}

	// A failing host is a server error, and leaves no row.
	images.err = errors.New("host is down: secret-detail")
	failed := upload(router, product.ID, alt, png, http.StatusInternalServerError)
	if strings.Contains(failed.Body.String(), "secret-detail") {
		t.Errorf("the internal error leaked: %s", failed.Body)
	}
	var rows int64
	if err := db.Model(&catalog.ProductImage{}).Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Errorf("%d image rows left", rows)
	}
}
