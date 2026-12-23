package catalog

import (
	"context"
	"testing"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestModule_Variants(t *testing.T) {
	db := testdb.Open(t)
	mattresses := createCategory(t, db, "mattresses")
	shown := createProduct(t, db, mattresses.ID, "Shown", true, JSONMap{},
		activeVariant("SHOWN-1", JSONMap{"size": "120x200"}, 850000, 5),
		ProductVariant{SKU: "OFF-1", Options: JSONMap{}, PriceInPiasters: 100},
	)
	hidden := createProduct(t, db, mattresses.ID, "Hidden", false, JSONMap{},
		activeVariant("HIDDEN-1", JSONMap{}, 100, 1),
	)

	shop := New(db, nil)
	found, err := shop.Variants(context.Background(),
		[]int{shown.Variants[0].ID, shown.Variants[1].ID, hidden.Variants[0].ID, 999999})
	if err != nil {
		t.Fatalf("Variants: %v", err)
	}

	bySKU := map[string]VariantInfo{}
	for _, v := range found {
		bySKU[v.SKU] = v
	}
	if len(found) != 3 {
		t.Fatalf("got %d variants, want 3 (the unknown id is left out): %+v", len(found), found)
	}
	got := bySKU["SHOWN-1"]
	if !got.Visible || got.VariantID != shown.Variants[0].ID || got.ProductID != shown.ID ||
		got.NameEn != "Shown" || got.PriceInPiasters != 850000 || got.StockQuantity != 5 ||
		got.Options["size"] != "120x200" {
		t.Errorf("unexpected visible variant: %+v", got)
	}
	if bySKU["OFF-1"].Visible || bySKU["HIDDEN-1"].Visible {
		t.Errorf("an inactive variant or product must not be visible: %+v", found)
	}

	if none, err := shop.Variants(context.Background(), nil); err != nil || len(none) != 0 {
		t.Errorf("no ids: got %v and %v", none, err)
	}
}
