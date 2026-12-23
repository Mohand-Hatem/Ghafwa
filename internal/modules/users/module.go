package users

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Config holds the token and cookie settings.
type Config struct {
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	// CookieSecure limits the refresh cookie to HTTPS.
	CookieSecure bool
	// Limiter slows down password guessing. Nil turns the limit off.
	Limiter Limiter
}

// minSecretLength matches the output size of HS256: a shorter secret is easier to guess.
const minSecretLength = 32

type Module struct {
	handler *handler
}

// New fails on unsafe token settings, so the app never starts with them.
func New(db *gorm.DB, config Config) (*Module, error) {
	if len(config.JWTSecret) < minSecretLength {
		return nil, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if config.AccessTTL <= 0 || config.RefreshTTL <= 0 {
		return nil, errors.New("ACCESS_TTL and REFRESH_TTL must be durations above zero, like 30m or 168h")
	}
	data := newStore(db)
	return &Module{handler: &handler{service: newService(data, config), limiter: config.Limiter}}, nil
}

// RegisterRoutes mounts the authentication endpoints and /me on the given router group.
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.registerRoutes(router)
	router.GET("/me", m.RequireAuth(), m.handler.Me)
}
