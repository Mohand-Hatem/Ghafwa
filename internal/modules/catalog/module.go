// Package catalog is the product catalog module: categories, products, variants and images.
// Other packages use only New, RegisterRoutes, RegisterAdminRoutes, RegisterStaffRoutes and Variants; everything else is private to the module.
package catalog

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	data       *store
	categories *categoryHandler
	products   *productHandler
	admin      *adminHandler
}

// New takes where to keep image files; nil turns image upload off.
func New(db *gorm.DB, images ImageStorage) *Module {
	data := newStore(db)
	return &Module{
		data:       data,
		categories: newCategoryHandler(data),
		products:   newProductHandler(data),
		admin:      &adminHandler{service: &service{store: data, images: images}},
	}
}

// RegisterRoutes mounts the catalog endpoints on the given router group.
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.categories.registerRoutes(router)
	m.products.registerRoutes(router)
}

// RegisterAdminRoutes mounts the endpoints that change the catalog.
// The caller must put authentication and the role check on the group.
func (m *Module) RegisterAdminRoutes(router *gin.RouterGroup) {
	m.admin.registerRoutes(router)
}

// RegisterStaffRoutes mounts what an assistant may do too: see all products,
// and change prices and stock. The caller guards the group.
func (m *Module) RegisterStaffRoutes(router *gin.RouterGroup) {
	m.admin.registerStaffRoutes(router)
}
