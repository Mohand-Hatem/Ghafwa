// Package cart is the shopping cart module: what each user intends to buy.
package cart

import (
	"context"
	"time"
)

// Variant is what the cart needs to know about a variant. The catalog owns the data.
type Variant struct {
	VariantID       int
	ProductID       int
	NameEn          string
	NameAr          string
	SKU             string
	Options         map[string]any
	PriceInPiasters int64
	StockQuantity   int
	Visible         bool
}

// VariantFinder is what the cart asks of the catalog.
type VariantFinder interface {
	Variants(ctx context.Context, ids []int) ([]Variant, error)
}

// cartItem is a row of the cart_items table.
type cartItem struct {
	UserID    int
	VariantID int
	Quantity  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Line is one variant in the cart, priced as of now.
type Line struct {
	VariantID       int            `json:"variant_id"`
	ProductID       int            `json:"product_id"`
	NameEn          string         `json:"name_en"`
	NameAr          string         `json:"name_ar"`
	SKU             string         `json:"sku"`
	Options         map[string]any `json:"options"`
	PriceInPiasters int64          `json:"price_in_piasters"`
	Quantity        int            `json:"quantity"`
	LineTotal       int64          `json:"line_total_in_piasters"`
	// Available is false when the variant is hidden or has less stock than asked.
	Available bool `json:"available"`
}

// Cart is the whole cart. The total counts only the available lines.
type Cart struct {
	Items []Line `json:"items"`
	Total int64  `json:"total_in_piasters"`
}
