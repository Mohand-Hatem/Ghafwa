// Package catalog is the product catalog module: categories, products, variants and images.
// Other packages use only New and RegisterRoutes; everything else is private to the module.
package catalog

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	categories *categoryHandler
	products   *productHandler
}

func New(db *gorm.DB) *Module {
	data := newStore(db)
	return &Module{
		categories: newCategoryHandler(data),
		products:   newProductHandler(data),
	}
}

// RegisterRoutes mounts the catalog endpoints on the given router group.
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.categories.registerRoutes(router)
	m.products.registerRoutes(router)
}
