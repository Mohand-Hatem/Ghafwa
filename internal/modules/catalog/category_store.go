package catalog

import (
	"context"
	"fmt"
)

func (s *store) ListCategories(ctx context.Context) ([]Category, error) {
	// make (not a nil slice) so an empty result is encoded as [] and not null.
	categories := make([]Category, 0)
	if err := s.db.WithContext(ctx).Order("id").Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return categories, nil
}
