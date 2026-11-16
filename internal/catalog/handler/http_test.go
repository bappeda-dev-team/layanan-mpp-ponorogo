package handler

import (
	"github.com/gin-gonic/gin"
	"mpp-be-consent/internal/catalog/service"
	"mpp-be-consent/internal/testsupport"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInvalidInputDoesNotReachRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(testsupport.AsAdmin(c.Request.Context(), "dummy"))
		c.Next()
	})
	Handler{Service: service.Service{}}.Register(r)
	for _, tt := range []struct{ path, body string }{{"/api/v1/jenis-layanan/x/jadwal", `{}`}, {"/api/v1/jenis-layanan/x/jadwal", `{"jadwal":[{"hari":"Invalid","jam_buka":"08:00","jam_tutup":"15:00"}]}`}, {"/api/v1/layanan/x/standar-pelayanan", `{"persyaratan":"KTP"}`}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("PUT", tt.path, strings.NewReader(tt.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != 400 {
			t.Fatalf("%s: %d %s", tt.path, w.Code, w.Body.String())
		}
	}
}
