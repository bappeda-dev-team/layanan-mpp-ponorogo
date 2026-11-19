package handler

import (
	"github.com/gin-gonic/gin"
	"mpp-be-consent/internal/jadwal/service"
	"mpp-be-consent/pkg/apiresponse"
	"strings"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	r.GET("/api/v1/jadwal/available", func(c *gin.Context) {
		jenisID := strings.TrimSpace(c.Query("jenis_id"))
		out, err := h.Service.Availability(c.Request.Context(), c.Query("kode_ipp"), jenisID, c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success check availability", struct {
			IPP          string `json:"ipp"`
			Hari         string `json:"hari"`
			Tanggal      string `json:"tanggal"`
			Available    bool   `json:"available"`
			JenisLayanan string `json:"jenisLayanan"`
		}{out.IPP, out.Hari, out.Tanggal, out.Available, out.Jenis[0].Nama})
	})
}
