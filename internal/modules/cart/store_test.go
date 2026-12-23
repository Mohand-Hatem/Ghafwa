package cart

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

// insert runs an INSERT ... RETURNING id. The other modules keep their types private.
func insert(t *testing.T, db *gorm.DB, sql string, args ...any) int {
	t.Helper()
	var id int
	if err := db.Raw(sql+" RETURNING id", args...).Scan(&id).Error; err != nil {
		t.Fatalf("insert: %v", err)
	}
	return id
}

func TestStore(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()

	user := insert(t, db, "INSERT INTO users (name, email, password_hash) VALUES ('A', 'a@example.com', 'x')")
	other := insert(t, db, "INSERT INTO users (name, email, password_hash) VALUES ('B', 'b@example.com', 'x')")
	category := insert(t, db, "INSERT INTO categories (name_en, name_ar, slug) VALUES ('c', 'c', 'c')")
	product := insert(t, db, "INSERT INTO products (category_id, name_en, name_ar) VALUES (?, 'p', 'p')", category)
	variant := insert(t, db, "INSERT INTO product_variants (product_id, sku, price_in_piasters) VALUES (?, 'S-1', 100)", product)

	s := &store{db: db}
	for _, item := range []cartItem{
		{UserID: user, VariantID: variant, Quantity: 1},
		{UserID: user, VariantID: variant, Quantity: 4}, // same item: changes the quantity
		{UserID: other, VariantID: variant, Quantity: 2},
	} {
		if err := s.save(ctx, item); err != nil {
			t.Fatalf("save: %v", err)
		}
	}

	quantities := func(userID int) []int {
		t.Helper()
		items, err := s.list(ctx, userID)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var got []int
		for _, item := range items {
			got = append(got, item.Quantity)
		}
		return got
	}
	if got := quantities(user); len(got) != 1 || got[0] != 4 {
		t.Fatalf("after two saves got %v, want [4]", got)
	}

	if err := s.remove(ctx, user, variant); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if got := quantities(user); len(got) != 0 {
		t.Errorf("after remove got %v", got)
	}
	if got := quantities(other); len(got) != 1 {
		t.Errorf("remove touched another user's cart: %v", got)
	}

	if err := s.clear(ctx, other); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if got := quantities(other); len(got) != 0 {
		t.Errorf("after clear got %v", got)
	}
}
