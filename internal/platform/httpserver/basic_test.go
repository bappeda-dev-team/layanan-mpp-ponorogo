package httpserver

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	id "mpp-be-consent/internal/auth/entity"
	"net/http/httptest"
	"testing"
)

func TestBasicGuard(t *testing.T) {
	gin.SetMode(gin.TestMode)
	basic, err := NewBasicCredentials("mallpelayananpublikpng", "BasicTestPassword123!")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, user, password, header string
		want                         int
	}{{"missing", "", "", "", 401}, {"wrong user", "wrong", "BasicTestPassword123!", "", 401}, {"wrong password", "mallpelayananpublikpng", "wrong", "", 401}, {"malformed", "", "", "Basic bad-base64", 401}, {"bearer cannot replace basic", "", "", "Bearer role-token", 401}, {"correct", "mallpelayananpublikpng", "BasicTestPassword123!", "", 200}} {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(Common())
			r.GET("/entry", basic.Guard(), func(c *gin.Context) { c.Status(200) })
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/entry", nil)
			if tt.user != "" {
				req.SetBasicAuth(tt.user, tt.password)
			}
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			r.ServeHTTP(w, req)
			if w.Code != tt.want {
				t.Fatal(w.Body.String())
			}
			if tt.want == 401 {
				if w.Header().Get("WWW-Authenticate") == "" {
					t.Fatal("missing Basic challenge")
				}
				var out map[string]any
				if err = json.Unmarshal(w.Body.Bytes(), &out); err != nil || len(out) != 4 || out["data"] != nil {
					t.Fatal("invalid error envelope")
				}
			}
		})
	}
	r := gin.New()
	r.GET("/admin", basic.Guard(), Only(id.AdminIPP), func(c *gin.Context) { c.Status(200) })
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/admin", nil)
	req.SetBasicAuth(basic.Username, basic.Password)
	r.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("Basic must not grant an Admin role")
	}
	if _, err = NewBasicCredentials("", "short"); err == nil {
		t.Fatal("empty config accepted")
	}
}
