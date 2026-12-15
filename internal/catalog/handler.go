package catalog

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	products []Product
}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{products: loadSampleProducts()}
}

func (h *ProductHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/products", h.ListProducts)
	router.GET("/products/:id", h.GetProductByID)
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	categoryIDParam := c.Query("category_id")
	if categoryIDParam == "" {
		c.JSON(http.StatusOK, h.products)
		return
	}

	categoryID, err := strconv.Atoi(categoryIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}

	// make (not a nil slice) so an empty result is encoded as [] and not null.
	filteredProducts := make([]Product, 0)
	for _, product := range h.products {
		if product.CategoryID == categoryID {
			filteredProducts = append(filteredProducts, product)
		}
	}
	c.JSON(http.StatusOK, filteredProducts)
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	for _, product := range h.products {
		if product.ID == productID {
			c.JSON(http.StatusOK, product)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
}
