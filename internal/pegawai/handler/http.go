package handler

import (
	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/pegawai/entity"
	"mpp-be-consent/internal/pegawai/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/httpinput"
)

type Handler struct{ Service service.Service }

func (h Handler) Register(r *gin.Engine) {
	r.GET("/api/v1/admin/pegawai", httpserver.Managers(), func(c *gin.Context) {
		out, err := h.Service.ListEmployees(c.Request.Context(), c.Query("tanggal"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get pegawai", out)
	})
	r.GET("/api/v1/admin/pegawai/:id", httpserver.Managers(), func(c *gin.Context) {
		out, err := h.Service.GetEmployee(c.Request.Context(), c.Param("id"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success", out)
	})
	r.POST("/api/v1/hash/read", httpserver.Managers(), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		var req struct {
			Hash string `json:"hash"`
		}
		if !httpinput.Bind(c, &req) {
			return
		}
		email, err := h.Service.ReadHash(c.Request.Context(), req.Hash)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success", email)
	})
	r.POST("/api/v1/decrypt", httpserver.Managers(), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		var req struct {
			NIP string `json:"nip"`
		}
		if !httpinput.Bind(c, &req) {
			return
		}
		nip, err := h.Service.DecryptNIP(c.Request.Context(), req.NIP)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success", nip)
	})
	r.POST("/api/v1/admin/pegawai", httpserver.Managers(), func(c *gin.Context) {
		var req entity.OperatorInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.CreateEmployee(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		message := "Success create Operator"
		if out.Role == identity.AdminIPP {
			message = "Success create Admin IPP"
		}
		apiresponse.Write(c, 201, message, struct {
			Nama    string        `json:"nama"`
			Email   string        `json:"email"`
			Role    identity.Role `json:"role"`
			NamaIPP string        `json:"namaIpp"`
		}{out.Nama, out.Email, out.Role, out.NamaIPP})
	})
}
