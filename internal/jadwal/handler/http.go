package handler

import (
	"github.com/gin-gonic/gin"
	"mpp-be-consent/internal/jadwal/service"
	"mpp-be-consent/pkg/apiresponse"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	r.GET("/api/v1/jadwal", func(c *gin.Context) {
		out, err := h.Service.Calendar(c.Request.Context(), c.Query("kode_ipp"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get Jadwal", out)
	})
	r.GET("/api/v1/jadwal/available", func(c *gin.Context) {
		out, err := h.Service.Availability(c.Request.Context(), c.Query("kode_ipp"), c.Query("jenis_id"), c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success check availability", out)
	})
}
