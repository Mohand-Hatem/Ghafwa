package cart

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	handler *handler
}

// New takes the catalog lookup, and how to read the signed-in user from a request.
func New(db *gorm.DB, variants VariantFinder, userID func(*gin.Context) int) *Module {
	s := &service{store: &store{db: db}, variants: variants}
	return &Module{handler: &handler{service: s, userID: userID}}
}

// RegisterRoutes mounts the cart endpoints. The caller must require sign in on the group.
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.registerRoutes(router)
}
