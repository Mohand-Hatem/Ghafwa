package app

import (
	"context"

	"github.com/Mohand-Hatem/ghafwa/internal/modules/cart"
	"github.com/Mohand-Hatem/ghafwa/internal/modules/catalog"
)

// cartCatalog lets the cart ask the catalog about variants,
// without the two modules importing each other.
type cartCatalog struct{ shop *catalog.Module }

func (a cartCatalog) Variants(ctx context.Context, ids []int) ([]cart.Variant, error) {
	found, err := a.shop.Variants(ctx, ids)
	if err != nil {
		return nil, err
	}
	variants := make([]cart.Variant, len(found))
	for i, v := range found {
		variants[i] = cart.Variant{
			VariantID: v.VariantID, ProductID: v.ProductID,
			NameEn: v.NameEn, NameAr: v.NameAr, SKU: v.SKU, Options: v.Options,
			PriceInPiasters: v.PriceInPiasters, StockQuantity: v.StockQuantity, Visible: v.Visible,
		}
	}
	return variants, nil
}
