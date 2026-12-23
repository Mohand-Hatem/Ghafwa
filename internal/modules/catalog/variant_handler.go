package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

type createVariantRequest struct {
	SKU             string  `json:"sku" binding:"required,max=50"`
	Options         JSONMap `json:"options"`
	PriceInPiasters int64   `json:"price_in_piasters" binding:"required,min=1,max=10000000000"`
	StockQuantity   int     `json:"stock_quantity" binding:"min=0,max=1000000"`
}

type updateVariantRequest struct {
	SKU      *string `json:"sku" binding:"omitempty,max=50"`
	Options  JSONMap `json:"options"`
	IsActive *bool   `json:"is_active"`
}

type priceStockRequest struct {
	PriceInPiasters *int64 `json:"price_in_piasters" binding:"omitempty,min=1,max=10000000000"`
	// StockChange is added to the stock: 5 received, -2 damaged.
	StockChange int `json:"stock_change" binding:"min=-1000000,max=1000000"`
}

type adminVariant struct {
	ProductVariant
	IsActive bool `json:"is_active"`
}

func toAdminVariant(variant ProductVariant) adminVariant {
	return adminVariant{ProductVariant: variant, IsActive: variant.IsActive}
}

// CreateVariant godoc
//
// @Summary  Add a variant to a product (admin)
// @Tags     admin
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    id   path     int                  true "Product id"
// @Param    body body     createVariantRequest true "Variant"
// @Success  201  {object} adminVariant
// @Failure  400  {object} httpx.ErrorBody
// @Failure  401  {object} httpx.ErrorBody
// @Failure  403  {object} httpx.ErrorBody
// @Failure  404  {object} httpx.ErrorBody
// @Failure  409  {object} httpx.ErrorBody
// @Failure  500  {object} httpx.ErrorBody
// @Router   /api/v1/admin/products/{id}/variants [post]
func (h *adminHandler) CreateVariant(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var request createVariantRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	variant, err := h.service.createVariant(c.Request.Context(), ProductVariant{
		ProductID: id, SKU: request.SKU, Options: request.Options,
		PriceInPiasters: request.PriceInPiasters, StockQuantity: request.StockQuantity,
	})
	if err != nil {
		writeError(c, err, "product not found")
		return
	}
	c.JSON(http.StatusCreated, toAdminVariant(variant))
}

// UpdateVariant godoc
//
// @Summary     Change, show or hide a variant (admin)
// @Description Only the fields that are sent are changed. Hiding the last active variant also hides the product.
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id   path     int                  true "Variant id"
// @Param       body body     updateVariantRequest true "Changes"
// @Success     200  {object} adminVariant
// @Failure     400  {object} httpx.ErrorBody
// @Failure     401  {object} httpx.ErrorBody
// @Failure     403  {object} httpx.ErrorBody
// @Failure     404  {object} httpx.ErrorBody
// @Failure     409  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/admin/variants/{id} [patch]
func (h *adminHandler) UpdateVariant(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var request updateVariantRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	variant, err := h.service.updateVariant(c.Request.Context(), id, variantUpdate(request))
	if err != nil {
		writeError(c, err, "variant not found")
		return
	}
	c.JSON(http.StatusOK, toAdminVariant(variant))
}

// ChangePriceAndStock godoc
//
// @Summary     Change price and stock (admin, assistant)
// @Description stock_change is added to the current stock and can be negative. Sending the same request twice adds twice.
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id   path     int               true "Variant id"
// @Param       body body     priceStockRequest true "New price and stock difference"
// @Success     200  {object} adminVariant
// @Failure     400  {object} httpx.ErrorBody
// @Failure     401  {object} httpx.ErrorBody
// @Failure     403  {object} httpx.ErrorBody
// @Failure     404  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/admin/variants/{id}/price-stock [patch]
func (h *adminHandler) ChangePriceAndStock(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var request priceStockRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	if request.PriceInPiasters == nil && request.StockChange == 0 {
		httpx.BadRequest(c, "send price_in_piasters or stock_change")
		return
	}
	variant, err := h.service.changePriceAndStock(c.Request.Context(), id, request.PriceInPiasters, request.StockChange)
	if err != nil {
		writeError(c, err, "variant not found")
		return
	}
	c.JSON(http.StatusOK, toAdminVariant(variant))
}
