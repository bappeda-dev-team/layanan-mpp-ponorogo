package handler

import (
	"github.com/gin-gonic/gin"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/catalog/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/httpinput"
)

type WorkflowHandler struct{ Service service.WorkflowService }

func (h WorkflowHandler) Register(r *gin.Engine) {
	v := r.Group("/api/v1")
	v.GET("/admin/pengajuan/verifikasi", httpserver.Only(id.SuperAdmin), func(c *gin.Context) {
		out, err := h.Service.VerificationList(c.Request.Context(), c.Query("kode_ipp"), c.Query("status"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get Pengajuan Verifikasi", out)
	})
	v.GET("/admin/katalog", httpserver.Managers(), func(c *gin.Context) {
		out, err := h.Service.Repo.Manage(c.Request.Context())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get managed katalog", out)
	})
	v.GET("/admin/pengajuan", httpserver.Managers(), func(c *gin.Context) {
		out, err := h.Service.Repo.Submissions(c.Request.Context())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success get pengajuan", out)
	})
	v.POST("/jenis-layanan/:id/submit", httpserver.Only(id.AdminIPP), func(c *gin.Context) {
		out, err := h.Service.Submit(c.Request.Context(), c.Param("id"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success submit paket katalog", out)
	})
	v.PUT("/jenis-layanan/verifikasi", httpserver.Only(id.SuperAdmin), func(c *gin.Context) {
		var req struct {
			ID      string `json:"id"`
			Status  string `json:"status_verifikasi"`
			Catatan string `json:"catatan"`
		}
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.VerifyType(c.Request.Context(), req.ID, req.Status, req.Catatan)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success verify Jenis Layanan", out)
	})
	for _, decision := range []string{"approve", "reject"} {
		decision := decision
		v.POST("/admin/pengajuan/:id/"+decision, httpserver.Only(id.SuperAdmin), func(c *gin.Context) {
			var req struct {
				Catatan string `json:"catatan"`
			}
			if !httpinput.Bind(c, &req) {
				return
			}
			state := "approved"
			if decision == "reject" {
				state = "rejected"
			}
			out, err := h.Service.Review(c.Request.Context(), c.Param("id"), state, req.Catatan)
			if err != nil {
				apiresponse.Fail(c, err)
				return
			}
			apiresponse.Write(c, 200, "Success "+decision+" paket katalog", out)
		})
	}
	v.POST("/layanan", httpserver.Only(id.AdminIPP), func(c *gin.Context) {
		var req entity.CreateServiceInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.CreateService(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success create Layanan", out)
	})
	v.PUT("/layanan/:id", httpserver.Only(id.AdminIPP), func(c *gin.Context) {
		var req entity.ServiceInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.UpdateService(c.Request.Context(), c.Param("id"), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success update Layanan", out)
	})
	v.DELETE("/layanan/:id", httpserver.Only(id.AdminIPP), func(c *gin.Context) {
		if err := h.Service.Repo.DeleteService(c.Request.Context(), c.Param("id")); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 200, "Success delete Layanan", nil)
	})
}
