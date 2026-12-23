package catalog

import (
	"context"
	"testing"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestStore_ListCategories(t *testing.T) {
	db := testdb.Open(t)
	imageURL := "https://example.com/pillows.jpg"
	for _, category := range []Category{
		{NameEn: "Mattresses", NameAr: "Mattresses", Slug: "mattresses"},
		{NameEn: "Pillows", NameAr: "Pillows", Slug: "pillows", ImageURL: &imageURL},
	} {
		if err := db.Create(&category).Error; err != nil {
			t.Fatalf("insert category: %v", err)
		}
	}

	categories, err := newStore(db).ListCategories(context.Background())
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}

	if len(categories) != 2 {
		t.Fatalf("got %d categories, want 2", len(categories))
	}
	if categories[0].Slug != "mattresses" || categories[1].Slug != "pillows" {
		t.Errorf("categories are not ordered by id: %+v", categories)
	}
	if categories[0].ImageURL != nil {
		t.Errorf("got image_url %q, want nil", *categories[0].ImageURL)
	}
	if categories[1].ImageURL == nil || *categories[1].ImageURL != imageURL {
		t.Errorf("got image_url %v, want %q", categories[1].ImageURL, imageURL)
	}
}

func TestStore_ListCategories_Empty(t *testing.T) {
	db := testdb.Open(t)

	categories, err := newStore(db).ListCategories(context.Background())
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if categories == nil || len(categories) != 0 {
		t.Errorf("got %#v, want an empty non-nil slice", categories)
	}
}
