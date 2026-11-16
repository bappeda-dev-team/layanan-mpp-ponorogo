package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"mpp-be-consent/pkg/apiresponse"
	"net/http"
	"time"
)

// Common runs before authentication so even 401/403 responses have a request ID.
func Common() gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		key := hex.EncodeToString(b)
		c.Set("requestId", key)
		c.Header("X-Request-ID", key)
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32768)
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
		if len(c.Errors) > 0 && !c.Writer.Written() {
			apiresponse.Fail(c, c.Errors.Last().Err)
		}
	}
}
