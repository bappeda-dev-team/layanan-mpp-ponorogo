package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	cataloghttp "mpp-be-consent/internal/catalog/handler"
	"mpp-be-consent/internal/catalog/service"
	"mpp-be-consent/internal/testsupport"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTypeCRUDHTTP(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	if _, err := db.Exec("UPDATE instansi_perangkat_daerah SET kode_gerai='G01' WHERE kode_ipp='2.12.01'"); err != nil {
		t.Fatal(err)
	}
	repo := Repository{DB: db}
	now, _ := time.Parse(time.RFC3339, "2026-11-16T01:00:00Z")
	svc := service.TypeService{Repo: repo, Now: func() time.Time { return now }}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(testsupport.AsAdmin(c.Request.Context(), "2.12.01"))
		c.Next()
	})
	cataloghttp.TypeHandler{Service: svc}.Register(r)
	cataloghttp.Handler{Service: service.Service{Repo: repo}}.Register(r)
	call := func(method, path, body string, status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	payload := `{"kode_ipp":"2.12.01","kode_gerai":"G01","jenis_layanan":"Jenis tanpa layanan","kuota":0,"catatan":null,"jadwal":[{"hari":"Senin","jam_buka":"08:00","jam_tutup":"15:00"}]}`
	out := call("POST", "/api/v1/jenis-layanan", payload, 201)
	created := out["data"].(map[string]any)
	id := created["id"].(string)
	if created["status"] != "aktif" {
		t.Fatal("opening inclusive status")
	}
	list := call("GET", "/api/v1/jenis-layanan?kode_ipp=2.12.01", "", 200)
	if len(list) != 4 {
		t.Fatal("get-all envelope must match requested four fields")
	}
	if list["message"] != fmt.Sprintf("Success get %d Jenis Layanan", len(list["data"].([]any))) {
		t.Fatal("incorrect list count message")
	}
	nested := call("GET", "/api/v1/ipp/2.12.01/jenis-layanan", "", 200)
	camelFilter := call("GET", "/api/v1/jenis-layanan?kodeIpp=2.12.01", "", 200)
	if len(nested["data"].([]any)) != len(list["data"].([]any)) || len(camelFilter["data"].([]any)) != len(list["data"].([]any)) {
		t.Fatal("IPP filter aliases differ")
	}
	for _, row := range nested["data"].([]any) {
		item := row.(map[string]any)
		if item["id"] == id && item["statusVerifikasi"] != "draft" {
			t.Fatalf("unexpected verification status: %v", item["statusVerifikasi"])
		}
	}
	found := false
	for _, row := range list["data"].([]any) {
		item := row.(map[string]any)
		if len(item) != 7 {
			t.Fatalf("unexpected type fields: %+v", item)
		}
		if item["id"] == id {
			found = true
			if item["namaIpp"] != "Dukcapil" {
				t.Fatal("namaIpp must come from IPP master")
			}
			if _, ok := item["kodeIpp"]; ok {
				t.Fatal("kodeIpp should not be exposed")
			}
			if _, ok := item["catatan"]; ok {
				t.Fatal("catatan should not be exposed")
			}
		}
	}
	if !found {
		t.Fatal("type without service missing")
	}
	update := strings.Replace(payload, "Jenis tanpa layanan", "Revisi jenis", 1)
	update = strings.Replace(update, "\"kuota\":0", "\"kuota\":25", 1)
	call("PUT", "/api/v1/jenis-layanan/"+id, update, 200)
	now = now.Add(7 * time.Hour)
	got := call("GET", "/api/v1/jenis-layanan/"+id, "", 200)["data"].(map[string]any)
	if got["status"] != "nonaktif" || got["jenisLayanan"] != "Revisi jenis" {
		t.Fatal("dynamic closing status or update incorrect")
	}
	// Invalid schedules and missing IPP must not partially alter the stored row.
	invalid := strings.Replace(update, "15:00", "07:00", 1)
	call("PUT", "/api/v1/jenis-layanan/"+id, invalid, 400)
	missing := strings.Replace(update, "2.12.01", "missing", 1)
	call("PUT", "/api/v1/jenis-layanan/"+id, missing, 403)
	stored, err := repo.Type(testsupport.AsAdmin(context.Background(), "2.12.01"), id)
	if err != nil || stored.KodeIPP != "2.12.01" || stored.Jadwal[0].JamTutup != "15:00" {
		t.Fatal("failed update was not atomic")
	}
	withStatus := strings.Replace(payload, `"kuota":0`, `"kuota":0,"status":"aktif"`, 1)
	call("POST", "/api/v1/jenis-layanan", withStatus, 400)
	// Retain a dependent service while deleting the type.
	if _, err = db.Exec("INSERT INTO layanan(id,jenis_id,layanan,deskripsi) VALUES($1,$2,'Dependent','Fixture')", id, id); err != nil {
		t.Fatal(err)
	}
	call("DELETE", "/api/v1/jenis-layanan/"+id, "", 200)
	call("GET", "/api/v1/jenis-layanan/"+id, "", 404)
	call("PUT", "/api/v1/jenis-layanan/"+id, update, 404)
	call("PUT", "/api/v1/jenis-layanan/"+id+"/jadwal", `{"jadwal":[]}`, 404)
	call("DELETE", "/api/v1/jenis-layanan/"+id, "", 404)
	var count int
	if err = db.Get(&count, "SELECT count(*) FROM layanan WHERE jenis_id=$1", id); err != nil || count != 1 {
		t.Fatal("soft delete removed service")
	}
	// Empty filter returns an array, not null.
	empty := call("GET", "/api/v1/jenis-layanan?kode_ipp=missing", "", 200)
	if v, ok := empty["data"].([]any); !ok || len(v) != 0 {
		t.Fatal("empty list contract")
	}
	// Status with no schedule is nonaktif.
	noSchedule := strings.Replace(payload, `[{"hari":"Senin","jam_buka":"08:00","jam_tutup":"15:00"}]`, `[]`, 1)
	out = call("POST", "/api/v1/jenis-layanan", noSchedule, 201)
	if out["data"].(map[string]any)["status"] != "nonaktif" {
		t.Fatal("no schedule status")
	}
}
