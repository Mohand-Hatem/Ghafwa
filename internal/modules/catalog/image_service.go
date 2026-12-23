package catalog

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
)

// ImageStorage keeps image files. The database only keeps their addresses.
type ImageStorage interface {
	Upload(ctx context.Context, file io.Reader) (url, publicID string, err error)
	Delete(ctx context.Context, publicID string) error
}

var errImagesUnavailable = errors.New("image upload is not configured")

// addImage uploads the file and records it. The input is checked first, so a
// refused request leaves nothing in the image host.
func (s *service) addImage(ctx context.Context, image ProductImage, file io.Reader) (ProductImage, error) {
	if s.images == nil {
		return ProductImage{}, errImagesUnavailable
	}
	product, err := s.store.findProduct(ctx, image.ProductID)
	if err != nil {
		return ProductImage{}, err
	}

	image.AltTextEn = strings.TrimSpace(image.AltTextEn)
	image.AltTextAr = strings.TrimSpace(image.AltTextAr)
	var problems invalidInput
	problems.require("alt_text_en", image.AltTextEn)
	problems.require("alt_text_ar", image.AltTextAr)
	if image.VariantID != nil && !slices.ContainsFunc(product.Variants, func(v ProductVariant) bool { return v.ID == *image.VariantID }) {
		problems.add("variant_id", "this product has no such variant")
	}
	if problems != nil {
		return ProductImage{}, problems
	}

	url, publicID, err := s.images.Upload(ctx, file)
	if err != nil {
		return ProductImage{}, err
	}
	image.URL, image.PublicID = url, &publicID
	if err := s.store.createImage(ctx, &image); err != nil {
		// The row was not saved, so the file would be lost in the host. The request
		// context may be the reason it failed, so the cleanup does not use it.
		s.removeFile(context.WithoutCancel(ctx), publicID)
		return ProductImage{}, err
	}
	return image, nil
}

// deleteImage removes the row first: a leftover file is harmless, a row that
// points at a missing file shows a broken picture.
func (s *service) deleteImage(ctx context.Context, id int) error {
	image, err := s.store.deleteImage(ctx, id)
	if err != nil {
		return err
	}
	if image.PublicID != nil {
		s.removeFile(context.WithoutCancel(ctx), *image.PublicID)
	}
	return nil
}

// removeFile only logs a failure: the caller's change already happened.
func (s *service) removeFile(ctx context.Context, publicID string) {
	if s.images == nil {
		slog.WarnContext(ctx, "image file left in storage: upload is not configured", "public_id", publicID)
		return
	}
	if err := s.images.Delete(ctx, publicID); err != nil {
		slog.ErrorContext(ctx, "image file left in storage", "public_id", publicID, "error", err)
	}
}
