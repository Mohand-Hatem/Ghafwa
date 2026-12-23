package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *store) findVariant(ctx context.Context, id int) (ProductVariant, error) {
	var variant ProductVariant
	err := s.db.WithContext(ctx).First(&variant, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ProductVariant{}, ErrNotFound
	}
	if err != nil {
		return ProductVariant{}, fmt.Errorf("find variant %d: %w", id, err)
	}
	return variant, nil
}

func (s *store) createVariant(ctx context.Context, variant *ProductVariant) error {
	return variantWriteError(s.db.WithContext(ctx).Create(variant).Error)
}

// updateVariant also hides the product when its last active variant is turned off.
func (s *store) updateVariant(ctx context.Context, productID, id int, changes map[string]any) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockProduct(tx, productID); err != nil {
			return err
		}
		if err := tx.Model(&ProductVariant{ID: id}).Updates(changes).Error; err != nil {
			return variantWriteError(err)
		}
		active, err := countActiveVariants(tx, productID)
		if err != nil || active > 0 {
			return err
		}
		if err := tx.Model(&Product{ID: productID}).Update("is_active", false).Error; err != nil {
			return fmt.Errorf("hide product %d: %w", productID, err)
		}
		return nil
	})
}

// changePriceAndStock is one UPDATE, so two changes at the same moment both count.
func (s *store) changePriceAndStock(ctx context.Context, id int, price *int64, stockChange int) error {
	changes := map[string]any{"stock_quantity": gorm.Expr("stock_quantity + ?", stockChange)}
	if price != nil {
		changes["price_in_piasters"] = *price
	}
	result := s.db.WithContext(ctx).Model(&ProductVariant{}).
		Where("id = ? AND stock_quantity + ? >= 0", id, stockChange).
		Updates(changes)
	if result.Error != nil {
		return fmt.Errorf("change price and stock of variant %d: %w", id, result.Error)
	}
	if result.RowsAffected > 0 {
		return nil
	}
	// Nothing was written: either there is no such variant, or not enough stock.
	if _, err := s.findVariant(ctx, id); err != nil {
		return err
	}
	return errStockBelowZero
}

// lockProduct makes other transactions that change this product wait until this
// one ends, so "show the product" and "hide its last variant" cannot cross.
func lockProduct(tx *gorm.DB, id int) error {
	var product Product
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&product, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock product %d: %w", id, err)
	}
	return nil
}

func countActiveVariants(tx *gorm.DB, productID int) (int64, error) {
	var count int64
	err := tx.Model(&ProductVariant{}).Where("product_id = ? AND is_active", productID).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count active variants: %w", err)
	}
	return count, nil
}

func variantWriteError(err error) error {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" {
		return ErrDuplicateVariant
	}
	if err != nil {
		return fmt.Errorf("write variant: %w", err)
	}
	return nil
}
