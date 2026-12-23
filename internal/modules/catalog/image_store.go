package catalog

import (
	"context"
	"fmt"

	"gorm.io/gorm/clause"
)

func (s *store) createImage(ctx context.Context, image *ProductImage) error {
	if err := s.db.WithContext(ctx).Create(image).Error; err != nil {
		return fmt.Errorf("insert image: %w", err)
	}
	return nil
}

// deleteImage removes the row and returns what it held.
func (s *store) deleteImage(ctx context.Context, id int) (ProductImage, error) {
	var image ProductImage
	// RETURNING: of two deletes at the same moment, only one gets the row.
	result := s.db.WithContext(ctx).Clauses(clause.Returning{}).Where("id = ?", id).Delete(&image)
	if result.Error != nil {
		return ProductImage{}, fmt.Errorf("delete image %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return ProductImage{}, ErrNotFound
	}
	return image, nil
}
