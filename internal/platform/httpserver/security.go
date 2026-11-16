package httpserver

import (
	"github.com/gin-gonic/gin"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
)

func Only(role id.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := id.Require(c.Request.Context(), role); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.Next()
	}
}
func Managers() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := id.FromContext(c.Request.Context()); !ok {
			apiresponse.Fail(c, apperror.Unauthorized("Authentication required"))
			return
		}
		if ok, _ := id.Manager(c.Request.Context()); !ok {
			apiresponse.Fail(c, apperror.Forbidden("Hanya pengelola katalog"))
			return
		}
		c.Next()
	}
}
