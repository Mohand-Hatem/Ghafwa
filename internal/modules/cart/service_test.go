package cart

import (
	"context"
	"errors"
	"testing"
)

type fakeStore struct {
	items []cartItem
	saved []cartItem
}

func (f *fakeStore) list(context.Context, int) ([]cartItem, error) { return f.items, nil }
func (f *fakeStore) save(_ context.Context, item cartItem) error {
	f.saved = append(f.saved, item)
	return nil
}
func (f *fakeStore) remove(context.Context, int, int) error { return nil }
func (f *fakeStore) clear(context.Context, int) error       { return nil }

type fakeFinder map[int]Variant

func (f fakeFinder) Variants(_ context.Context, ids []int) ([]Variant, error) {
	var found []Variant
	for _, id := range ids {
		if v, ok := f[id]; ok {
			found = append(found, v)
		}
	}
	return found, nil
}

func TestService_View_TotalsOnlyAvailableLines(t *testing.T) {
	s := &service{
		store: &fakeStore{items: []cartItem{
			{VariantID: 1, Quantity: 2},
			{VariantID: 2, Quantity: 3}, // only 1 in stock
			{VariantID: 3, Quantity: 1}, // hidden
			{VariantID: 4, Quantity: 1}, // gone
		}},
		variants: fakeFinder{
			1: {VariantID: 1, PriceInPiasters: 100, StockQuantity: 2, Visible: true},
			2: {VariantID: 2, PriceInPiasters: 100, StockQuantity: 1, Visible: true},
			3: {VariantID: 3, PriceInPiasters: 100, StockQuantity: 9},
		},
	}

	cart, err := s.view(context.Background(), 1)
	if err != nil {
		t.Fatalf("view: %v", err)
	}
	if len(cart.Items) != 3 || cart.Total != 200 {
		t.Fatalf("got %d lines and total %d, want 3 and 200", len(cart.Items), cart.Total)
	}
	for i, want := range []bool{true, false, false} {
		if cart.Items[i].Available != want {
			t.Errorf("line %d: available = %v, want %v", i, cart.Items[i].Available, want)
		}
	}
}

func TestService_SetQuantity(t *testing.T) {
	finder := fakeFinder{
		1: {VariantID: 1, StockQuantity: 5, Visible: true},
		2: {VariantID: 2, StockQuantity: 5},
	}
	tests := []struct {
		name      string
		variantID int
		quantity  int
		want      error
	}{
		{"all the stock", 1, 5, nil},
		{"zero", 1, 0, errQuantity},
		{"above the limit", 1, 11, errQuantity},
		{"more than the stock", 1, 6, errNotEnoughStock},
		{"hidden", 2, 1, errNotFound},
		{"unknown", 9, 1, errNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeStore{}
			s := &service{store: store, variants: finder}
			err := s.setQuantity(context.Background(), 7, test.variantID, test.quantity)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
			if saved := len(store.saved) == 1; saved != (test.want == nil) {
				t.Errorf("saved = %v", store.saved)
			}
		})
	}
}
