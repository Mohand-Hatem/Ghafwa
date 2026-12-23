package catalog

import (
	"errors"
	"io"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

const maxImageBytes = 5 << 20

var imageTypes = []string{"image/jpeg", "image/png", "image/webp"}

type addImageRequest struct {
	AltTextEn string `form:"alt_text_en" binding:"required,max=300"`
	AltTextAr string `form:"alt_text_ar" binding:"required,max=300"`
	VariantID *int   `form:"variant_id" binding:"omitempty,min=1"`
	SortOrder int    `form:"sort_order" binding:"min=0,max=1000"`
}

// AddImage godoc
//
// @Summary     Upload a product image (admin)
// @Description JPEG, PNG or WebP, up to 5 MB.
// @Tags        admin
// @Accept      mpfd
// @Produce     json
// @Security    BearerAuth
// @Param       id          path     int    true  "Product id"
// @Param       file        formData file   true  "The image"
// @Param       alt_text_en formData string true  "What the picture shows, in English"
// @Param       alt_text_ar formData string true  "What the picture shows, in Arabic"
// @Param       variant_id  formData int    false "Only for this variant"
// @Param       sort_order  formData int    false "Lower numbers come first"
// @Success     201         {object} ProductImage
// @Failure     400         {object} httpx.ErrorBody
// @Failure     401         {object} httpx.ErrorBody
// @Failure     403         {object} httpx.ErrorBody
// @Failure     404         {object} httpx.ErrorBody
// @Failure     500         {object} httpx.ErrorBody
// @Failure     503         {object} httpx.ErrorBody
// @Router      /api/v1/admin/products/{id}/images [post]
func (h *adminHandler) AddImage(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	// The extra room is for the other form fields.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImageBytes+64<<10)
	var request addImageRequest
	if err := c.ShouldBindWith(&request, binding.FormMultipart); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.BadRequest(c, "the file is larger than 5 MB")
			return
		}
		httpx.Validation(c, err)
		return
	}
	header, err := c.FormFile("file")
	if err != nil {
		httpx.BadRequest(c, "send the image in the file field")
		return
	}
	if header.Size > maxImageBytes {
		httpx.BadRequest(c, "the file is larger than 5 MB")
		return
	}
	file, err := header.Open()
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	defer func() { _ = file.Close() }()

	// The type comes from the first bytes of the file, not from its name or headers.
	start := make([]byte, 512)
	n, err := file.Read(start)
	if (err != nil && err != io.EOF) || !slices.Contains(imageTypes, http.DetectContentType(start[:n])) {
		httpx.BadRequest(c, "the file must be a JPEG, PNG or WebP image")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		httpx.Internal(c, err)
		return
	}

	image, err := h.service.addImage(c.Request.Context(), ProductImage{
		ProductID: id, VariantID: request.VariantID, SortOrder: request.SortOrder,
		AltTextEn: request.AltTextEn, AltTextAr: request.AltTextAr,
	}, file)
	if err != nil {
		writeError(c, err, "product not found")
		return
	}
	c.JSON(http.StatusCreated, image)
}

// DeleteImage godoc
//
// @Summary  Delete a product image (admin)
// @Tags     admin
// @Security BearerAuth
// @Param    id path int true "Image id"
// @Success  204
// @Failure  400 {object} httpx.ErrorBody
// @Failure  401 {object} httpx.ErrorBody
// @Failure  403 {object} httpx.ErrorBody
// @Failure  404 {object} httpx.ErrorBody
// @Failure  500 {object} httpx.ErrorBody
// @Router   /api/v1/admin/images/{id} [delete]
func (h *adminHandler) DeleteImage(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.deleteImage(c.Request.Context(), id); err != nil {
		writeError(c, err, "image not found")
		return
	}
	c.Status(http.StatusNoContent)
}
