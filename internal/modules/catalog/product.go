package catalog

import "time"

// Product is what customers browse. Its sizes and colors are variants,
// each with its own SKU, price and stock.
type Product struct {
	ID          int              `json:"id"`
	CategoryID  int              `json:"category_id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Specs       JSONMap          `json:"specs"`
	IsActive    bool             `json:"-"`
	CreatedAt   time.Time        `json:"-"`
	UpdatedAt   time.Time        `json:"-"`
	Variants    []ProductVariant `json:"variants"`
	Images      []ProductImage   `json:"images"`
}

// ProductVariant is one thing a customer can buy, for example a 120x200 navy sheet.
type ProductVariant struct {
	ID              int       `json:"id"`
	ProductID       int       `json:"-"`
	SKU             string    `json:"sku"`
	Options         JSONMap   `json:"options"`
	PriceInPiasters int64     `json:"price_in_piasters"`
	StockQuantity   int       `json:"stock_quantity"`
	IsActive        bool      `json:"-"`
	CreatedAt       time.Time `json:"-"`
	UpdatedAt       time.Time `json:"-"`
}

// ProductImage belongs to a product. When VariantID is set, the image shows only that variant.
type ProductImage struct {
	ID        int       `json:"id"`
	ProductID int       `json:"-"`
	VariantID *int      `json:"variant_id"`
	URL       string    `json:"url"`
	AltText   string    `json:"alt_text"`
	SortOrder int       `json:"-"`
	CreatedAt time.Time `json:"-"`
}
