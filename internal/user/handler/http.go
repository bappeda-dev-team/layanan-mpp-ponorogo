package handler

import (
	"github.com/gin-gonic/gin"
	auth "mpp-be-consent/internal/auth/entity"
	authservice "mpp-be-consent/internal/auth/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/internal/user/entity"
	"mpp-be-consent/internal/user/service"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/httpinput"
)

type Handler struct {
	Service service.Service
	Auth    authservice.Service
	Basic   httpserver.BasicCredentials
}

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/user/auth", h.Basic.Guard())
	v.GET("/captcha", func(c *gin.Context) {
		out, err := h.Auth.Captcha(c.Request.Context(), c.ClientIP())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get CAPTCHA", out)
	})
	v.POST("/register", func(c *gin.Context) {
		var req entity.RegisterInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Register(c.Request.Context(), req, c.ClientIP())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success register User", out)
	})
	v.POST("/login", func(c *gin.Context) {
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
		apiresponse.Write(c, 200, "Success login", out)
	})
	user := r.Group("/api/v1/user", httpserver.Only(auth.Masyarakat))
	user.GET("/me", func(c *gin.Context) {
		out, err := h.Service.Profile(c.Request.Context())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get User", out)
	})
	user.GET("/riwayat", func(c *gin.Context) {
		out, err := h.Service.History(c.Request.Context())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get Riwayat", out)
	})
	user.POST("/auth/logout", func(c *gin.Context) {
		if err := h.Service.Logout(c.Request.Context()); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success logout", nil)
	})
}
