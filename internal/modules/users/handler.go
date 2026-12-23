package users

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/Mohand-Hatem/ghafwa/internal/platform/httpx"
)

// maxBodyBytes is far more than these requests need, and stops huge uploads.
const maxBodyBytes = 4 << 10

// refreshCookie holds the refresh token. Page scripts cannot read it.
const refreshCookie = "refresh_token"

type handler struct {
	service    *service
	limiter    Limiter // nil means no limit
	cookiePath string  // the browser sends the cookie to the auth endpoints only
}

func (h *handler) registerRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		c.Header("Cache-Control", "no-store") // responses carry tokens
	})
	h.cookiePath = auth.BasePath()
	auth.POST("/register", h.limitByIP, h.Register)
	auth.POST("/login", h.limitByIP, h.Login)
	auth.POST("/refresh", h.Refresh)
	auth.POST("/logout", h.Logout)
}

type registerRequest struct {
	Name     string `json:"name" binding:"required,max=100"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,max=254"`
	Password string `json:"password" binding:"required,max=72"`
}

// sessionResponse is what a client gets after signing in.
// The refresh token is not here: it travels only in the cookie.
type sessionResponse struct {
	User        User   `json:"user"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"` // seconds left on the access token
}

// Register godoc
//
// @Summary     Create a customer account
// @Description Also sets the refresh_token cookie (HttpOnly).
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body body     registerRequest true "Account"
// @Success     201  {object} sessionResponse
// @Failure     400  {object} httpx.ErrorBody
// @Failure     409  {object} httpx.ErrorBody
// @Failure     429  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/auth/register [post]
func (h *handler) Register(c *gin.Context) {
	var request registerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}
	if strings.TrimSpace(request.Name) == "" {
		httpx.BadRequest(c, "name is required")
		return
	}

	user, err := h.service.register(c.Request.Context(), request.Name, request.Email, request.Password)
	switch {
	case errors.Is(err, ErrEmailTaken):
		httpx.Conflict(c, err.Error())
	case errors.Is(err, bcrypt.ErrPasswordTooLong):
		// The max rule above counts letters; bcrypt counts bytes.
		httpx.BadRequest(c, "password is too long")
	case err != nil:
		httpx.Internal(c, err)
	default:
		h.signIn(c, http.StatusCreated, user)
	}
}

// Login godoc
//
// @Summary     Sign in
// @Description Also sets the refresh_token cookie (HttpOnly).
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body body     loginRequest true "Credentials"
// @Success     200  {object} sessionResponse
// @Failure     400  {object} httpx.ErrorBody
// @Failure     401  {object} httpx.ErrorBody
// @Failure     429  {object} httpx.ErrorBody
// @Failure     500  {object} httpx.ErrorBody
// @Router      /api/v1/auth/login [post]
func (h *handler) Login(c *gin.Context) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		httpx.Validation(c, err)
		return
	}

	// The email is hashed: Redis needs to tell accounts apart, not to know them.
	if !h.allow(c, "login:"+c.ClientIP()+":"+hashToken(normalizeEmail(request.Email)), loginLimit) {
		return
	}

	user, err := h.service.login(c.Request.Context(), request.Email, request.Password)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Unauthorized(c, err.Error())
	case err != nil:
		httpx.Internal(c, err)
	default:
		h.signIn(c, http.StatusOK, user)
	}
}

// Refresh godoc
//
// @Summary     Get a new access token
// @Description Reads the refresh_token cookie and replaces it. A token works once: sending it again ends every session of the user.
// @Tags        auth
// @Produce     json
// @Success     200 {object} sessionResponse
// @Failure     401 {object} httpx.ErrorBody
// @Failure     500 {object} httpx.ErrorBody
// @Router      /api/v1/auth/refresh [post]
func (h *handler) Refresh(c *gin.Context) {
	token, err := c.Cookie(refreshCookie)
	if err != nil {
		httpx.Unauthorized(c, ErrInvalidToken.Error())
		return
	}

	user, tokens, err := h.service.refresh(c.Request.Context(), token)
	switch {
	case errors.Is(err, ErrInvalidToken):
		h.clearCookie(c)
		httpx.Unauthorized(c, err.Error())
	case err != nil:
		httpx.Internal(c, err)
	default:
		h.respondSession(c, http.StatusOK, user, tokens)
	}
}

// Logout godoc
//
// @Summary     Sign out
// @Description Revokes the token in the refresh_token cookie and removes the cookie. The access token stays valid until it expires.
// @Tags        auth
// @Success     204
// @Failure     500 {object} httpx.ErrorBody
// @Router      /api/v1/auth/logout [post]
func (h *handler) Logout(c *gin.Context) {
	// Without a cookie there is no session to end, which is the result the caller wants.
	if token, err := c.Cookie(refreshCookie); err == nil {
		if err := h.service.logout(c.Request.Context(), token); err != nil {
			httpx.Internal(c, err)
			return
		}
	}
	h.clearCookie(c)
	c.Status(http.StatusNoContent)
}

// Me godoc
//
// @Summary     Get the signed-in user
// @Tags        auth
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} User
// @Failure     401 {object} httpx.ErrorBody
// @Failure     500 {object} httpx.ErrorBody
// @Router      /api/v1/me [get]
func (h *handler) Me(c *gin.Context) {
	user, err := h.service.currentUser(c.Request.Context(), c.GetInt(userIDKey))
	switch {
	case errors.Is(err, ErrInvalidToken):
		httpx.Unauthorized(c, "sign in required")
	case err != nil:
		httpx.Internal(c, err)
	default:
		c.JSON(http.StatusOK, user)
	}
}

func (h *handler) signIn(c *gin.Context, status int, user User) {
	tokens, err := h.service.startSession(c.Request.Context(), user)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	h.respondSession(c, status, user, tokens)
}

func (h *handler) respondSession(c *gin.Context, status int, user User, tokens tokenPair) {
	h.writeCookie(c, tokens.RefreshToken, int(h.service.config.RefreshTTL.Seconds()))
	c.JSON(status, sessionResponse{
		User:        user,
		AccessToken: tokens.AccessToken,
		ExpiresIn:   int(h.service.config.AccessTTL.Seconds()),
	})
}

// clearCookie tells the browser to delete the cookie (a negative age).
func (h *handler) clearCookie(c *gin.Context) {
	h.writeCookie(c, "", -1)
}

func (h *handler) writeCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     h.cookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.service.config.CookieSecure,
		// Other sites cannot make the browser send it, which is what stops CSRF.
		SameSite: http.SameSiteStrictMode,
	})
}
