// Package httpx holds the HTTP helpers shared by every module.
package httpx

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Error codes are stable: clients can rely on them. Messages are for people.
const (
	CodeBadRequest   = "bad_request"
	CodeValidation   = "validation_failed"
	CodeNotFound     = "not_found"
	CodeUnauthorized = "unauthorized"
	CodeConflict     = "conflict"
	CodeForbidden    = "forbidden"
	CodeRateLimited  = "rate_limited"
	CodeUnavailable  = "unavailable"
	CodeInternal     = "internal_error"
)

// ErrorBody is the JSON shape of every error response.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// FieldError says which input field failed and why.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func BadRequest(c *gin.Context, message string) {
	respond(c, http.StatusBadRequest, CodeBadRequest, message)
}

func NotFound(c *gin.Context, message string) {
	respond(c, http.StatusNotFound, CodeNotFound, message)
}

func Unauthorized(c *gin.Context, message string) {
	respond(c, http.StatusUnauthorized, CodeUnauthorized, message)
}

// Forbidden is for a known user who lacks the right; Unauthorized is for an unknown one.
func Forbidden(c *gin.Context, message string) {
	respond(c, http.StatusForbidden, CodeForbidden, message)
}

func Conflict(c *gin.Context, message string) {
	respond(c, http.StatusConflict, CodeConflict, message)
}

// Unavailable is for a feature that is switched off or a service that is down.
func Unavailable(c *gin.Context, message string) {
	respond(c, http.StatusServiceUnavailable, CodeUnavailable, message)
}

// TooManyRequests tells the client how many seconds to wait, rounded up.
func TooManyRequests(c *gin.Context, wait time.Duration) {
	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	respond(c, http.StatusTooManyRequests, CodeRateLimited, "too many attempts, try again later")
}

// Internal logs the real error and sends the client a generic 500,
// so internal details never leak.
func Internal(c *gin.Context, err error) {
	slog.ErrorContext(c.Request.Context(), "internal error",
		"request_id", RequestIDFrom(c),
		"method", c.Request.Method,
		"route", c.FullPath(),
		"error", err,
	)
	respond(c, http.StatusInternalServerError, CodeInternal, "internal server error")
}

// Validation answers a failed bind (ShouldBindQuery, ShouldBindJSON) with a 400.
// A failed validation rule lists every wrong field; any other bind error,
// such as letters where a number is expected, gets a plain bad request.
func Validation(c *gin.Context, err error) {
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		BadRequest(c, "invalid request")
		return
	}

	fields := make([]FieldError, 0, len(invalid))
	for _, failure := range invalid {
		fields = append(fields, FieldError{Field: snakeCase(failure.Field()), Message: describe(failure)})
	}
	InvalidFields(c, fields)
}

// InvalidFields answers 400 for rules checked in code rather than by binding tags.
func InvalidFields(c *gin.Context, fields []FieldError) {
	c.JSON(http.StatusBadRequest, ErrorBody{Error: ErrorDetail{
		Code:    CodeValidation,
		Message: "invalid request",
		Fields:  fields,
	}})
}

func respond(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

func describe(failure validator.FieldError) string {
	switch failure.Tag() {
	case "required":
		return "is required"
	case "min":
		return "must be at least " + failure.Param()
	case "max":
		return "must be at most " + failure.Param()
	case "email":
		return "must be a valid email"
	default:
		return "is not valid"
	}
}

var wordBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// snakeCase turns a Go field name into the name clients use: PageSize -> page_size.
func snakeCase(name string) string {
	return strings.ToLower(wordBoundary.ReplaceAllString(name, "${1}_${2}"))
}
