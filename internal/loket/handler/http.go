package handler

import (
	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/loket/entity"
	"mpp-be-consent/internal/loket/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/httpinput"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/admin", httpserver.Only(identity.AdminIPP))
	v.GET("/loket", func(c *gin.Context) {
		out, err := h.Service.ListLokets(c.Request.Context(), c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get loket", out)
	})
	v.POST("/loket", func(c *gin.Context) {
		var req entity.LoketInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.CreateLoket(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success create Loket", out)
	})
}
