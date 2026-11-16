package integration

import (
	"fmt"
	"testing"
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
	body := `{"pemohon":{"nama":"Pemohon","nik":"0000000000000001"},"tanggal_kunjungan":"2026-11-23","layanan_ids":["multi-a1","multi-a2","multi-b1"]}`
	made := record(s.call("POST", "/api/v1/pendaftaran", "", body, 201))
	if len(made["layanan"].([]any)) != 3 {
		t.Fatal("multi-service selection lost")
	}
	verify := func(code, kind string, used, sisa int) {
		data := record(s.call("GET", "/api/v1/jadwal/available?kode_ipp="+code+"&jenis_id="+kind+"&tanggal=2026-11-23", "", "", 200))
		j := data["jenisLayanan"].([]any)[0].(map[string]any)
		if j["kuotaTerpakai"] != float64(used) || j["sisaKuota"] != float64(sisa) {
			t.Fatal("wrong quota per jenis", j)
		}
	}
	verify("2.12.01", "multi-a", 1, 1)
	verify("5.02.01", "multi-b", 1, 0)
	// A later all-or-nothing booking cannot consume A's slot while B is full.
	s.call("POST", "/api/v1/pendaftaran", "", body, 409)
	verify("2.12.01", "multi-a", 1, 1)
	s.call("POST", "/api/v1/pendaftaran/batal", "", fmt.Sprintf(`{"barcode_token":%q}`, made["barcodeToken"]), 200)
	verify("2.12.01", "multi-a", 0, 2)
	verify("5.02.01", "multi-b", 0, 1)
}
