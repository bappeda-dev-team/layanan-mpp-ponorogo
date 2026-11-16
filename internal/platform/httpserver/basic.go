package httpserver

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"github.com/gin-gonic/gin"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"strings"
)

// BasicCredentials gates application entry points; it never grants a staff role.
type BasicCredentials struct {
	Username string
	Password string
}

func NewBasicCredentials(username, password string) (BasicCredentials, error) {
	if strings.TrimSpace(username) == "" || strings.ContainsAny(username, ":\r\n") || len(username) > 128 || len(password) < 16 || len(password) > 256 {
		return BasicCredentials{}, fmt.Errorf("BASIC_AUTH_USERNAME and BASIC_AUTH_PASSWORD (16–256 bytes) must be configured")
	}
	return BasicCredentials{Username: username, Password: password}, nil
}
func (b BasicCredentials) Valid(username, password string) bool {
	a := sha256.Sum256([]byte(username))
	wantA := sha256.Sum256([]byte(b.Username))
	p := sha256.Sum256([]byte(password))
	wantP := sha256.Sum256([]byte(b.Password))
	return b.Username != "" && len(b.Password) >= 16 && subtle.ConstantTimeCompare(a[:], wantA[:])&subtle.ConstantTimeCompare(p[:], wantP[:]) == 1
}
func (b BasicCredentials) Guard() gin.HandlerFunc {
	return func(c *gin.Context) {
		username, password, ok := c.Request.BasicAuth()
		if !ok || !b.Valid(username, password) {
			c.Header("WWW-Authenticate", `Basic realm="MPP", charset="UTF-8"`)
			apiresponse.Fail(c, apperror.Unauthorized("Basic authentication required"))
			return
		}
		c.Next()
	}
}
