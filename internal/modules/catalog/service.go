package catalog

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// ErrDuplicate means a category name or slug is already used.
var ErrDuplicate = errors.New("a category with this name or slug already exists")

// invalidInput lists every field that breaks a rule of the shop.
type invalidInput []attributeProblem

func (invalidInput) Error() string { return "invalid input" }

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// adminStore is what the service needs from the data layer.
type adminStore interface {
	findCategory(ctx context.Context, id int) (Category, error)
	createCategory(ctx context.Context, category *Category) error
	updateCategory(ctx context.Context, id int, changes map[string]any) error
	ListProducts(ctx context.Context, filter ProductFilter) ([]Product, int, error)
	findProduct(ctx context.Context, id int) (Product, error)
	createProduct(ctx context.Context, product *Product) error
	updateProduct(ctx context.Context, id int, changes map[string]any) error
	findVariant(ctx context.Context, id int) (ProductVariant, error)
	createVariant(ctx context.Context, variant *ProductVariant) error
	updateVariant(ctx context.Context, productID, id int, changes map[string]any) error
	changePriceAndStock(ctx context.Context, id int, price *int64, stockChange int) error
	createImage(ctx context.Context, image *ProductImage) error
	deleteImage(ctx context.Context, id int) (ProductImage, error)
}

// service holds the rules for changing the catalog. It knows nothing about HTTP.
type service struct {
	store  adminStore
	images ImageStorage // nil when upload is not configured
}

// categoryUpdate and productUpdate hold only what the caller sent: nil means "leave it".
type categoryUpdate struct {
	NameEn, NameAr, ImageURL *string
}

type productUpdate struct {
	NameEn, NameAr, DescriptionEn, DescriptionAr *string
	Specs                                        JSONMap
	IsActive                                     *bool
}

func (s *service) createCategory(ctx context.Context, category Category) (Category, error) {
	category.NameEn = strings.TrimSpace(category.NameEn)
	category.NameAr = strings.TrimSpace(category.NameAr)

	var problems invalidInput
	problems.require("name_en", category.NameEn)
	problems.require("name_ar", category.NameAr)
	if !slugPattern.MatchString(category.Slug) {
		problems.add("slug", "must be lower case letters and digits joined by -")
	}
	if category.ImageURL != nil && *category.ImageURL == "" {
		category.ImageURL = nil
	}
	if category.ImageURL != nil && !isWebURL(*category.ImageURL) {
		problems.add("image_url", "must be an http or https address")
	}
	if problems != nil {
		return Category{}, problems
	}
	return category, s.store.createCategory(ctx, &category)
}

// updateCategory cannot change the slug: the attribute rules depend on it.
func (s *service) updateCategory(ctx context.Context, id int, update categoryUpdate) (Category, error) {
	var problems invalidInput
	changes := map[string]any{}
	problems.name(changes, "name_en", update.NameEn)
	problems.name(changes, "name_ar", update.NameAr)
	if update.ImageURL != nil {
		switch {
		case *update.ImageURL == "":
			changes["image_url"] = nil // an empty string removes the image
		case isWebURL(*update.ImageURL):
			changes["image_url"] = *update.ImageURL
		default:
			problems.add("image_url", "must be an http or https address")
		}
	}
	if problems != nil {
		return Category{}, problems
	}
	// Only the sent columns are written, so two admins editing different fields do not undo each other.
	if len(changes) > 0 {
		if err := s.store.updateCategory(ctx, id, changes); err != nil {
			return Category{}, err
		}
	}
	return s.store.findCategory(ctx, id)
}

// createProduct always creates a hidden product: it has no variant to sell yet.
func (s *service) createProduct(ctx context.Context, product Product) (Product, error) {
	product.NameEn = strings.TrimSpace(product.NameEn)
	product.NameAr = strings.TrimSpace(product.NameAr)
	product.IsActive = false

	var problems invalidInput
	problems.require("name_en", product.NameEn)
	problems.require("name_ar", product.NameAr)

	category, err := s.store.findCategory(ctx, product.CategoryID)
	switch {
	case errors.Is(err, ErrNotFound):
		problems.add("category_id", "no such category")
	case err != nil:
		return Product{}, err
	default:
		problems = append(problems, checkSpecs(category.Slug, product.Specs)...)
	}
	if problems != nil {
		return Product{}, problems
	}
	if err := s.store.createProduct(ctx, &product); err != nil {
		return Product{}, err
	}
	return s.store.findProduct(ctx, product.ID)
}

// updateProduct cannot move a product to another category: its specs and variants follow that category's rules.
func (s *service) updateProduct(ctx context.Context, id int, update productUpdate) (Product, error) {
	product, err := s.store.findProduct(ctx, id)
	if err != nil {
		return Product{}, err
	}

	var problems invalidInput
	changes := map[string]any{}
	problems.name(changes, "name_en", update.NameEn)
	problems.name(changes, "name_ar", update.NameAr)
	if update.DescriptionEn != nil {
		changes["description_en"] = *update.DescriptionEn
	}
	if update.DescriptionAr != nil {
		changes["description_ar"] = *update.DescriptionAr
	}
	if update.Specs != nil {
		category, err := s.store.findCategory(ctx, product.CategoryID)
		if err != nil {
			return Product{}, err
		}
		problems = append(problems, checkSpecs(category.Slug, update.Specs)...)
		changes["specs"] = update.Specs // replaces all the specs
	}
	if update.IsActive != nil {
		if *update.IsActive && !hasActiveVariant(product) {
			problems = append(problems, noActiveVariantError)
		}
		changes["is_active"] = *update.IsActive
	}
	if problems != nil {
		return Product{}, problems
	}
	if len(changes) > 0 {
		err := s.store.updateProduct(ctx, id, changes)
		if errors.Is(err, errNoActiveVariant) { // the last one was hidden a moment ago
			return Product{}, invalidInput{noActiveVariantError}
		}
		if err != nil {
			return Product{}, err
		}
	}
	return s.store.findProduct(ctx, id)
}

func hasActiveVariant(product Product) bool {
	for _, variant := range product.Variants {
		if variant.IsActive {
			return true
		}
	}
	return false
}

func (p *invalidInput) add(field, message string) {
	*p = append(*p, attributeProblem{Field: field, Message: message})
}

func (p *invalidInput) require(field, value string) {
	if value == "" {
		p.add(field, "is required")
	}
}

// name checks an optional new name and records it as a change.
func (p *invalidInput) name(changes map[string]any, column string, value *string) {
	if value == nil {
		return
	}
	trimmed := strings.TrimSpace(*value)
	p.require(column, trimmed)
	changes[column] = trimmed
}

// isWebURL rejects addresses such as javascript: that a browser would run.
func isWebURL(address string) bool {
	parsed, err := url.Parse(address)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
