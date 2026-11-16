package repository

import (
	"context"
	"encoding/json"
	"mpp-be-consent/internal/registration/entity"
	"mpp-be-consent/internal/registration/service"
	"mpp-be-consent/internal/testsupport"
	"testing"
	"time"
)

func TestPostgresPersistence(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	if _, err := db.Exec("UPDATE jenis_layanan SET status_verifikasi='approved'"); err != nil {
		t.Fatal(err)
	}
	repo := Repository{DB: db}
	catalog, err := repo.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var reference string
	count := 0
	for _, item := range catalog {
		if item.JenisID != "32144" {
			continue
		}
		var standard map[string]string
		if err := json.Unmarshal(item.Standar, &standard); err != nil {
			t.Fatal(err)
		}
		if len(standard) != 15 || standard["biaya"] != "GRATIS" || standard["waktu_penyelesaian"] != "5 (lima) hari kerja" {
			t.Fatal("missing PDF section 3 standard")
		}
		if reference != "" && reference != string(item.Standar) {
			t.Fatal("MPP Digital standards differ")
		}
		reference = string(item.Standar)
		var schedule []any
		if err := json.Unmarshal(item.Jadwal, &schedule); err != nil || len(schedule) != 5 {
			t.Fatal("missing dummy schedule")
		}
		encoded, _ := json.Marshal(item)
		var payload map[string]any
		_ = json.Unmarshal(encoded, &payload)
		if _, exists := payload["kapasitas_dummy"]; exists {
			t.Fatal("capacity still exposed")
		}
		count++
	}
	if count != 2 {
		t.Fatal("expected two MPP Digital demo services")
	}
	svc := service.Service{Repo: repo, Now: time.Now}
	out, err := svc.Create(context.Background(), entity.Request{Pemohon: entity.Applicant{Nama: "Test Dummy", NIK: "0000000000000001"}, Tanggal: "2099-01-05", Layanan: []string{"184526", "295731", "962048"}})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM pendaftaran WHERE id=$1", out.ID)
	var original []byte
	original, _ = json.Marshal(out.Registration)
	for i := 0; i < 2; i++ {
		got, err := svc.Scan(context.Background(), out.BarcodeToken)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(got)
		if string(b) != string(original) {
			t.Fatal("scan changed snapshot")
		}
	}
	if _, err = svc.Scan(context.Background(), service.Token()); err != service.ErrNotFound {
		t.Fatal("unknown token must fail")
	}
}
