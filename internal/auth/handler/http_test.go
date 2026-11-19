package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestScheduleReadSkipsAuthentication(t *testing.T) {
	r := gin.New()
	r.Use((Handler{}).Optional())
	r.GET("/api/v1/jadwal/available", func(c *gin.Context) { c.Status(200) })
	r.POST("/api/v1/jadwal/available", func(c *gin.Context) { c.Status(200) })
	r.GET("/api/v1/auth/me", func(c *gin.Context) { c.Status(200) })
	for _, header := range []string{"", "Bearer expired-token", "Bearer usr_expired-token", "invalid-header", "Basic invalid"} {
		t.Run(header, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/jadwal/available?kode_ipp=2.12.01", nil)
			req.Header.Set("Authorization", header)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != 200 {
				t.Fatalf("got %d, want 200: %s", w.Code, w.Body.String())
			}
		})
	}
	for _, route := range []struct{ method, path string }{{"POST", "/api/v1/jadwal/available"}, {"GET", "/api/v1/auth/me"}} {
		req := httptest.NewRequest(route.method, route.path, nil)
		req.Header.Set("Authorization", "invalid-header")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 401 {
			t.Fatalf("%s %s: got %d, want 401", route.method, route.path, w.Code)
		}
	}
}
