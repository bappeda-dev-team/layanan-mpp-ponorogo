package integration

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// This test owns its catalog fixture, independent of optional production dummy seeds.
func TestMultiLayananQuotaPerJenisAfterSuccess(t *testing.T) {
	s := setup(t)
	_, err := s.db.Exec(`UPDATE instansi_perangkat_daerah SET kode_gerai='G01' WHERE kode_ipp='2.12.01';
 UPDATE instansi_perangkat_daerah SET kode_gerai='G03' WHERE kode_ipp='5.02.01';
 INSERT INTO jenis_layanan(id,kode_ipp,kode_gerai,jenis_layanan,kuota,status,status_verifikasi) VALUES
 ('multi-a','2.12.01','G01','Jenis A',2,'aktif','approved'),('multi-b','5.02.01','G03','Jenis B',1,'aktif','approved');
 INSERT INTO jadwal_jenis_layanan(jenis_id,hari,jam_buka,jam_tutup) VALUES('multi-a','Senin','08:00','15:00'),('multi-b','Senin','08:00','15:00');
 INSERT INTO layanan(id,jenis_id,layanan,deskripsi) VALUES('multi-a1','multi-a','Layanan A1','Test'),('multi-a2','multi-a','Layanan A2','Test'),('multi-b1','multi-b','Layanan B1','Test');`)
	if err != nil {
		t.Fatal(err)
	}
	catalog := s.call("GET", "/api/v1/jenis-layanan/multi-a/layanan", "", "", 200)["data"].([]any)
	if len(catalog) != 2 {
		t.Fatal("expected two services in selected type", catalog)
	}
	item := catalog[0].(map[string]any)
	if item["singkatan"] != "Dukcapil" || item["layanan"] != "Layanan A1" || len(item) != 13 {
		t.Fatal("unexpected service projection", item)
	}
	body := `{"pemohon":{"nama":"Pemohon","nik":"0000000000000001"},"tanggal_kunjungan":"2026-11-23","layanan_ids":["multi-a1","multi-a2","multi-b1"]}`
	// A same-day booking before opening is rejected through both public entry points.
	today := strings.Replace(body, "2026-11-23", "2026-11-16", 1)
	checkToday := "/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=multi-a&tanggal=2026-11-16"
	check := record(s.call("GET", checkToday, "", "", 200))
	if check["available"] != false || len(check) != 5 || check["jenisLayanan"] != "Jenis A" || check["ipp"] != "Dukcapil" || check["hari"] != "Senin" || check["tanggal"] != "2026-11-16" {
		t.Fatal("before-opening availability was not rejected", check)
	}
	s.call("POST", "/api/v1/pendaftaran", "", today, 409)
	s.now = s.now.Add(time.Second)
	check = record(s.call("GET", checkToday, "", "", 200))
	todayKinds := s.call("GET", "/api/v1/ipp/2.12.01/jenis-layanan?tanggal=2026-11-16", "", "", 200)["data"].([]any)
	if check["available"] != true || todayKinds[0].(map[string]any)["kuotaTerpakai"] != float64(0) {
		t.Fatal("availability at opening or quota after rejected booking is incorrect", check)
	}
	made := record(s.call("POST", "/api/v1/pendaftaran", "", body, 201))
	if len(made["layanan"].([]any)) != 3 {
		t.Fatal("multi-service selection lost")
	}
	verify := func(code, kind string, used, sisa int) {
		data := s.call("GET", "/api/v1/ipp/"+code+"/jenis-layanan?tanggal=2026-11-23", "", "", 200)["data"].([]any)
		j := data[0].(map[string]any)
		if j["id"] != kind || j["kuotaTerpakai"] != float64(used) || j["sisaKuota"] != float64(sisa) {
			t.Fatal("wrong quota per jenis", j)
		}
	}
	verify("2.12.01", "multi-a", 1, 1)
	verify("5.02.01", "multi-b", 1, 0)
	// A later all-or-nothing booking cannot consume A's slot while B is full.
	s.call("POST", "/api/v1/pendaftaran", "", body, 409)
	verify("2.12.01", "multi-a", 1, 1)
	s.call("POST", "/api/v1/pendaftaran/batal", s.login(s.super), fmt.Sprintf(`{"manual_code":%q}`, made["manualCode"]), 200)
	verify("2.12.01", "multi-a", 0, 2)
	verify("5.02.01", "multi-b", 0, 1)
}

func TestServiceTypesFilterByScheduledDay(t *testing.T) {
	s := setup(t)
	_, err := s.db.Exec(`INSERT INTO jenis_layanan(id,kode_ipp,kode_gerai,jenis_layanan,kuota,status,status_verifikasi) VALUES
		('filter-mon','2.12.01','G01','Jenis Senin',2,'aktif','approved'),
		('filter-tue','2.12.01','G01','Jenis Selasa',2,'aktif','approved');
		INSERT INTO jadwal_jenis_layanan(jenis_id,hari,jam_buka,jam_tutup) VALUES
		('filter-mon','Senin','08:00','15:00'),('filter-tue','Selasa','08:00','15:00');`)
	if err != nil {
		t.Fatal(err)
	}
	const list = "/api/v1/ipp/2.12.01/jenis-layanan"
	if all := s.call("GET", list, "", "", 200)["data"].([]any); len(all) != 2 {
		t.Fatal("expected all service types without a date filter", all)
	}
	if tuesday := s.call("GET", list+"?tanggal=2026-11-17", "", "", 200)["data"].([]any); len(tuesday) != 1 || tuesday[0].(map[string]any)["id"] != "filter-tue" {
		t.Fatal("expected only services scheduled on Tuesday", tuesday)
	}
	if closed := s.call("GET", list+"?tanggal=2026-11-18", "", "", 200)["data"].([]any); len(closed) != 0 {
		t.Fatal("expected no service types on Wednesday", closed)
	}
}

func TestRegistrationRejectsDuplicateCompleteApplicant(t *testing.T) {
	s := setup(t)
	_, err := s.db.Exec(`
		INSERT INTO jenis_layanan(id,kode_ipp,kode_gerai,jenis_layanan,kuota,status,status_verifikasi)
		VALUES ('duplicate-kind','2.12.01','G01','Uji Duplikat',3,'aktif','approved');
		INSERT INTO jadwal_jenis_layanan(jenis_id,hari,jam_buka,jam_tutup)
		VALUES ('duplicate-kind','Senin','08:00','15:00');
		INSERT INTO layanan(id,jenis_id,layanan,deskripsi)
		VALUES ('duplicate-service','duplicate-kind','Uji Duplikat','Test');`)
	if err != nil {
		t.Fatal(err)
	}
	const path = "/api/v1/pendaftaran"
	body := `{"pemohon":{"nama":"Pemohon Uji","alamat":"Alamat Uji","email":"pemohon@example.com","nik":"0000000000000001","jenis_kelamin":"L","tempat_lahir":"Madiun","tanggal_lahir":"1998-04-07","nomor_telepon":"081234567890"},"tanggal_kunjungan":"2026-11-23","layanan_ids":["duplicate-service"]}`
	made := record(s.call("POST", path, "", body, 201))

	next := strings.Replace(body, "2026-11-23", "2026-11-30", 1)
	out := s.call("POST", path, "", next, 409)
	if out["message"] != "Anda sudah melakukan pendaftaran sebelumnya di tanggal 2026-11-23" {
		t.Fatal("expected previous visit date in duplicate response", out)
	}
	s.call("POST", path, "", strings.Replace(next, "081234567890", "081234567891", 1), 201)
	const cancel = path + "/batal"
	cancelBody := fmt.Sprintf(`{"manual_code":%q}`, made["manualCode"])
	s.call("POST", cancel, "", cancelBody, 401)
	s.call("POST", cancel, s.login(s.other), cancelBody, 404)
	admin := s.login(s.admin)
	for range 2 {
		if canceled := record(s.call("POST", cancel, admin, cancelBody, 200)); canceled["status"] != "canceled" {
			t.Fatal("expected canceled registration", canceled)
		}
	}
	list := s.call("GET", "/api/v1/ipp/2.12.01/jenis-layanan?tanggal=2026-11-23", "", "", 200)["data"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["kuotaTerpakai"] != float64(0) {
		t.Fatal("expected cancellation to release the quota", list)
	}
}
