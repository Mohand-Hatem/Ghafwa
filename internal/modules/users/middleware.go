package users

import (
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

const (
	userIDKey = "user_id"
	roleKey   = "user_role"
)

// RequireAuth lets a request through only with a valid access token in the
// "Authorization: Bearer <token>" header. It trusts the token and does not read
// the database, so a blocked account keeps access until the token expires.
func (m *Module) RequireAuth() gin.HandlerFunc {
	secret := m.handler.service.config.JWTSecret
	return func(c *gin.Context) {
		token, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		userID, role, err := parseAccessToken(token, secret)
		if !found || err != nil {
			httpx.Unauthorized(c, "sign in required")
			c.Abort() // without this the next handler would still run
			return
		}
		c.Set(userIDKey, userID)
		c.Set(roleKey, role)
		c.Next()
	}
}

// RequireRole lets a request through only for the listed roles. Put it after
// RequireAuth; on its own it rejects everyone.
func (m *Module) RequireRole(roles ...Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get(roleKey)
		if userRole, ok := role.(Role); !ok || !slices.Contains(roles, userRole) {
			httpx.Forbidden(c, "you are not allowed to do this")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentUserID returns the user that RequireAuth let in.
func CurrentUserID(c *gin.Context) int {
	return c.GetInt(userIDKey)
}
