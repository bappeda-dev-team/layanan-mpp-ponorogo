package handler

import (
	"github.com/gin-gonic/gin"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/harilibur/entity"
	"mpp-be-consent/internal/harilibur/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/httpinput"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/admin/hari-libur", httpserver.Only(id.SuperAdmin))
	v.GET("", func(c *gin.Context) {
		out, err := h.Service.List(c.Request.Context(), c.Query("kode_ipp"), c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get Hari Libur", out)
	})
	v.POST("", func(c *gin.Context) {
		var req entity.Input
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Save(c.Request.Context(), "", req, false)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success create Hari Libur", out)
	})
	v.PUT("/:id", func(c *gin.Context) {
		var req entity.Input
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Save(c.Request.Context(), c.Param("id"), req, true)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success update Hari Libur", out)
	})
	v.DELETE("/:id", func(c *gin.Context) {
		if err := h.Service.Delete(c.Request.Context(), c.Param("id")); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success delete Hari Libur", nil)
	})
}
