package catalog

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// ErrNotFound means the requested row does not exist (or is not visible to customers).
var ErrNotFound = errors.New("not found")

// ListProducts returns one page of active products and the total number of matches.
func (s *store) ListProducts(ctx context.Context, filter ProductFilter) ([]Product, int, error) {
	query := s.db.WithContext(ctx).Model(&Product{})
	if !filter.IncludeHidden {
		query = query.Where("is_active = ?", true)
	}
	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}
	query = applyVariantFilter(applySearch(query, filter.Search), filter)

	// GORM documents Session as the safe way to reuse one query twice (Count, then Find).
	// The tests also pass without it, so this is a precaution, not a proven fix.
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	// make (not a nil slice) so an empty page is encoded as [] and not null.
	products := make([]Product, 0)
	load := s.withRelations
	if filter.IncludeHidden {
		load = withAllRelations
	}
	page := applySort(load(query.Session(&gorm.Session{})), filter).Limit(filter.Limit).Offset(filter.Offset)
	if err := page.Find(&products).Error; err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return products, int(total), nil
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

// withAllRelations also loads inactive variants and their images, for the admin.
func withAllRelations(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Variants", func(db *gorm.DB) *gorm.DB { return db.Order("id") }).
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order, id") })
}
