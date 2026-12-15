package handler

import (
	"errors"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/gin-gonic/gin"
	"image/png"
	"mpp-be-consent/internal/registration/entity"
	"mpp-be-consent/internal/registration/service"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"mpp-be-consent/pkg/httpinput"
	"strconv"
	"strings"
)

type Handler struct{ Service service.Service }

func Reply(c *gin.Context, status int, msg string, data any) { apiresponse.Write(c, status, msg, data) }
func failure(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalid):
		err = apperror.BadRequest("Invalid request data")
	case errors.Is(err, service.ErrNotFound):
		err = apperror.NotFound("Registration not found")
	}
	apiresponse.Fail(c, err)
}
func (h Handler) Register(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) { Reply(c, 200, "Berhasil", gin.H{"status": "ok"}) })
	v := r.Group("/api/v1")
	v.GET("/layanan", h.catalog)
	v.GET("/jenis-layanan/:id/layanan", h.catalog)
	v.POST("/pendaftaran", func(c *gin.Context) {
		var req entity.Request
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Create(c.Request.Context(), req)
		if err != nil {
			failure(c, err)
			return
		}
		Reply(c, 201, "Pendaftaran berhasil", out)
	})
	v.GET("/pendaftaran/detail", func(c *gin.Context) {
		code := strings.TrimSpace(c.GetHeader("X-Registration-Code"))
		var out entity.Registration
		var err error
		switch len(code) {
		case 48:
			out, err = h.Service.Scan(c.Request.Context(), code)
		case 8:
			out, err = h.Service.ScanManual(c.Request.Context(), code)
		default:
			err = apperror.BadRequest("Kirim hasil scan barcode atau kode manual pada header X-Registration-Code")
		}
		if err != nil {
			failure(c, err)
			return
		}
		Reply(c, 200, "Berhasil", out)
	})
	v.POST("/pendaftaran/batal", func(c *gin.Context) {
		var req struct {
			ManualCode string `json:"manual_code"`
		}
		if !httpinput.Bind(c, &req) {
			return
		}
		out, err := h.Service.Cancel(c.Request.Context(), req.ManualCode)
		if err != nil {
			failure(c, err)
			return
		}
		Reply(c, 200, "Success cancel Pendaftaran", out)
	})
	v.POST("/barcode/scan", func(c *gin.Context) {
		var req struct {
			Token      string `json:"barcode_token"`
			ManualCode string `json:"manual_code"`
		}
		if c.ShouldBindJSON(&req) != nil || (req.Token == "") == (req.ManualCode == "") {
			apiresponse.Fail(c, apperror.BadRequest("Kirim salah satu dari barcode_token atau manual_code"))
			return
		}
		var out entity.Registration
		var err error
		if req.ManualCode != "" {
			out, err = h.Service.ScanManual(c.Request.Context(), req.ManualCode)
		} else {
			out, err = h.Service.Scan(c.Request.Context(), req.Token)
		}
		if err != nil {
			failure(c, err)
			return
		}
		Reply(c, 200, "Berhasil", out)
	})
	v.POST("/barcode/image", func(c *gin.Context) {
		var req struct {
			Token string `json:"barcode_token"`
		}
		if c.ShouldBindJSON(&req) != nil {
			apiresponse.Fail(c, apperror.BadRequest("Invalid JSON format or malformed request body"))
			return
		}
		if _, err := h.Service.Scan(c.Request.Context(), req.Token); err != nil {
			failure(c, err)
			return
		}
		img, err := code128.Encode(req.Token)
		if err != nil {
			failure(c, err)
			return
		}
		scaled, err := barcode.Scale(img, 1200, 200)
		if err != nil {
			failure(c, err)
			return
		}
		c.Header("Content-Type", "image/png")
		c.Status(200)
		_ = png.Encode(c.Writer, scaled)
	})
	r.NoRoute(func(c *gin.Context) { Reply(c, 404, "NOT_FOUND", nil) })
	r.HandleMethodNotAllowed = true
	r.NoMethod(func(c *gin.Context) { Reply(c, 405, "METHOD_NOT_ALLOWED", nil) })
}
func (h Handler) catalog(c *gin.Context) {
	all, err := h.Service.Repo.Catalog(c.Request.Context())
	if err != nil {
		failure(c, err)
		return
	}
	data := []any{}
	seen := map[string]bool{}
	for _, s := range all {
		kode := c.Query("kodeIpp")
		if kode == "" {
			kode = c.Query("kode_ipp")
		}
		if id := kode; id != "" && id != s.KodeIPP {
			continue
		}
		jenis := c.Param("id")
		if jenis == "" {
			jenis = c.Query("jenisId")
		}
		if jenis == "" {
			jenis = c.Query("jenis_id")
		}
		if id := jenis; id != "" && id != s.JenisID {
			continue
		}
		switch c.FullPath() {
		case "/api/v1/ipp":
			if !seen[s.IPPID] {
				seen[s.IPPID] = true
				data = append(data, gin.H{"id": s.IPPID, "kode_ipp": s.KodeIPP, "ipp": s.IPP, "logo_img": s.Logo})
			}
		case "/api/v1/jenis-layanan/:id/layanan":
			data = append(data, serviceByType(s))
		default:
			data = append(data, s)
		}
	}
	page := 1
	limit := 20
	if c.FullPath() != "/api/v1/ipp" && c.Query("page") == "" && c.Query("limit") == "" {
		limit = len(data)
		if limit == 0 {
			limit = 1
		}
	}
	var e error
	if x := c.Query("page"); x != "" {
		page, e = strconv.Atoi(x)
		if e != nil || page < 1 || page > 1000000 {
			failure(c, service.ErrInvalid)
			return
		}
	}
	if x := c.Query("limit"); x != "" {
		limit, e = strconv.Atoi(x)
		if e != nil || limit < 1 || limit > 100 {
			failure(c, service.ErrInvalid)
			return
		}
	}
	total := len(data)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	if c.FullPath() == "/api/v1/ipp" {
		apiresponse.List(c, data[start:end], apiresponse.Pagination{Page: page, Limit: limit, Total: total})
		return
	}
	if c.Query("page") != "" || c.Query("limit") != "" {
		c.Header("X-Pagination-Page", strconv.Itoa(page))
		c.Header("X-Pagination-Limit", strconv.Itoa(limit))
		c.Header("X-Pagination-Total", strconv.Itoa(total))
	}
	c.JSON(200, apiresponse.GetAll(data[start:end], "Layanan"))
}
