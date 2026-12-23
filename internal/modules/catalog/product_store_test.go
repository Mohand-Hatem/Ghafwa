package catalog

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func createCategory(t *testing.T, db *gorm.DB, slug string) Category {
	t.Helper()
	category := Category{NameEn: slug, NameAr: slug, Slug: slug}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("insert category: %v", err)
	}
	return category
}

// createProduct inserts a product together with its variants.
func createProduct(t *testing.T, db *gorm.DB, categoryID int, name string, isActive bool, specs JSONMap, variants ...ProductVariant) Product {
	t.Helper()
	product := Product{CategoryID: categoryID, NameEn: name, IsActive: isActive, Specs: specs, Variants: variants}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("insert product: %v", err)
	}
	return product
}

func activeVariant(sku string, options JSONMap, priceInPiasters int64, stockQuantity int) ProductVariant {
	return ProductVariant{SKU: sku, Options: options, PriceInPiasters: priceInPiasters, StockQuantity: stockQuantity, IsActive: true}
}

// createImage inserts an image. Pass variantID nil for an image of the whole product.
func createImage(t *testing.T, db *gorm.DB, productID int, variantID *int, url string, sortOrder int) {
	t.Helper()
	image := ProductImage{ProductID: productID, VariantID: variantID, URL: url, SortOrder: sortOrder}
	if err := db.Create(&image).Error; err != nil {
		t.Fatalf("insert image: %v", err)
	}
}

func TestStore_ListProducts_LoadsVariantsAndImages(t *testing.T) {
	db := testdb.Open(t)
	mattresses := createCategory(t, db, "mattresses")
	comfort := createProduct(t, db, mattresses.ID, "Ghafwa Comfort", true,
		JSONMap{"type": "spring", "firmness": "medium"},
		activeVariant("MAT-COMF-120", JSONMap{"size": "120x200", "thickness_cm": 25}, 850000, 5),
		activeVariant("MAT-COMF-160", JSONMap{"size": "160x200", "thickness_cm": 25}, 1150000, 0),
	)
	// Created first but shown second: images are ordered by sort_order, not by id.
	createImage(t, db, comfort.ID, nil, "https://example.com/second.jpg", 1)
	createImage(t, db, comfort.ID, nil, "https://example.com/first.jpg", 0)

	products, total, err := newStore(db).ListProducts(context.Background(), ProductFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}

	if len(products) != 1 || total != 1 {
		t.Fatalf("got %d products and total %d, want 1 and 1", len(products), total)
	}
	product := products[0]
	if product.Specs["firmness"] != "medium" {
		t.Errorf("specs did not survive the JSONB round trip: %v", product.Specs)
	}
	if len(product.Variants) != 2 {
		t.Fatalf("got %d variants, want 2", len(product.Variants))
	}
	first := product.Variants[0]
	if first.SKU != "MAT-COMF-120" || first.PriceInPiasters != 850000 || first.StockQuantity != 5 {
		t.Errorf("unexpected first variant: %+v", first)
	}
	if first.Options["size"] != "120x200" || first.Options["thickness_cm"] != float64(25) {
		t.Errorf("options did not survive the JSONB round trip: %v", first.Options)
	}
	if len(product.Images) != 2 || product.Images[0].URL != "https://example.com/first.jpg" {
		t.Errorf("images are not ordered by sort_order: %+v", product.Images)
	}
}

func TestStore_ListProducts_FiltersByCategory(t *testing.T) {
	db := testdb.Open(t)
	mattresses := createCategory(t, db, "mattresses")
	pillows := createCategory(t, db, "pillows")
	sheets := createCategory(t, db, "bed-sheets")
	createProduct(t, db, mattresses.ID, "Ghafwa Comfort", true, nil)
	createProduct(t, db, pillows.ID, "Ghafwa Cloud Pillow", true, nil)
	store := newStore(db)

	pillowProducts, pillowTotal, err := store.ListProducts(context.Background(), ProductFilter{CategoryID: &pillows.ID, Limit: 20})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if len(pillowProducts) != 1 || pillowProducts[0].NameEn != "Ghafwa Cloud Pillow" || pillowTotal != 1 {
		t.Errorf("got %+v with total %d, want only the pillow", pillowProducts, pillowTotal)
	}

	emptyCategory, emptyTotal, err := store.ListProducts(context.Background(), ProductFilter{CategoryID: &sheets.ID, Limit: 20})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if emptyCategory == nil || len(emptyCategory) != 0 || emptyTotal != 0 {
		t.Errorf("got %#v with total %d, want an empty non-nil slice and total 0", emptyCategory, emptyTotal)
	}

	all, allTotal, err := store.ListProducts(context.Background(), ProductFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if len(all) != 2 || allTotal != 2 {
		t.Errorf("got %d products and total %d without a filter, want 2 and 2", len(all), allTotal)
	}
}

func TestStore_ListProducts_HidesInactiveItems(t *testing.T) {
	db := testdb.Open(t)
	sheets := createCategory(t, db, "bed-sheets")

	retired := activeVariant("SHT-COT-120-WHITE", JSONMap{"size": "120x200", "color": "White"}, 95000, 0)
	retired.IsActive = false
	cotton := createProduct(t, db, sheets.ID, "Ghafwa Cotton Sheet", true, nil,
		activeVariant("SHT-COT-120-NAVY", JSONMap{"size": "120x200", "color": "Navy"}, 95000, 8),
		retired,
	)
	navyID, whiteID := cotton.Variants[0].ID, cotton.Variants[1].ID
	createImage(t, db, cotton.ID, nil, "https://example.com/general.jpg", 0)
	createImage(t, db, cotton.ID, &navyID, "https://example.com/navy.jpg", 1)
	createImage(t, db, cotton.ID, &whiteID, "https://example.com/white.jpg", 2)

	createProduct(t, db, sheets.ID, "Discontinued Sheet", false, nil,
		activeVariant("SHT-OLD", JSONMap{"size": "100x200"}, 50000, 3))

	products, total, err := newStore(db).ListProducts(context.Background(), ProductFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}

	if len(products) != 1 || products[0].NameEn != "Ghafwa Cotton Sheet" {
		t.Fatalf("an inactive product is visible: %+v", products)
	}
	if total != 1 {
		t.Errorf("got total %d, want 1: inactive products must not be counted", total)
	}
	if len(products[0].Variants) != 1 || products[0].Variants[0].SKU != "SHT-COT-120-NAVY" {
		t.Errorf("an inactive variant is visible: %+v", products[0].Variants)
	}
	if len(products[0].Images) != 2 {
		t.Fatalf("got %d images, want 2 (general and navy): %+v", len(products[0].Images), products[0].Images)
	}
	for _, image := range products[0].Images {
		if image.URL == "https://example.com/white.jpg" {
			t.Error("the image of an inactive variant is visible")
		}
	}
}

func TestStore_GetProduct(t *testing.T) {
	db := testdb.Open(t)
	mattresses := createCategory(t, db, "mattresses")
	active := createProduct(t, db, mattresses.ID, "Ghafwa Comfort", true, nil,
		activeVariant("MAT-COMF-120", JSONMap{"size": "120x200"}, 850000, 5))
	inactive := createProduct(t, db, mattresses.ID, "Old Mattress", false, nil)
	store := newStore(db)

	found, err := store.GetProduct(context.Background(), active.ID)
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}
	if found.NameEn != "Ghafwa Comfort" || len(found.Variants) != 1 {
		t.Errorf("unexpected product: %+v", found)
	}

	for name, id := range map[string]int{"inactive product": inactive.ID, "missing product": 99999} {
		_, err := store.GetProduct(context.Background(), id)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: got error %v, want ErrNotFound", name, err)
		}
	}
}

func TestStore_ListProducts_Pages(t *testing.T) {
	db := openTestDBForPages(t)
	store := newStore(db)

	testCases := []struct {
		name       string
		limit      int
		offset     int
		wantNames  []string
		wantTotal  int
		wantNonNil bool
	}{
		{"first page", 2, 0, []string{"Product 1", "Product 2"}, 5, true},
		{"second page", 2, 2, []string{"Product 3", "Product 4"}, 5, true},
		{"last page is shorter", 2, 4, []string{"Product 5"}, 5, true},
		{"page after the end is empty, total stays", 2, 10, nil, 5, true},
		{"one big page", 100, 0, []string{"Product 1", "Product 2", "Product 3", "Product 4", "Product 5"}, 5, true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			products, total, err := store.ListProducts(context.Background(), ProductFilter{Limit: testCase.limit, Offset: testCase.offset})
			if err != nil {
				t.Fatalf("ListProducts: %v", err)
			}
			if total != testCase.wantTotal {
				t.Errorf("got total %d, want %d", total, testCase.wantTotal)
			}
			if products == nil {
				t.Fatal("got a nil slice, want a non-nil one so the JSON is [] and not null")
			}
			if len(products) != len(testCase.wantNames) {
				t.Fatalf("got %d products, want %d", len(products), len(testCase.wantNames))
			}
			for i, name := range testCase.wantNames {
				if products[i].NameEn != name {
					t.Errorf("position %d: got %q, want %q", i, products[i].NameEn, name)
				}
			}
		})
	}
}

func TestStore_ListProducts_PagesRespectTheCategoryFilter(t *testing.T) {
	db := testdb.Open(t)
	mattresses := createCategory(t, db, "mattresses")
	pillows := createCategory(t, db, "pillows")
	for _, name := range []string{"Mattress 1", "Mattress 2", "Mattress 3"} {
		createProduct(t, db, mattresses.ID, name, true, nil)
	}
	createProduct(t, db, pillows.ID, "Pillow 1", true, nil)

	products, total, err := newStore(db).ListProducts(context.Background(), ProductFilter{CategoryID: &mattresses.ID, Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if total != 3 || len(products) != 1 || products[0].NameEn != "Mattress 3" {
		t.Errorf("got %d products %+v with total %d, want only Mattress 3 and total 3", len(products), products, total)
	}
}

// openTestDBForPages opens a clean database holding five active products named Product 1 to 5.
func openTestDBForPages(t *testing.T) *gorm.DB {
	t.Helper()
	db := testdb.Open(t)
	category := createCategory(t, db, "mattresses")
	for _, name := range []string{"Product 1", "Product 2", "Product 3", "Product 4", "Product 5"} {
		createProduct(t, db, category.ID, name, true, nil)
	}
	return db
}
