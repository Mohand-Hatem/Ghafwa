package catalog

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestCheckAttributes(t *testing.T) {
	decode := func(text string) JSONMap {
		var values JSONMap
		if err := json.Unmarshal([]byte(text), &values); err != nil {
			t.Fatal(err)
		}
		return values
	}

	for name, test := range map[string]struct {
		check    func(string, JSONMap) []attributeProblem
		category string
		values   string
		want     []string // the fields reported, in order
	}{
		"good mattress variant": {checkOptions, "mattresses", `{"size":"160x200","height_cm":25}`, nil},
		"good mattress specs":   {checkSpecs, "mattresses", `{"type":"latex","materials":["latex","cotton"],"warranty_years":10}`, nil},
		"specs are optional":    {checkSpecs, "mattresses", `{}`, nil},
		"options are required":  {checkOptions, "mattresses", `{}`, []string{"options.height_cm", "options.size"}},
		"misspelled key":        {checkOptions, "pillows", `{"Size":"50x70","size":"50x70","firmness":"soft"}`, []string{"options.Size"}},
		"wrong size spelling":   {checkOptions, "mattresses", `{"size":"160*200","height_cm":25}`, []string{"options.size"}},
		"number as text":        {checkOptions, "mattresses", `{"size":"160x200","height_cm":"25"}`, []string{"options.height_cm"}},
		"not a whole number":    {checkOptions, "mattresses", `{"size":"160x200","height_cm":25.5}`, []string{"options.height_cm"}},
		"color with capitals":   {checkOptions, "bed-sheets", `{"size":"120x200","color":"Navy"}`, []string{"options.color"}},
		"repeated material":     {checkSpecs, "mattresses", `{"materials":["latex","latex"]}`, []string{"specs.materials"}},
		"nested list":           {checkSpecs, "mattresses", `{"materials":[["latex"]]}`, []string{"specs.materials"}},
		"empty list":            {checkSpecs, "mattresses", `{"materials":[]}`, []string{"specs.materials"}},
		"null value":            {checkSpecs, "mattress-protectors", `{"waterproof":null}`, []string{"specs.waterproof"}},
		"unknown category":      {checkSpecs, "chairs", `{"color":"red"}`, []string{"specs.color"}},
	} {
		var got []string
		for _, problem := range test.check(test.category, decode(test.values)) {
			got = append(got, problem.Field)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

// The development data must follow the same rules the admin will have to follow.
func TestDevSeedFollowsTheRules(t *testing.T) {
	db := testdb.Open(t)
	seed, err := os.ReadFile("../../../seeds/dev.sql")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second run checks that it is safe to repeat
		if err := db.Exec(string(seed)).Error; err != nil {
			t.Fatalf("run the seed: %v", err)
		}
	}

	var categories []Category
	var products []Product
	if err := db.Find(&categories).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Preload("Variants").Find(&products).Error; err != nil {
		t.Fatal(err)
	}
	if len(products) == 0 {
		t.Fatal("the seed inserted no products")
	}
	slugs := map[int]string{}
	for _, category := range categories {
		slugs[category.ID] = category.Slug
	}
	for _, product := range products {
		slug := slugs[product.CategoryID]
		if problems := checkSpecs(slug, product.Specs); problems != nil {
			t.Errorf("%s: %v", product.NameEn, problems)
		}
		for _, variant := range product.Variants {
			if problems := checkOptions(slug, variant.Options); problems != nil {
				t.Errorf("%s: %v", variant.SKU, problems)
			}
		}
	}
}
