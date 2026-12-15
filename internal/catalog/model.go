package catalog

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Variant struct {
	ID              int    `json:"id"`
	SKU             string `json:"sku"`
	Size            string `json:"size"`
	PriceInPiasters int64  `json:"price_in_piasters"`
	StockQuantity   int    `json:"stock_quantity"`
}

type Product struct {
	ID          int       `json:"id"`
	CategoryID  int       `json:"category_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Variants    []Variant `json:"variants"`
}
