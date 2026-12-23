package catalog

import (
	"context"
	"slices"
	"testing"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestListProducts_SearchFilterAndSort(t *testing.T) {
	db := testdb.Open(t)
	store := newStore(db)
	ctx := context.Background()
	category := createCategory(t, db, "mattresses")

	add := func(product Product) Product {
		t.Helper()
		product.CategoryID = category.ID
		if err := db.Create(&product).Error; err != nil {
			t.Fatal(err)
		}
		return product
	}
	variant := func(sku, size string, price int64, active bool) ProductVariant {
		return ProductVariant{SKU: sku, Options: JSONMap{"size": size}, PriceInPiasters: price, IsActive: active}
	}
	comfort := add(Product{NameEn: "Comfort", NameAr: "مرتبة كومفورت", DescriptionAr: "إسفنج عالي الكثافة", IsActive: true,
		Variants: []ProductVariant{variant("C-120", "120x200", 500, true), variant("C-160", "160x200", 900, true)}})
	add(Product{NameEn: "Premium 100%", NameAr: "مرتبة فاخرة", DescriptionEn: "Pocket springs", IsActive: true,
		Variants: []ProductVariant{variant("P-160", "160x200", 700, true), variant("P-old", "180x200", 100, false)}})
	add(Product{NameEn: "Hidden", NameAr: "مرتبة مخفية", IsActive: false})

	money := func(value int64) *int64 { return &value }
	check := func(name string, filter ProductFilter, want ...string) {
		t.Helper()
		filter.Limit = 10
		products, total, err := store.ListProducts(ctx, filter)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := []string{}
		for _, product := range products {
			got = append(got, product.NameEn)
		}
		if want == nil {
			want = []string{}
		}
		if !slices.Equal(got, want) || total != len(want) {
			t.Errorf("%s: got %v (total %d), want %v", name, got, total, want)
		}
	}

	check("ه for ة", ProductFilter{Search: "مرتبه"}, "Comfort", "Premium 100%")
	check("ا for إ, in the description", ProductFilter{Search: "اسفنج"}, "Comfort")
	check("diacritics", ProductFilter{Search: "مَرْتَبَة كومفورت"}, "Comfort")
	check("any English case", ProductFilter{Search: "POCKET"}, "Premium 100%")
	check("every word must match", ProductFilter{Search: "مرتبة pocket"}, "Premium 100%")
	check("% is a normal character", ProductFilter{Search: "0%"}, "Premium 100%")
	check("_ is a normal character", ProductFilter{Search: "_"})
	check("no match", ProductFilter{Search: "chair"})

	check("size", ProductFilter{Size: "120x200"}, "Comfort")
	check("hidden variants do not match", ProductFilter{Size: "180x200"})
	check("price range", ProductFilter{MinPrice: money(600), MaxPrice: money(800)}, "Premium 100%")
	// Comfort is cheap only in 120x200.
	check("size and price on the same variant", ProductFilter{Size: "160x200", MaxPrice: money(800)}, "Premium 100%")

	check("cheapest first", ProductFilter{Sort: sortPriceAsc}, "Comfort", "Premium 100%")
	check("most expensive first", ProductFilter{Sort: sortPriceDesc}, "Premium 100%", "Comfort")
	check("price of the filtered size", ProductFilter{Size: "160x200", Sort: sortPriceAsc}, "Premium 100%", "Comfort")
	check("newest first", ProductFilter{Sort: sortNewest}, "Premium 100%", "Comfort")

	// The search column follows changes without any code doing it.
	if err := store.updateProduct(ctx, comfort.ID, map[string]any{"name_ar": "سرير"}); err != nil {
		t.Fatal(err)
	}
	check("after renaming", ProductFilter{Search: "سرير"}, "Comfort")
}
