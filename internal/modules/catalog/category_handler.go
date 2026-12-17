package catalog

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// categoryLister is the only thing the handler needs from the data layer.
// *store satisfies it, and tests can use a fake.
type categoryLister interface {
	ListCategories(ctx context.Context) ([]Category, error)
}

type categoryHandler struct {
	lister categoryLister
}

func newCategoryHandler(lister categoryLister) *categoryHandler {
	return &categoryHandler{lister: lister}
}

func (h *categoryHandler) registerRoutes(router *gin.RouterGroup) {
	router.GET("/categories", h.ListCategories)
}

// ListCategories godoc
//
// @Summary     List categories
// @Description Returns every product category, ordered by id.
// @Tags        catalog
// @Produce     json
// @Success     200 {array}  Category
// @Failure     500 {object} map[string]string
// @Router      /api/v1/categories [get]
func (h *categoryHandler) ListCategories(c *gin.Context) {
	categories, err := h.lister.ListCategories(c.Request.Context())
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, categories)
}
