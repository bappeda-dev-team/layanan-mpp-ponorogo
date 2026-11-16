package handler

import (
	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/catalog/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1")
	v.PUT("/jenis-layanan/:id/jadwal", httpserver.Only(identity.AdminIPP), func(c *gin.Context) {
		var req struct {
			Jadwal *[]entity.Schedule `json:"jadwal"`
		}
		if c.ShouldBindJSON(&req) != nil || req.Jadwal == nil {
			apiresponse.Fail(c, apperror.BadRequest("jadwal wajib berupa array"))
			return
		}
		if err := h.Service.PutSchedules(c.Request.Context(), c.Param("id"), *req.Jadwal); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Jadwal berhasil disimpan", *req.Jadwal)
	})
	v.GET("/layanan/:id/standar-pelayanan", func(c *gin.Context) {
		out, err := h.Service.Repo.Standard(c.Request.Context(), c.Param("id"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Berhasil", out)
	})
	v.PUT("/layanan/:id/standar-pelayanan", httpserver.Only(identity.AdminIPP), func(c *gin.Context) {
		var req entity.Standard
		if c.ShouldBindJSON(&req) != nil {
			apiresponse.Fail(c, apperror.BadRequest("Invalid JSON format"))
			return
		}
		if err := h.Service.PutStandard(c.Request.Context(), c.Param("id"), req); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Standar pelayanan berhasil disimpan", req)
	})
}
