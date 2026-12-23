package cart

import (
	"context"
	"errors"
)

const maxQuantity = 10

var (
	errQuantity       = errors.New("quantity must be between 1 and 10")
	errNotFound       = errors.New("this item is not available")
	errNotEnoughStock = errors.New("not enough stock")
)

// itemStore is what the service needs from the data layer.
type itemStore interface {
	list(ctx context.Context, userID int) ([]cartItem, error)
	save(ctx context.Context, item cartItem) error
	remove(ctx context.Context, userID, variantID int) error
	clear(ctx context.Context, userID int) error
}

type service struct {
	store    itemStore
	variants VariantFinder
}

func (s *service) view(ctx context.Context, userID int) (Cart, error) {
	cart := Cart{Items: []Line{}}

	items, err := s.store.list(ctx, userID)
	if err != nil {
		return Cart{}, err
	}
	ids := make([]int, len(items))
	for i, item := range items {
		ids[i] = item.VariantID
	}
	found, err := s.variants.Variants(ctx, ids)
	if err != nil {
		return Cart{}, err
	}
	byID := make(map[int]Variant, len(found))
	for _, v := range found {
		byID[v.VariantID] = v
	}

	for _, item := range items {
		v, ok := byID[item.VariantID]
		if !ok {
			continue // deleted between the two reads
		}
		line := Line{
			VariantID: v.VariantID, ProductID: v.ProductID,
			NameEn: v.NameEn, NameAr: v.NameAr, SKU: v.SKU, Options: v.Options,
			PriceInPiasters: v.PriceInPiasters,
			Quantity:        item.Quantity,
			LineTotal:       v.PriceInPiasters * int64(item.Quantity),
			Available:       v.Visible && v.StockQuantity >= item.Quantity,
		}
		if line.Available {
			cart.Total += line.LineTotal
		}
		cart.Items = append(cart.Items, line)
	}
	return cart, nil
}

func (s *service) setQuantity(ctx context.Context, userID, variantID, quantity int) error {
	if quantity < 1 || quantity > maxQuantity {
		return errQuantity
	}
	found, err := s.variants.Variants(ctx, []int{variantID})
	if err != nil {
		return err
	}
	if len(found) == 0 || !found[0].Visible {
		return errNotFound
	}
	if found[0].StockQuantity < quantity {
		return errNotEnoughStock
	}
	return s.store.save(ctx, cartItem{UserID: userID, VariantID: variantID, Quantity: quantity})
}
