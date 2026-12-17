package catalog

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// ErrNotFound means the requested row does not exist (or is not visible to customers).
var ErrNotFound = errors.New("not found")

// ListProducts returns the active products, optionally only those of one category.
func (s *store) ListProducts(ctx context.Context, categoryID *int) ([]Product, error) {
	// make (not a nil slice) so an empty result is encoded as [] and not null.
	products := make([]Product, 0)

	query := s.db.WithContext(ctx).Where("is_active = ?", true)
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}
	if err := s.withRelations(query).Order("id").Find(&products).Error; err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	return products, nil
}

// GetProduct returns one active product, or ErrNotFound.
func (s *store) GetProduct(ctx context.Context, id int) (Product, error) {
	var product Product
	err := s.withRelations(s.db.WithContext(ctx)).
		First(&product, "id = ? AND is_active = ?", id, true).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("get product %d: %w", id, err)
	}
	return product, nil
}

// withRelations loads the variants and images of the products found by query.
// Preload runs one extra query per relation, so any number of products costs 3 queries.
func (s *store) withRelations(query *gorm.DB) *gorm.DB {
	activeVariantIDs := s.db.Model(&ProductVariant{}).Select("id").Where("is_active = ?", true)

	return query.
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = ?", true).Order("id")
		}).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			// Show product-wide images, and images of variants that are still active.
			return db.
				Where("(variant_id IS NULL OR variant_id IN (?))", activeVariantIDs).
				Order("sort_order, id")
		})
}
