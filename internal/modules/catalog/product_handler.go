package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

// productReader is the only thing the handler needs from the data layer.
// *store satisfies it, and tests can use a fake.
type productReader interface {
	ListProducts(ctx context.Context, filter ProductFilter) ([]Product, int, error)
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

// listProductsQuery is the query string of GET /products.
// The form tag names the parameter and its default, the binding tag holds the rules.
type listProductsQuery struct {
	CategoryID *int `form:"category_id" binding:"omitempty,min=1"`
	Page       int  `form:"page,default=1" binding:"min=1,max=100000"`
	PageSize   int  `form:"page_size,default=20" binding:"min=1,max=100"`

	Search   string `form:"q" binding:"max=100"`
	Size     string `form:"size" binding:"max=20"`
	MinPrice *int64 `form:"min_price" binding:"omitempty,min=0"`
	MaxPrice *int64 `form:"max_price" binding:"omitempty,min=0"`
	Sort     string `form:"sort" binding:"omitempty,oneof=newest price_asc price_desc"`
}

func (q listProductsQuery) filter() ProductFilter {
	return ProductFilter{
		CategoryID: q.CategoryID,
		Search:     q.Search,
		Size:       q.Size,
		MinPrice:   q.MinPrice,
		MaxPrice:   q.MaxPrice,
		Sort:       q.Sort,
		Limit:      q.PageSize,
		Offset:     (q.Page - 1) * q.PageSize,
	}
}

// ListProducts godoc
//
// @Summary     List products
// @Description Returns one page of active products with their variants and images, and the total number of matches. Use category_id to keep only one category.
// @Tags        catalog
// @Produce     json
// @Param       category_id query    int false "Only products of this category" minimum(1)
// @Param       q           query    string false "Words to find, in Arabic or English" maxlength(100)
// @Param       size        query    string false "Only products available in this size, like 160x200"
// @Param       min_price   query    int    false "Lowest variant price in piasters" minimum(0)
// @Param       max_price   query    int    false "Highest variant price in piasters" minimum(0)
// @Param       sort        query    string false "Order of the results" Enums(newest, price_asc, price_desc)
// @Param       page        query    int false "Page number"                   minimum(1) maximum(100000) default(1)
// @Param       page_size   query    int false "Products per page"             minimum(1) maximum(100)    default(20)
// @Success     200         {object} ProductList
// @Failure     400         {object} httpx.ErrorBody
// @Failure     500         {object} httpx.ErrorBody
// @Router      /api/v1/products [get]
func (h *productHandler) ListProducts(c *gin.Context) {
	var query listProductsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		httpx.Validation(c, err)
		return
	}

	products, total, err := h.reader.ListProducts(c.Request.Context(), query.filter())
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, ProductList{Items: products, Page: query.Page, PageSize: query.PageSize, Total: total})
}

// GetProductByID godoc
//
// @Summary     Get one product
// @Description Returns an active product with its variants and images.
// @Tags        catalog
// @Produce     json
// @Param       id  path     int true "Product id"
// @Success     200 {object} Product
// @Failure     400 {object} httpx.ErrorBody
// @Failure     404 {object} httpx.ErrorBody
// @Failure     500 {object} httpx.ErrorBody
// @Router      /api/v1/products/{id} [get]
func (h *productHandler) GetProductByID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		httpx.BadRequest(c, "invalid product id")
		return
	}

	product, err := h.reader.GetProduct(c.Request.Context(), productID)
	if errors.Is(err, ErrNotFound) {
		httpx.NotFound(c, "product not found")
		return
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, product)
}
