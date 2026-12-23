package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func (s *store) findCategory(ctx context.Context, id int) (Category, error) {
	var category Category
	err := s.db.WithContext(ctx).First(&category, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Category{}, ErrNotFound
	}
	if err != nil {
		return Category{}, fmt.Errorf("find category: %w", err)
	}
	return category, nil
}

func (s *store) createCategory(ctx context.Context, category *Category) error {
	return categoryWriteError(s.db.WithContext(ctx).Create(category).Error)
}

func (s *store) updateCategory(ctx context.Context, id int, changes map[string]any) error {
	result := s.db.WithContext(ctx).Model(&Category{}).Where("id = ?", id).Updates(changes)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrNotFound
	}
	return categoryWriteError(result.Error)
}

// categoryWriteError turns PostgreSQL's unique violation into ErrDuplicate.
func categoryWriteError(err error) error {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" {
		return ErrDuplicate
	}
	if err != nil {
		return fmt.Errorf("write category: %w", err)
	}
	return nil
}

// findProduct returns a product with all its variants, hidden ones included.
func (s *store) findProduct(ctx context.Context, id int) (Product, error) {
	var product Product
	err := withAllRelations(s.db.WithContext(ctx)).First(&product, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("find product %d: %w", id, err)
	}
	return product, nil
}

func (s *store) createProduct(ctx context.Context, product *Product) error {
	if err := s.db.WithContext(ctx).Create(product).Error; err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	return nil
}

// updateProduct writes only the given columns; GORM also sets updated_at.
// Showing a product is checked again here, with the product locked.
func (s *store) updateProduct(ctx context.Context, id int, changes map[string]any) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockProduct(tx, id); err != nil {
			return err
		}
		if changes["is_active"] == true {
			active, err := countActiveVariants(tx, id)
			if err != nil {
				return err
			}
			if active == 0 {
				return errNoActiveVariant
			}
		}
		if err := tx.Model(&Product{ID: id}).Updates(changes).Error; err != nil {
			return fmt.Errorf("update product %d: %w", id, err)
		}
		return nil
	})
}
