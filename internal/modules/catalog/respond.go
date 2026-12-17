package catalog

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// internalError logs the real error and sends the client a generic 500,
// so internal details never leak.
func internalError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
