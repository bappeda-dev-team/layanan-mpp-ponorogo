package repository

import (
	"context"
	"encoding/json"
	"testing"

	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/testsupport"
)

func TestPendingVerificationDailyQuota(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	_, err := db.Exec(`
		INSERT INTO jenis_layanan(id,kode_ipp,kode_gerai,jenis_layanan,kuota,status,status_verifikasi)
		VALUES ('quota-test','2.12.01','G01','Jenis Uji',7,'aktif','pending'),
		       ('status-draft','2.12.01','G01','Jenis Draft',7,'aktif','draft'),
		       ('status-approved','2.12.01','G01','Jenis Approved',7,'aktif','approved'),
		       ('status-rejected','2.12.01','G01','Jenis Rejected',7,'aktif','rejected'),
		       ('other-approved','5.02.01','G03','Jenis Approved Lain',7,'aktif','approved');
		INSERT INTO pengajuan_katalog(id,jenis_id,revision,status,snapshot,submitted_by,submitted_at)
		SELECT 'quota-submit',id,revision,'pending','{"jenis":{"jenis_layanan":"Jenis Uji","kuota":3}}'::jsonb,'fixture-admin',now()
		FROM jenis_layanan WHERE id='quota-test';
	`)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := (Repository{DB: db}).VerificationList(testsupport.AsSuper(context.Background()), "2.12.01", "pending")
	if err != nil {
		t.Fatal(err)
	}
	var response []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	if len(response) != 1 {
		t.Fatalf("expected one pengajuan: %s", raw)
	}
	if _, exists := response[0]["pengajuanId"]; exists {
		t.Fatal("unexpected pengajuanId")
	}
	var items []entity.VerificationSummary
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].KuotaHarian != 3 || items[0].JenisLayananID != "quota-test" {
		t.Fatalf("expected submitted quota 3 and jenis layanan ID quota-test: %s", raw)
	}
	for _, status := range []string{"draft", "approved", "rejected"} {
		raw, err := (Repository{DB: db}).VerificationList(testsupport.AsSuper(context.Background()), "2.12.01", status)
		if err != nil {
			t.Fatal(err)
		}
		items = nil
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0].JenisLayananID != "status-"+status || items[0].Status != status || items[0].SubmittedAt != nil {
			t.Fatalf("unexpected %s list: %s", status, raw)
		}
	}
}
