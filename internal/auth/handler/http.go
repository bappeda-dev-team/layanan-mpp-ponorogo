package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/auth/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"mpp-be-consent/pkg/httpinput"
	"strings"
)

type Handler struct {
	UserAuthenticate func(context.Context, string) (entity.Principal, error)
	Service          service.Service
	Basic            httpserver.BasicCredentials
}

func (h Handler) Optional() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Public schedule reads do not depend on supplied credentials.
		if c.Request.Method == "GET" && c.Request.URL.Path == "/api/v1/jadwal/available" {
			c.Next()
			return
		}
		if c.Request.URL.Path == "/api/v1/auth/login" || c.Request.URL.Path == "/api/v1/auth/captcha" || c.Request.URL.Path == "/api/v1/user/auth/login" || c.Request.URL.Path == "/api/v1/user/auth/register" || c.Request.URL.Path == "/api/v1/user/auth/captcha" {
			c.Next()
			return
		}
		header := c.GetHeader("Authorization")
		if header == "" {
			c.Next()
			return
		}
		parts := strings.Fields(header)
		// Browser may send cached Swagger Basic credentials; they never grant a staff role.
		if len(parts) == 2 && strings.EqualFold(parts[0], "Basic") {
			c.Next()
			return
		}
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			apiresponse.Fail(c, apperror.Unauthorized("Gunakan Authorization: Bearer <token>"))
			return
		}
		var p entity.Principal
		var err error
		if strings.HasPrefix(parts[1], "usr_") {
			if h.UserAuthenticate == nil {
				apiresponse.Fail(c, apperror.Unauthorized("Token user tidak valid"))
				return
			}
			p, err = h.UserAuthenticate(c.Request.Context(), parts[1])
		} else {
			p, err = h.Service.Authenticate(c.Request.Context(), parts[1])
		}
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.Request = c.Request.WithContext(entity.WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}
func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1")
	v.GET("/auth/captcha", h.Basic.Guard(), func(c *gin.Context) {
		out, err := h.Service.Captcha(c.Request.Context(), c.ClientIP())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get CAPTCHA", out)
	})
	v.POST("/auth/login", h.Basic.Guard(), func(c *gin.Context) {
		var req struct {
			Email         string `json:"email"`
			Password      string `json:"password"`
			CaptchaID     string `json:"captcha_id"`
			CaptchaAnswer string `json:"captcha_answer"`
		}
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Login(c.Request.Context(), req.Email, req.Password, c.ClientIP(), req.CaptchaID, req.CaptchaAnswer)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		if out.User.Role == entity.Operator {
			apiresponse.Write(c, 200, "Success login", operatorLoginResponse(out))
			return
		}
		apiresponse.Write(c, 200, "Success login", out)
	})
	v.GET("/auth/me", func(c *gin.Context) {
		p, ok := entity.FromContext(c.Request.Context())
		if !ok {
			apiresponse.Fail(c, apperror.Unauthorized("Authentication required"))
			return
		}
		if p.Role == entity.Masyarakat {
			apiresponse.Fail(c, apperror.Forbidden("Gunakan endpoint profil user"))
			return
		}
		apiresponse.Write(c, 200, "Success get profile", p)
	})
	v.POST("/auth/logout", func(c *gin.Context) {
		p, ok := entity.FromContext(c.Request.Context())
		if !ok {
			apiresponse.Fail(c, apperror.Unauthorized("Authentication required"))
			return
		}
		if err := h.Service.Logout(c.Request.Context(), p); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success logout", nil)
	})
	v.GET("/operator/context", func(c *gin.Context) {
		out, err := h.Service.OperatorContext(c.Request.Context())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get loket operator", out)
	})
}
