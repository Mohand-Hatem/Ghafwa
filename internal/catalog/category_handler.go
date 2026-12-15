package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	categories []Category
}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{categories: loadSampleCategories()}
}

func (h *CategoryHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/categories", h.ListCategories)
}

func (h *CategoryHandler) ListCategories(c *gin.Context) {
	c.JSON(http.StatusOK, h.categories)
}
