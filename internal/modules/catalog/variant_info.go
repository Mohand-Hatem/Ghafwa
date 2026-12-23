package catalog

import (
	"context"
	"fmt"
)

// VariantInfo is what other modules may know about a variant.
type VariantInfo struct {
	VariantID       int
	ProductID       int
	NameEn          string
	NameAr          string
	SKU             string
	Options         JSONMap
	PriceInPiasters int64
	StockQuantity   int
	Visible         bool // the product and the variant are both active
}

// Variants returns the variants with these ids. An id that does not exist is left out.
func (m *Module) Variants(ctx context.Context, ids []int) ([]VariantInfo, error) {
	return m.data.findVariants(ctx, ids)
}

func (s *store) findVariants(ctx context.Context, ids []int) ([]VariantInfo, error) {
	found := make([]VariantInfo, 0, len(ids))
	if len(ids) == 0 {
		return found, nil
	}

	err := s.db.WithContext(ctx).
		Table("product_variants AS v").
		Select(`v.id AS variant_id, v.product_id, p.name_en, p.name_ar, v.sku, v.options,
			v.price_in_piasters, v.stock_quantity, (v.is_active AND p.is_active) AS visible`).
		Joins("JOIN products AS p ON p.id = v.product_id").
		Where("v.id IN ?", ids).
		Scan(&found).Error
	if err != nil {
		return nil, fmt.Errorf("find variants: %w", err)
	}
	return found, nil
}
