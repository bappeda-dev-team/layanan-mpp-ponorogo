package handler

import (
	"github.com/gin-gonic/gin"
	"mpp-be-consent/internal/absensi/entity"
	"mpp-be-consent/internal/absensi/service"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/admin", httpserver.Only(identity.AdminIPP))
	v.GET("/absensi", func(c *gin.Context) {
		out, err := h.Service.ListAttendance(c.Request.Context(), entity.Filter{Tanggal: c.Query("tanggal")})
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get absensi", out)
	})
}
