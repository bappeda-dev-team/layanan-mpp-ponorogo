package apiresponse

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"mpp-be-consent/pkg/apperror"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		err     error
		status  int
		message string
	}{{fmt.Errorf("wrapped: %w", apperror.NotFound("Missing")), 404, "Missing"}, {apperror.Validation(map[string]string{"nama": "Required"}), 400, "Validation failed"}, {errors.New("private SQL password detail"), 500, "An unexpected error occurred. Please contact support."}} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		Fail(c, tt.err)
		var r map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if w.Code != tt.status || r["success"] != false || r["message"] != tt.message || len(r) != 4 {
			t.Fatal(w.Body.String())
		}
		if tt.status == 500 {
			if data, ok := r["data"]; !ok || data != nil {
				t.Fatal("error must contain data:null")
			}
		}
	}
}
func TestEmptyListAndCreated(t *testing.T) {
	r := New[any](200, "Berhasil", []string{})
	b, _ := json.Marshal(r)
	var v map[string]any
	_ = json.Unmarshal(b, &v)
	if _, ok := v["data"]; !ok {
		t.Fatal("empty list must be present")
	}
	if Created("x").StatusCode != 201 || !Created("x").Success {
		t.Fatal("created contract")
	}
}

func TestGetAllMessageAndEmptyArray(t *testing.T) {
	r := GetAll(make([]string, 25), "Jenis Layanan")
	if r.Message != "Success get 25 Jenis Layanan" {
		t.Fatal(r.Message)
	}
	empty := GetAll([]string(nil), "Jenis Layanan")
	b, _ := json.Marshal(empty)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	if out["message"] != "Success get 0 Jenis Layanan" {
		t.Fatal(out)
	}
	if v, ok := out["data"].([]any); !ok || len(v) != 0 {
		t.Fatal("empty data must be []")
	}
}

func TestCamelCaseEnvelope(t *testing.T) {
	payload := map[string]any{"kode_ipp": "2.12.01", "jadwal": []any{map[string]any{"jam_buka": "08:00", "jam_tutup": "15:00"}}, "standar_pelayanan": json.RawMessage(`{"waktu_menit":20,"produk_layanan":"Contoh"}`), "created_at": "unchanged_value", "big_number": json.Number("9007199254740993")}
	b, err := json.Marshal(Success(payload, "Success"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), `{"statusCode":200,"success":true,`) {
		t.Fatal(string(b))
	}
	for _, part := range []string{`"kodeIpp":"2.12.01"`, `"jamBuka":"08:00"`, `"standarPelayanan"`, `"waktuMenit":20`, `"bigNumber":9007199254740993`, `"createdAt":"unchanged_value"`} {
		if !strings.Contains(string(b), part) {
			t.Fatalf("missing %s in %s", part, b)
		}
	}
	if _, ok := payload["kode_ipp"]; !ok {
		t.Fatal("helper mutated input")
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	Fail(c, apperror.Validation(map[string]string{"kode_ipp": "Required", "jadwal.jam_buka": "Required"}))
	if !strings.Contains(w.Body.String(), `"kodeIpp":"Required"`) || !strings.Contains(w.Body.String(), `"jadwal.jamBuka":"Required"`) {
		t.Fatal(w.Body.String())
	}
}
