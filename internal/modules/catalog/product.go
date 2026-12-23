package catalog

import "time"

// Product is what customers browse. Its sizes and colors are variants,
// each with its own SKU, price and stock.
type Product struct {
	ID            int              `json:"id"`
	CategoryID    int              `json:"category_id"`
	NameEn        string           `json:"name_en"`
	NameAr        string           `json:"name_ar"`
	DescriptionEn string           `json:"description_en"`
	DescriptionAr string           `json:"description_ar"`
	Specs         JSONMap          `json:"specs"`
	IsActive      bool             `json:"-"`
	CreatedAt     time.Time        `json:"-"`
	UpdatedAt     time.Time        `json:"-"`
	Variants      []ProductVariant `json:"variants"`
	Images        []ProductImage   `json:"images"`
}

// ProductFilter says which products to read. A nil CategoryID means every category.
type ProductFilter struct {
	CategoryID *int
	Search     string // words to find in the names and descriptions
	Size       string
	MinPrice   *int64 // piasters
	MaxPrice   *int64
	Sort       string
	// IncludeHidden adds inactive products and variants. Only for the admin.
	IncludeHidden bool
	Limit         int
	Offset        int
}

// ProductList is one page of products, with the total number of matches.
type ProductList struct {
	Items    []Product `json:"items"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	Total    int       `json:"total"`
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
	AltTextEn string    `json:"alt_text_en"`
	AltTextAr string    `json:"alt_text_ar"`
	PublicID  *string   `json:"-"` // the file in the image host
	SortOrder int       `json:"-"`
	CreatedAt time.Time `json:"-"`
}
