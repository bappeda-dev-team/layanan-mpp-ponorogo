package handler

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/internal/registration/entity"
	"mpp-be-consent/internal/registration/service"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type stub struct{}

func (stub) Catalog(context.Context) ([]entity.Service, error) { return []entity.Service{}, nil }
func (stub) Save(context.Context, entity.Stored) error         { return nil }
func (stub) Find(context.Context, string) (entity.Registration, error) {
	return entity.Registration{}, service.ErrNotFound
}
func (stub) FindByManualCode(context.Context, string, string) (entity.Registration, error) {
	return entity.Registration{}, nil
}

func TestHTTPContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(httpserver.Common())
	Handler{Service: service.Service{Repo: stub{}, Now: time.Now}}.Register(r)
	for _, tt := range []struct {
		method, path, body string
		status             int
	}{{"POST", "/api/v1/barcode/scan", `{"barcode_token":"bad"}`, 400}, {"POST", "/api/v1/barcode/scan", `{"barcode_token":"` + strings.Repeat("a", 48) + `"}`, 404}, {"GET", "/api/v1/layanan?limit=0", "", 400}, {"GET", "/api/v1/layanan", "", 200}, {"GET", "/missing", "", 404}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != tt.status {
			t.Fatalf("%s: %d %s", tt.path, w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if w.Header().Get("X-Request-ID") == "" || body["statusCode"] != float64(tt.status) {
			t.Fatal("invalid envelope")
		}
	}
}

type revisedCatalog struct{ stub }

func (revisedCatalog) Catalog(context.Context) ([]entity.Service, error) {
	return []entity.Service{{ID: "test", Nama: "Layanan contoh", JenisID: "jenis", Jenis: "Jenis contoh", IPPID: "instansi", IPP: "Instansi contoh", KodeIPP: "KODE", KodeGerai: "GERAI", StatusJenis: "aktif", IsAktif: true, Persyaratan: json.RawMessage(`{"uraian":"KTP"}`), Jadwal: json.RawMessage(`[]`), Standar: json.RawMessage(`{}`)}}, nil
}
func TestRevisedCatalogContract(t *testing.T) {
	r := gin.New()
	r.Use(httpserver.Common())
	Handler{Service: service.Service{Repo: revisedCatalog{}, Now: time.Now}}.Register(r)
	for _, path := range []string{"/api/v1/layanan?jenis_id=jenis"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(w.Body.String())
		}
		var body struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Data) != 1 || body.Data[0]["kodeIpp"] != "KODE" {
			t.Fatal(w.Body.String())
		}
		if _, old := body.Data[0]["nama"]; old {
			t.Fatal("old name field still exposed")
		}
		if strings.Contains(path, "/layanan?") {
			if _, ok := body.Data[0]["persyaratan"].(map[string]any); !ok {
				t.Fatal("persyaratan must be object")
			}
		}
	}
}

func TestServicesByTypeAliases(t *testing.T) {
	r := gin.New()
	r.Use(httpserver.Common())
	Handler{Service: service.Service{Repo: revisedCatalog{}, Now: time.Now}}.Register(r)
	for _, path := range []string{"/api/v1/layanan?jenisId=jenis", "/api/v1/layanan?jenis_id=jenis", "/api/v1/jenis-layanan/jenis/layanan"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var out struct {
			Data    []map[string]any `json:"data"`
			Message string           `json:"message"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 || len(out.Data) != 1 {
			t.Fatalf("%s: %s %v", path, w.Body.String(), err)
		}
		if out.Message != "Success get 1 Layanan" {
			t.Fatal(w.Body.String())
		}
		if strings.HasPrefix(path, "/api/v1/jenis-layanan/") {
			fields := []string{"id", "kodeIpp", "ipp", "singkatan", "logoImg", "kodeGerai", "statusJenis", "layanan", "deskripsi", "estimasiDurasi", "isAktif", "persyaratan", "jadwal", "standarPelayanan"}
			if len(out.Data[0]) != len(fields) || out.Data[0]["id"] != "test" {
				t.Fatal(w.Body.String())
			}
			remainder := w.Body.String()
			for _, field := range fields {
				_, rest, found := strings.Cut(remainder, `"`+field+`":`)
				if !found {
					t.Fatalf("missing or out-of-order field %q: %s", field, w.Body.String())
				}
				remainder = rest
			}
		} else if out.Data[0]["jenisId"] != "jenis" {
			t.Fatal(w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/jenis-layanan/other/layanan", nil))
	var out struct {
		Data []any `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if len(out.Data) != 0 {
		t.Fatal("filter ignored")
	}
}

func (stub) Cancel(context.Context, string, identity.Principal) (entity.Registration, error) {
	return entity.Registration{}, service.ErrNotFound
}
