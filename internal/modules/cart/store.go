package cart

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type store struct {
	db *gorm.DB
}

func (s *store) list(ctx context.Context, userID int) ([]cartItem, error) {
	var items []cartItem
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at, variant_id").Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("list cart: %w", err)
	}
	return items, nil
}

// save adds the item, or changes its quantity when it is already in the cart.
func (s *store) save(ctx context.Context, item cartItem) error {
	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "variant_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"quantity", "updated_at"}),
	}).Create(&item).Error
	if err != nil {
		return fmt.Errorf("save cart item: %w", err)
	}
	return nil
}

func (s *store) remove(ctx context.Context, userID, variantID int) error {
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND variant_id = ?", userID, variantID).Delete(&cartItem{}).Error
	if err != nil {
		return fmt.Errorf("remove cart item: %w", err)
	}
	return nil
}

func (s *store) clear(ctx context.Context, userID int) error {
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&cartItem{}).Error
	if err != nil {
		return fmt.Errorf("clear cart: %w", err)
	}
	return nil
}
