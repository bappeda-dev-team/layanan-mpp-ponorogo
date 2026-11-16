// Package apiresponse provides reusable JSON responses and Gin error handling.
package apiresponse

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"mpp-be-consent/pkg/apperror"
	"net/http"
	"strconv"
)

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// Response is the shared four-field JSON envelope for every success/error.
type Response[T any] struct {
	StatusCode int    `json:"statusCode"`
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	Data       T      `json:"data"`
}

func New[T any](status int, message string, data T) Response[T] {
	return Response[T]{Success: status >= 200 && status < 300, StatusCode: status, Message: message, Data: data}
}
func Success[T any](data T, message string) Response[T] { return New(200, message, data) }
func Get[T any](data T, resource string) Response[T]    { return New(200, "Success get "+resource, data) }
func GetAll[T any](items []T, resource string) Response[[]T] {
	if items == nil {
		items = []T{}
	}
	return New(200, fmt.Sprintf("Success get %d %s", len(items), resource), items)
}
func Created[T any](data T, resource ...string) Response[T] {
	message := "Created successfully"
	if len(resource) > 0 {
		message = "Success create " + resource[0]
	}
	return New(201, message, data)
}
func Updated[T any](data T, resource ...string) Response[T] {
	message := "Updated successfully"
	if len(resource) > 0 {
		message = "Success update " + resource[0]
	}
	return New(200, message, data)
}
func Deleted(resource ...string) Response[any] {
	message := "Deleted successfully"
	if len(resource) > 0 {
		message = "Success delete " + resource[0]
	}
	return New[any](200, message, nil)
}
func Error(status int, message string) Response[any] { return New[any](status, message, nil) }
func Write(c *gin.Context, status int, message string, data any) {
	c.JSON(status, New(status, message, data))
}

// List preserves the data array and puts pagination in headers, not the envelope.
func List(c *gin.Context, data any, meta Pagination) {
	c.Header("X-Pagination-Page", strconv.Itoa(meta.Page))
	c.Header("X-Pagination-Limit", strconv.Itoa(meta.Limit))
	c.Header("X-Pagination-Total", strconv.Itoa(meta.Total))
	Write(c, 200, "Berhasil", data)
}

// Fail hides unexpected errors instead of returning database or runtime details.
func Fail(c *gin.Context, err error) {
	status := 500
	message := "An unexpected error occurred. Please contact support."
	var data any
	var details []string
	var known *apperror.Error
	if errors.As(err, &known) && known.Status >= 400 && (known.Status < 500 || known.Status == 503) {
		if known.RetryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(known.RetryAfter))
		}
		status = known.Status
		message = known.Message
		data = known.Data
		details = known.Errors
	}
	r := New(status, message, data)
	if len(details) > 0 {
		extra := gin.H{"errors": details}
		if data != nil {
			extra["details"] = data
		}
		r.Data = extra
	}
	c.AbortWithStatusJSON(status, r)
}

// ErrorHandler handles errors registered with c.Error by downstream handlers.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 && !c.Writer.Written() {
			Fail(c, c.Errors.Last().Err)
		}
	}
}
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		if !c.Writer.Written() {
			Fail(c, errors.New(http.StatusText(500)))
		}
	})
}
