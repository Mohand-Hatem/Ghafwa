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
	category := Category{Name: slug, Slug: slug}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("insert category: %v", err)
	}
	return category
}

// createProduct inserts a product together with its variants.
func createProduct(t *testing.T, db *gorm.DB, categoryID int, name string, isActive bool, specs JSONMap, variants ...ProductVariant) Product {
	t.Helper()
	product := Product{CategoryID: categoryID, Name: name, IsActive: isActive, Specs: specs, Variants: variants}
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

	products, err := newStore(db).ListProducts(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}

	if len(products) != 1 {
		t.Fatalf("got %d products, want 1", len(products))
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

	pillowProducts, err := store.ListProducts(context.Background(), &pillows.ID)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if len(pillowProducts) != 1 || pillowProducts[0].Name != "Ghafwa Cloud Pillow" {
		t.Errorf("got %+v, want only the pillow", pillowProducts)
	}

	emptyCategory, err := store.ListProducts(context.Background(), &sheets.ID)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if emptyCategory == nil || len(emptyCategory) != 0 {
		t.Errorf("got %#v, want an empty non-nil slice", emptyCategory)
	}

	all, err := store.ListProducts(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("got %d products without a filter, want 2", len(all))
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

	products, err := newStore(db).ListProducts(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}

	if len(products) != 1 || products[0].Name != "Ghafwa Cotton Sheet" {
		t.Fatalf("an inactive product is visible: %+v", products)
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
	if found.Name != "Ghafwa Comfort" || len(found.Variants) != 1 {
		t.Errorf("unexpected product: %+v", found)
	}

	for name, id := range map[string]int{"inactive product": inactive.ID, "missing product": 99999} {
		_, err := store.GetProduct(context.Background(), id)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: got error %v, want ErrNotFound", name, err)
		}
	}
}
