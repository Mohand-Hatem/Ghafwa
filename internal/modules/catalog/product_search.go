package catalog

import (
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Values of ProductFilter.Sort. Empty keeps the order of creation.
const (
	sortNewest    = "newest"
	sortPriceAsc  = "price_asc"
	sortPriceDesc = "price_desc"
)

// likeEscaper makes % and _ in a search word ordinary characters.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// applySearch keeps the products that contain every word, in any field or language.
func applySearch(query *gorm.DB, search string) *gorm.DB {
	for _, word := range strings.Fields(search) {
		// The word goes through the same function as the stored text.
		query = query.Where("search_text LIKE '%' || normalize_search(?) || '%'", likeEscaper.Replace(word))
	}
	return query
}

// variantCondition is what one variant must satisfy. Size and price are tested
// on the same variant, so a cheap small size cannot stand in for a large one.
func variantCondition(filter ProductFilter) (string, []any) {
	condition := "product_variants.product_id = products.id"
	var args []any
	if !filter.IncludeHidden {
		condition += " AND product_variants.is_active"
	}
	if filter.Size != "" {
		condition += " AND product_variants.options->>'size' = ?"
		args = append(args, filter.Size)
	}
	if filter.MinPrice != nil {
		condition += " AND product_variants.price_in_piasters >= ?"
		args = append(args, *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		condition += " AND product_variants.price_in_piasters <= ?"
		args = append(args, *filter.MaxPrice)
	}
	return condition, args
}

func applyVariantFilter(query *gorm.DB, filter ProductFilter) *gorm.DB {
	if filter.Size == "" && filter.MinPrice == nil && filter.MaxPrice == nil {
		return query
	}
	condition, args := variantCondition(filter)
	return query.Where("EXISTS (SELECT 1 FROM product_variants WHERE "+condition+")", args...)
}

// applySort orders the page. The id breaks ties, so pages never overlap.
func applySort(query *gorm.DB, filter ProductFilter) *gorm.DB {
	switch filter.Sort {
	case sortNewest:
		return query.Order("created_at DESC, id DESC")
	case sortPriceAsc, sortPriceDesc:
		direction := "ASC"
		if filter.Sort == sortPriceDesc {
			direction = "DESC"
		}
		// The price of a product is its cheapest variant that matches the filter.
		condition, args := variantCondition(filter)
		return query.Clauses(clause.OrderBy{Expression: clause.Expr{
			SQL: "(SELECT min(price_in_piasters) FROM product_variants WHERE " + condition + ") " +
				direction + " NULLS LAST, products.id",
			Vars: args,
		}})
	default:
		return query.Order("id")
	}
}
