package swagger

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"mpp-be-consent/internal/platform/httpserver"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSwaggerRequiresBasic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	basic, _ := httpserver.NewBasicCredentials("mallpelayananpublikpng", "BasicTestPassword123!")
	r := gin.New()
	r.Use(httpserver.Common())
	Register(r, basic)
	for _, path := range []string{"/swagger", "/swagger/", "/swagger/index.html", "/swagger/openapi.json", "/swagger/swagger-ui.css", "/swagger/swagger-ui-bundle.js", "/swagger/initializer.js"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatalf("unprotected Swagger asset %s", path)
		}
	}
	for _, tt := range []struct {
		path   string
		status int
	}{{"/swagger", 302}, {"/swagger/", 200}, {"/swagger/openapi.json", 200}, {"/swagger/swagger-ui.css", 200}, {"/swagger/swagger-ui-bundle.js", 200}, {"/swagger/initializer.js", 200}, {"/swagger/not-a-file", 404}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", tt.path, nil)
		req.SetBasicAuth(basic.Username, basic.Password)
		r.ServeHTTP(w, req)
		if w.Code != tt.status {
			t.Fatalf("%s: %d", tt.path, w.Code)
		}
		if tt.path == "/swagger/" {
			if !strings.Contains(w.Body.String(), "./swagger-ui-bundle.js") || strings.Contains(w.Body.String(), basic.Password) {
				t.Fatal("invalid/private Swagger HTML")
			}
		}
		if tt.path == "/swagger/openapi.json" {
			var spec map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &spec); err != nil {
				t.Fatal(err)
			}
			if spec["openapi"] != "3.0.3" {
				t.Fatal("wrong spec")
			}
		}
	}
}
