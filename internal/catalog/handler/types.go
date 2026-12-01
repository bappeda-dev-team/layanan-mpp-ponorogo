package handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"io"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/catalog/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"mpp-be-consent/pkg/httpinput"
)

type TypeHandler struct{ Service service.TypeService }

func bindType(c *gin.Context) (entity.TypeInput, bool) {
	var req entity.TypeInput
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		apiresponse.Fail(c, apperror.BadRequest("JSON tidak valid; jangan kirim id atau status, keduanya dikelola server"))
		return req, false
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		apiresponse.Fail(c, apperror.BadRequest("Body harus satu objek JSON"))
		return req, false
	}
	return req, true
}
func (h TypeHandler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/jenis-layanan")
	v.GET("", h.list)
	r.GET("/api/v1/ipp", func(c *gin.Context) {
		out, err := h.Service.Repo.IPPs(c.Request.Context())
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.JSON(200, apiresponse.GetAll(out, "IPP"))
	})
	r.POST("/api/v1/ipp", httpserver.Only(identity.SuperAdmin), func(c *gin.Context) {
		var req entity.CreateIPPInput
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.CreateIPP(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		apiresponse.Write(c, 201, "Success create IPP", out)
	})
	r.GET("/api/v1/ipp/:kodeIpp/jenis-layanan", h.listWithQuota)
	v.GET("/:id", func(c *gin.Context) {
		out, err := h.Service.Get(c.Request.Context(), c.Param("id"))
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.JSON(200, apiresponse.Get(typeResponse(out), "Jenis Layanan"))
	})
	v.POST("", httpserver.Only(identity.AdminIPP), func(c *gin.Context) {
		req, ok := bindType(c)
		if !ok {
			return
		}
		out, err := h.Service.Create(c.Request.Context(), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.JSON(201, apiresponse.Created(typeResponse(out), "Jenis Layanan"))
	})
	v.PUT("/:id", httpserver.Only(identity.AdminIPP), func(c *gin.Context) {
		req, ok := bindType(c)
		if !ok {
			return
		}
		out, err := h.Service.Update(c.Request.Context(), c.Param("id"), req)
		if err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.JSON(200, apiresponse.Updated(typeResponse(out), "Jenis Layanan"))
	})
	v.DELETE("/:id", httpserver.Only(identity.AdminIPP), func(c *gin.Context) {
		if err := h.Service.Repo.DeleteType(c.Request.Context(), c.Param("id")); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		c.JSON(200, apiresponse.Deleted("Jenis Layanan"))
	})
}

func (h TypeHandler) list(c *gin.Context) {
	kode := c.Param("kodeIpp")
	if kode == "" {
		kode = c.Query("kodeIpp")
	}
	if kode == "" {
		kode = c.Query("kode_ipp")
	}
	out, err := h.Service.List(c.Request.Context(), kode)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	c.JSON(200, apiresponse.GetAll(typeResponses(out), "Jenis Layanan"))
}

func (h TypeHandler) listWithQuota(c *gin.Context) {
	items, used, err := h.Service.ListWithQuota(c.Request.Context(), c.Param("kodeIpp"), c.Query("tanggal"))
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	type quotaResponse struct {
		TypeResponse
		StatusVerifikasi string `json:"statusVerifikasi"`
		KuotaTerpakai    int    `json:"kuotaTerpakai"`
		SisaKuota        int    `json:"sisaKuota"`
	}
	out := make([]quotaResponse, 0, len(items))
	for _, item := range items {
		n := used[item.ID]
		out = append(out, quotaResponse{
			TypeResponse:     typeResponse(item),
			StatusVerifikasi: item.StatusVerifikasi,
			KuotaTerpakai:    n,
			SisaKuota:        max(0, item.Kuota-n),
		})
	}
	c.JSON(200, apiresponse.GetAll(out, "Jenis Layanan"))
}
