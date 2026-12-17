package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// productReader is the only thing the handler needs from the data layer.
// *store satisfies it, and tests can use a fake.
type productReader interface {
	ListProducts(ctx context.Context, categoryID *int) ([]Product, error)
	GetProduct(ctx context.Context, id int) (Product, error)
}

type productHandler struct {
	reader productReader
}

func newProductHandler(reader productReader) *productHandler {
	return &productHandler{reader: reader}
}

func (h *productHandler) registerRoutes(router *gin.RouterGroup) {
	router.GET("/products", h.ListProducts)
	router.GET("/products/:id", h.GetProductByID)
}

// ListProducts godoc
//
// @Summary     List products
// @Description Returns active products with their variants and images. Use category_id to keep only one category.
// @Tags        catalog
// @Produce     json
// @Param       category_id query    int false "Only products of this category"
// @Success     200         {array}  Product
// @Failure     400         {object} map[string]string
// @Failure     500         {object} map[string]string
// @Router      /api/v1/products [get]
func (h *productHandler) ListProducts(c *gin.Context) {
	// nil means "no filter": the client did not send category_id.
	var categoryID *int
	if param := c.Query("category_id"); param != "" {
		id, err := strconv.Atoi(param)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
			return
		}
		categoryID = &id
	}

	products, err := h.reader.ListProducts(c.Request.Context(), categoryID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, products)
}

// GetProductByID godoc
//
// @Summary     Get one product
// @Description Returns an active product with its variants and images.
// @Tags        catalog
// @Produce     json
// @Param       id  path     int true "Product id"
// @Success     200 {object} Product
// @Failure     400 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /api/v1/products/{id} [get]
func (h *productHandler) GetProductByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	product, err := h.reader.GetProduct(c.Request.Context(), productID)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, product)
}
