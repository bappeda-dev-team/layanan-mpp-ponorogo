package role

import (
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"mpp-be-consent/pkg/httpinput"
)

type Handler struct{ Repo Repository }

var roleCode = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func (h Handler) Register(r *gin.Engine) {
	v := r.Group("/api/v1/admin/role", httpserver.Only(id.SuperAdmin))
	v.GET("", func(c *gin.Context) {
		out, err := h.Repo.List(c.Request.Context())
		write(c, http.StatusOK, out, err)
	})
	v.POST("", func(c *gin.Context) {
		var req Role
		if !httpinput.Bind(c, &req) {
			return
		}
		req.Kode = strings.TrimSpace(req.Kode)
		if !roleCode.MatchString(req.Kode) {
			apiresponse.Fail(c, apperror.BadRequest("Kode role harus diawali huruf kecil dan hanya berisi huruf kecil, angka, atau garis bawah, maksimal 64 karakter"))
			return
		}
		nama, ok := roleName(c, req.Nama)
		if !ok {
			return
		}
		req.Nama = nama
		out, err := h.Repo.Create(c.Request.Context(), req)
		write(c, http.StatusCreated, out, err)
	})
	v.PUT("/:kode", func(c *gin.Context) {
		var req struct {
			Nama string `json:"nama"`
		}
		if !httpinput.Bind(c, &req) {
			return
		}
		nama, ok := roleName(c, req.Nama)
		if !ok {
			return
		}
		out, err := h.Repo.Update(c.Request.Context(), c.Param("kode"), nama)
		write(c, http.StatusOK, out, err)
	})
	v.DELETE("/:kode", func(c *gin.Context) {
		err := h.Repo.Delete(c.Request.Context(), c.Param("kode"))
		write(c, http.StatusOK, nil, err)
	})
}

func roleName(c *gin.Context, input string) (string, bool) {
	nama := strings.TrimSpace(input)
	if nama == "" || utf8.RuneCountInString(nama) > 100 {
		apiresponse.Fail(c, apperror.BadRequest("Nama role wajib diisi dan maksimal 100 karakter"))
		return "", false
	}
	return nama, true
}

func write(c *gin.Context, status int, data any, err error) {
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	apiresponse.Write(c, status, "Success", data)
}
