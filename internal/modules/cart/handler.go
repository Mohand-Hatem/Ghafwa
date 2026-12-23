package cart

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

type handler struct {
	service *service
	userID  func(*gin.Context) int
}

type setQuantityRequest struct {
	Quantity int `json:"quantity" binding:"required"`
}

func (h *handler) registerRoutes(router *gin.RouterGroup) {
	router.GET("", h.View)
	router.PUT("/items/:variant_id", h.SetQuantity)
	router.DELETE("/items/:variant_id", h.Remove)
	router.DELETE("", h.Clear)
}

// @Summary  Show my cart
// @Tags     cart
// @Produce  json
// @Security BearerAuth
// @Success  200 {object} Cart
// @Failure  401 {object} httpx.ErrorBody
// @Failure  500 {object} httpx.ErrorBody
// @Router   /api/v1/cart [get]
func (h *handler) View(c *gin.Context) {
	cart, err := h.service.view(c.Request.Context(), h.userID(c))
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, cart)
}

// @Summary     Set the quantity of a variant in my cart
// @Description Adds the variant when it is not in the cart yet. The quantity replaces the old one, it is not added to it.
// @Tags        cart
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       variant_id path     int                true "Variant id"
// @Param       body       body     setQuantityRequest true "Quantity, 1 to 10"
// @Success     200        {object} Cart
// @Failure     400        {object} httpx.ErrorBody
// @Failure     401        {object} httpx.ErrorBody
// @Failure     404        {object} httpx.ErrorBody
// @Failure     409        {object} httpx.ErrorBody
// @Failure     500        {object} httpx.ErrorBody
// @Router      /api/v1/cart/items/{variant_id} [put]
func (h *handler) SetQuantity(c *gin.Context) {
	variantID, ok := variantParam(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
	var request setQuantityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}

	err := h.service.setQuantity(c.Request.Context(), h.userID(c), variantID, request.Quantity)
	switch {
	case errors.Is(err, errQuantity):
		httpx.InvalidFields(c, []httpx.FieldError{{Field: "quantity", Message: err.Error()}})
	case errors.Is(err, errNotFound):
		httpx.NotFound(c, err.Error())
	case errors.Is(err, errNotEnoughStock):
		httpx.Conflict(c, err.Error())
	case err != nil:
		httpx.Internal(c, err)
	default:
		h.View(c)
	}
}

// @Summary  Remove a variant from my cart
// @Tags     cart
// @Security BearerAuth
// @Param    variant_id path int true "Variant id"
// @Success  204
// @Failure  400 {object} httpx.ErrorBody
// @Failure  401 {object} httpx.ErrorBody
// @Failure  500 {object} httpx.ErrorBody
// @Router   /api/v1/cart/items/{variant_id} [delete]
func (h *handler) Remove(c *gin.Context) {
	variantID, ok := variantParam(c)
	if !ok {
		return
	}
	if err := h.service.store.remove(c.Request.Context(), h.userID(c), variantID); err != nil {
		httpx.Internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary  Empty my cart
// @Tags     cart
// @Security BearerAuth
// @Success  204
// @Failure  401 {object} httpx.ErrorBody
// @Failure  500 {object} httpx.ErrorBody
// @Router   /api/v1/cart [delete]
func (h *handler) Clear(c *gin.Context) {
	if err := h.service.store.clear(c.Request.Context(), h.userID(c)); err != nil {
		httpx.Internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func variantParam(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("variant_id"))
	if err != nil {
		httpx.BadRequest(c, "invalid variant id")
		return 0, false
	}
	return id, true
}
