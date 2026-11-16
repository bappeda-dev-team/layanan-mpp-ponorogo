package swagger

import (
	"embed"
	"github.com/gin-gonic/gin"
	contract "mpp-be-consent/api"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"strings"
)

//go:embed assets/*
var files embed.FS

func Register(r *gin.Engine, basic httpserver.BasicCredentials) {
	r.GET("/swagger", basic.Guard(), func(c *gin.Context) { c.Redirect(302, "/swagger/") })
	r.GET("/swagger/*file", basic.Guard(), func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; frame-ancestors 'none'")
		name := strings.TrimPrefix(c.Param("file"), "/")
		if name == "openapi.json" {
			c.Data(200, "application/json; charset=utf-8", contract.OpenAPI)
			return
		}
		if name == "" {
			name = "index.html"
		}
		types := map[string]string{"index.html": "text/html; charset=utf-8", "initializer.js": "application/javascript; charset=utf-8", "swagger-ui-bundle.js": "application/javascript; charset=utf-8", "swagger-ui.css": "text/css; charset=utf-8", "LICENSE": "text/plain; charset=utf-8", "swagger-ui-bundle.js.LICENSE.txt": "text/plain; charset=utf-8"}
		contentType, ok := types[name]
		if !ok {
			apiresponse.Fail(c, apperror.NotFound("Swagger asset not found"))
			return
		}
		b, err := files.ReadFile("assets/" + name)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.Data(200, contentType, b)
	})
}
