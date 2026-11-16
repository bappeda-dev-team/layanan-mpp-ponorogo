package handler

import (
	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/internal/shiftpenugasan/entity"
	"mpp-be-consent/internal/shiftpenugasan/service"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/httpinput"
	"time"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/admin", httpserver.Only(identity.AdminIPP))
	v.GET("/shift", func(c *gin.Context) {
		out, err := h.Service.ListShifts(c.Request.Context(), c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get shift", out)
	})
	v.GET("/penugasan", func(c *gin.Context) {
		out, err := h.Service.ListAssignments(c.Request.Context(), c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get penugasan", out)
	})
	v.POST("/shift", func(c *gin.Context) {
		var req entity.ShiftInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.CreateShift(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success create Shift", struct {
			NamaIPP    string `json:"namaIpp"`
			NamaShift  string `json:"namaShift"`
			JamMulai   string `json:"jamMulai"`
			JamSelesai string `json:"jamSelesai"`
		}{out.NamaIPP, out.Nama, out.Mulai, out.Selesai})
	})
	v.POST("/penugasan", func(c *gin.Context) {
		var req entity.AssignmentInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Assign(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		days := [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
		apiresponse.Write(c, 201, "Success create Penugasan", struct {
			NamaIPP    string    `json:"ipp"`
			NamaID     string    `json:"nama"`
			NomorLoket string    `json:"nomorLoket"`
			Shift      string    `json:"shift"`
			Hari       string    `json:"hari"`
			Tanggal    string    `json:"tanggal"`
			Mulai      time.Time `json:"mulai"`
			Selesai    time.Time `json:"selesai"`
		}{out.NamaIPP, out.NamaPegawai, out.NomorLoket, out.NamaShift, days[out.Mulai.Weekday()], out.Tanggal, out.Mulai, out.Selesai})
	})
}
