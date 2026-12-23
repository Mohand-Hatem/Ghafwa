package catalog

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

var (
	// ErrDuplicateVariant means the SKU, or these options for this product, already exist.
	ErrDuplicateVariant = errors.New("a variant with this sku or these options already exists")

	errNoActiveVariant   = errors.New("no active variant")
	errStockBelowZero    = errors.New("stock below zero")
	skuPattern           = regexp.MustCompile(`^[A-Z0-9]+(-[A-Z0-9]+)*$`)
	skuPatternMessage    = "must be capital letters and digits joined by -"
	noActiveVariantError = attributeProblem{Field: "is_active", Message: "the product needs an active variant before customers can see it"}
)

type variantUpdate struct {
	SKU      *string
	Options  JSONMap
	IsActive *bool
}

// createVariant adds a variant. The product stays hidden until someone shows it.
func (s *service) createVariant(ctx context.Context, variant ProductVariant) (ProductVariant, error) {
	variant.SKU = strings.TrimSpace(variant.SKU)
	variant.IsActive = true

	product, err := s.store.findProduct(ctx, variant.ProductID)
	if err != nil {
		return ProductVariant{}, err
	}
	category, err := s.store.findCategory(ctx, product.CategoryID)
	if err != nil {
		return ProductVariant{}, err
	}
	var problems invalidInput
	if !skuPattern.MatchString(variant.SKU) {
		problems.add("sku", skuPatternMessage)
	}
	problems = append(problems, checkOptions(category.Slug, variant.Options)...)
	if problems != nil {
		return ProductVariant{}, problems
	}
	return variant, s.store.createVariant(ctx, &variant)
}

func (s *service) updateVariant(ctx context.Context, id int, update variantUpdate) (ProductVariant, error) {
	variant, err := s.store.findVariant(ctx, id)
	if err != nil {
		return ProductVariant{}, err
	}
	var problems invalidInput
	changes := map[string]any{}
	if update.SKU != nil {
		sku := strings.TrimSpace(*update.SKU)
		if !skuPattern.MatchString(sku) {
			problems.add("sku", skuPatternMessage)
		}
		changes["sku"] = sku
	}
	if update.Options != nil {
		product, err := s.store.findProduct(ctx, variant.ProductID)
		if err != nil {
			return ProductVariant{}, err
		}
		category, err := s.store.findCategory(ctx, product.CategoryID)
		if err != nil {
			return ProductVariant{}, err
		}
		problems = append(problems, checkOptions(category.Slug, update.Options)...)
		changes["options"] = update.Options
	}
	if update.IsActive != nil {
		changes["is_active"] = *update.IsActive
	}
	if problems != nil {
		return ProductVariant{}, problems
	}
	if len(changes) > 0 {
		if err := s.store.updateVariant(ctx, variant.ProductID, id, changes); err != nil {
			return ProductVariant{}, err
		}
	}
	return s.store.findVariant(ctx, id)
}

// changePriceAndStock sets a new price and adds to (or takes from) the stock.
// Stock is changed by a difference, so units sold meanwhile are not overwritten.
func (s *service) changePriceAndStock(ctx context.Context, id int, price *int64, stockChange int) (ProductVariant, error) {
	err := s.store.changePriceAndStock(ctx, id, price, stockChange)
	if errors.Is(err, errStockBelowZero) {
		return ProductVariant{}, invalidInput{{Field: "stock_change", Message: "the stock cannot go below zero"}}
	}
	if err != nil {
		return ProductVariant{}, err
	}
	return s.store.findVariant(ctx, id)
}
