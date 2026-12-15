package catalog

func loadSampleCategories() []Category {
	return []Category{
		{ID: 1, Name: "Mattresses", Slug: "mattresses"},
		{ID: 2, Name: "Pillows", Slug: "pillows"},
		{ID: 3, Name: "Bed Sheets", Slug: "bed-sheets"},
	}
}

func loadSampleProducts() []Product {
	return []Product{
		{
			ID: 1, CategoryID: 1, Name: "Ghafwa Comfort", Description: "Medium-firm spring mattress",
			Variants: []Variant{
				{ID: 1, SKU: "MAT-COMF-120", Size: "120x200", PriceInPiasters: 850000, StockQuantity: 5},
				{ID: 2, SKU: "MAT-COMF-160", Size: "160x200", PriceInPiasters: 1150000, StockQuantity: 0},
			},
		},
		{
			ID: 2, CategoryID: 2, Name: "Ghafwa Cloud Pillow", Description: "Soft memory-foam pillow",
			Variants: []Variant{
				{ID: 3, SKU: "PIL-CLOUD-STD", Size: "50x70", PriceInPiasters: 45000, StockQuantity: 20},
			},
		},
	}
}
