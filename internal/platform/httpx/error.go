// Package httpx holds the HTTP helpers shared by every module.
package httpx

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Error codes are stable: clients can rely on them. Messages are for people.
const (
	CodeBadRequest = "bad_request"
	CodeValidation = "validation_failed"
	CodeNotFound   = "not_found"
	CodeInternal   = "internal_error"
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
	default:
		return "is not valid"
	}
}

var wordBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// snakeCase turns a Go field name into the name clients use: PageSize -> page_size.
func snakeCase(name string) string {
	return strings.ToLower(wordBoundary.ReplaceAllString(name, "${1}_${2}"))
}
