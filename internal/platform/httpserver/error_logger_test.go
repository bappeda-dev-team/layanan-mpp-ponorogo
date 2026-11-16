package httpserver

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
)

func TestErrorLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var output bytes.Buffer
	clock := func() time.Time { return time.Date(2026, 11, 15, 18, 0, 0, 0, time.UTC) }
	r := gin.New()
	r.Use(errorLogger(&output, clock), apiresponse.Recovery())
	credentials, err := NewBasicCredentials("test-user", "TestPassword123456!")
	if err != nil {
		t.Fatal(err)
	}
	r.POST("/api/v1/auth/login", credentials.Guard(), func(c *gin.Context) { apiresponse.Write(c, 200, "OK", nil) })
	r.GET("/ok", func(c *gin.Context) { apiresponse.Write(c, 200, "OK", nil) })
	r.POST("/api/v1/admin/loket", func(c *gin.Context) {
		apiresponse.Fail(c, apperror.Conflict("Nomor loket sudah digunakan pada IPP ini"))
	})
	r.GET("/secret/:id", func(c *gin.Context) { apiresponse.Fail(c, errors.New("database password=do-not-log")) })
	r.GET("/panic", func(c *gin.Context) { panic("sensitive panic") })
	r.GET("/lines", func(c *gin.Context) { apiresponse.Fail(c, apperror.BadRequest("bad\nforged\rline")) })
	cases := []struct {
		method, path string
		status       int
		want         string
	}{
		{"GET", "/ok", 200, ""},
		{"POST", "/api/v1/auth/login", 401, "16-11-2026 POST /api/v1/auth/login 401 Basic authentication required\n"},
		{"POST", "/api/v1/admin/loket?token=private", 409, "16-11-2026 POST /api/v1/admin/loket 409 Nomor loket sudah digunakan pada IPP ini\n"},
		{"GET", "/secret/private-id", 500, "16-11-2026 GET /secret/:id 500 An unexpected error occurred. Please contact support.\n"},
		{"GET", "/missing?password=private", 404, "16-11-2026 GET <unmatched> 404 Not Found\n"},
		{"GET", "/panic", 500, "16-11-2026 GET /panic 500 An unexpected error occurred. Please contact support.\n"},
		{"GET", "/lines", 400, "16-11-2026 GET /lines 400 bad forged line\n"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			output.Reset()
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"password":"private"}`))
			req.Header.Set("Authorization", "Bearer private")
			r.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status: %d", w.Code)
			}
			expected := tc.want
			if expected != "" {
				expected = "\x1b[31m" + strings.TrimSuffix(expected, "\n") + "\x1b[0m\n"
			}
			if output.String() != expected {
				t.Fatalf("log: got %q want %q", output.String(), expected)
			}
		})
	}
}
