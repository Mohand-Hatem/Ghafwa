package catalog

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

const maxAdminBodyBytes = 64 << 10

type adminHandler struct {
	service *service
}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAdminBodyBytes)
}

// The caller protects both groups. Admin only:
func (h *adminHandler) registerRoutes(router *gin.RouterGroup) {
	group := router.Group("", limitBody)
	group.POST("/categories", h.CreateCategory)
	group.PATCH("/categories/:id", h.UpdateCategory)
	group.POST("/products", h.CreateProduct)
	group.PATCH("/products/:id", h.UpdateProduct)
	group.POST("/products/:id/variants", h.CreateVariant)
	group.PATCH("/variants/:id", h.UpdateVariant)
	group.DELETE("/images/:id", h.DeleteImage)
	// Not in the group above: an upload needs a much larger body limit.
	router.POST("/products/:id/images", h.AddImage)
}

// Admin and assistant:
func (h *adminHandler) registerStaffRoutes(router *gin.RouterGroup) {
	group := router.Group("", limitBody)
	group.GET("/products", h.ListProducts)
	group.PATCH("/variants/:id/price-stock", h.ChangePriceAndStock)
}

type createCategoryRequest struct {
	NameEn   string  `json:"name_en" binding:"required,max=200"`
	NameAr   string  `json:"name_ar" binding:"required,max=200"`
	Slug     string  `json:"slug" binding:"required,max=100"`
	ImageURL *string `json:"image_url" binding:"omitempty,max=500"`
}

type updateCategoryRequest struct {
	NameEn   *string `json:"name_en" binding:"omitempty,max=200"`
	NameAr   *string `json:"name_ar" binding:"omitempty,max=200"`
	ImageURL *string `json:"image_url" binding:"omitempty,max=500"`
}

type createProductRequest struct {
	CategoryID    int     `json:"category_id" binding:"required,min=1"`
	NameEn        string  `json:"name_en" binding:"required,max=200"`
	NameAr        string  `json:"name_ar" binding:"required,max=200"`
	DescriptionEn string  `json:"description_en" binding:"max=5000"`
	DescriptionAr string  `json:"description_ar" binding:"max=5000"`
	Specs         JSONMap `json:"specs"`
}

// A field that is left out is not changed.
type updateProductRequest struct {
	NameEn        *string `json:"name_en" binding:"omitempty,max=200"`
	NameAr        *string `json:"name_ar" binding:"omitempty,max=200"`
	DescriptionEn *string `json:"description_en" binding:"omitempty,max=5000"`
	DescriptionAr *string `json:"description_ar" binding:"omitempty,max=5000"`
	Specs         JSONMap `json:"specs"`
	IsActive      *bool   `json:"is_active"`
}

// adminProduct shows what customers do not see.
type adminProduct struct {
	Product
	IsActive bool           `json:"is_active"`
	Variants []adminVariant `json:"variants"` // hides Product.Variants, to add is_active
}

type adminProductList struct {
	Items    []adminProduct `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int            `json:"total"`
}

func toAdminProduct(product Product) adminProduct {
	variants := make([]adminVariant, len(product.Variants))
	for i, variant := range product.Variants {
		variants[i] = toAdminVariant(variant)
	}
	return adminProduct{Product: product, IsActive: product.IsActive, Variants: variants}
}

// CreateCategory godoc
//
// @Summary  Create a category (admin)
// @Tags     admin
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    body body     createCategoryRequest true "Category"
// @Success  201  {object} Category
// @Failure  400  {object} httpx.ErrorBody
// @Failure  401  {object} httpx.ErrorBody
// @Failure  403  {object} httpx.ErrorBody
// @Failure  409  {object} httpx.ErrorBody
// @Failure  500  {object} httpx.ErrorBody
// @Router   /api/v1/admin/categories [post]
func (h *adminHandler) CreateCategory(c *gin.Context) {
	var request createCategoryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	category, err := h.service.createCategory(c.Request.Context(), Category{
		NameEn: request.NameEn, NameAr: request.NameAr, Slug: request.Slug, ImageURL: request.ImageURL,
	})
	if err != nil {
		writeError(c, err, "category not found")
		return
	}
	c.JSON(http.StatusCreated, category)
}

// UpdateCategory godoc
//
// @Summary     Change a category (admin)
// @Description Only the fields that are sent are changed. An empty image_url removes the image. The slug cannot change.
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id   path     int                   true "Category id"
// @Param       body body     updateCategoryRequest true "Changes"
// @Success     200  {object} Category
// @Failure     400  {object} httpx.ErrorBody
// @Failure     401  {object} httpx.ErrorBody
// @Failure     403  {object} httpx.ErrorBody
// @Failure     404  {object} httpx.ErrorBody
// @Failure     409  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/admin/categories/{id} [patch]
func (h *adminHandler) UpdateCategory(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var request updateCategoryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	category, err := h.service.updateCategory(c.Request.Context(), id, categoryUpdate(request))
	if err != nil {
		writeError(c, err, "category not found")
		return
	}
	c.JSON(http.StatusOK, category)
}

// ListProducts godoc
//
// @Summary  List all products, hidden ones included (admin, assistant)
// @Description Also accepts q, size, min_price, max_price and sort, like GET /api/v1/products.
// @Tags     admin
// @Produce  json
// @Security BearerAuth
// @Param    category_id query    int false "Only products of this category" minimum(1)
// @Param    page        query    int false "Page number"                   minimum(1) maximum(100000) default(1)
// @Param    page_size   query    int false "Products per page"             minimum(1) maximum(100)    default(20)
// @Success  200         {object} adminProductList
// @Failure  400         {object} httpx.ErrorBody
// @Failure  401         {object} httpx.ErrorBody
// @Failure  403         {object} httpx.ErrorBody
// @Failure  500         {object} httpx.ErrorBody
// @Router   /api/v1/admin/products [get]
func (h *adminHandler) ListProducts(c *gin.Context) {
	var query listProductsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		httpx.Validation(c, err)
		return
	}
	filter := query.filter()
	filter.IncludeHidden = true
	products, total, err := h.service.store.ListProducts(c.Request.Context(), filter)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]adminProduct, len(products))
	for i, product := range products {
		items[i] = toAdminProduct(product)
	}
	c.JSON(http.StatusOK, adminProductList{Items: items, Page: query.Page, PageSize: query.PageSize, Total: total})
}

// CreateProduct godoc
//
// @Summary     Create a product (admin)
// @Description The product is hidden until it has a variant and is_active is set to true.
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body     createProductRequest true "Product"
// @Success     201  {object} adminProduct
// @Failure     400  {object} httpx.ErrorBody
// @Failure     401  {object} httpx.ErrorBody
// @Failure     403  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/admin/products [post]
func (h *adminHandler) CreateProduct(c *gin.Context) {
	var request createProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	product, err := h.service.createProduct(c.Request.Context(), Product{
		CategoryID: request.CategoryID, NameEn: request.NameEn, NameAr: request.NameAr,
		DescriptionEn: request.DescriptionEn, DescriptionAr: request.DescriptionAr, Specs: request.Specs,
	})
	if err != nil {
		writeError(c, err, "product not found")
		return
	}
	c.JSON(http.StatusCreated, toAdminProduct(product))
}

// UpdateProduct godoc
//
// @Summary     Change, show or hide a product (admin)
// @Description Only the fields that are sent are changed. specs replaces all the specs. The category cannot change.
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id   path     int                  true "Product id"
// @Param       body body     updateProductRequest true "Changes"
// @Success     200  {object} adminProduct
// @Failure     400  {object} httpx.ErrorBody
// @Failure     401  {object} httpx.ErrorBody
// @Failure     403  {object} httpx.ErrorBody
// @Failure     404  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/admin/products/{id} [patch]
func (h *adminHandler) UpdateProduct(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var request updateProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	product, err := h.service.updateProduct(c.Request.Context(), id, productUpdate(request))
	if err != nil {
		writeError(c, err, "product not found")
		return
	}
	c.JSON(http.StatusOK, toAdminProduct(product))
}

func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		httpx.BadRequest(c, "invalid id")
		return 0, false
	}
	return id, true
}

// writeError turns a service error into its HTTP response.
func writeError(c *gin.Context, err error, notFound string) {
	var invalid invalidInput
	switch {
	case errors.As(err, &invalid):
		fields := make([]httpx.FieldError, len(invalid))
		for i, problem := range invalid {
			fields[i] = httpx.FieldError(problem)
		}
		httpx.InvalidFields(c, fields)
	case errors.Is(err, errImagesUnavailable):
		httpx.Unavailable(c, err.Error())
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(c, notFound)
	case errors.Is(err, ErrDuplicate), errors.Is(err, ErrDuplicateVariant):
		httpx.Conflict(c, err.Error())
	default:
		httpx.Internal(c, err)
	}
}
