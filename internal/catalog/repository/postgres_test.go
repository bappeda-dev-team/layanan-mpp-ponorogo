package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/testsupport"
	"os"
	"testing"
	"time"
)

func TestCatalogPersistence(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	var err error
	id := fmt.Sprintf("test-%d", time.Now().UnixNano())
	ctx := testsupport.AsAdmin(context.Background(), id)
	if _, err = db.Exec("INSERT INTO instansi_perangkat_daerah(id,kode_ipp,ipp) VALUES($1,$1,'Test')", id); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM instansi_perangkat_daerah WHERE id=$1", id)
	if _, err = db.Exec("INSERT INTO jenis_layanan(id,kode_ipp,kode_gerai,jenis_layanan,kuota,status) VALUES($1,$1,'Test','Test',1,'aktif')", id); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM jenis_layanan WHERE id=$1", id)
	if _, err = db.Exec("INSERT INTO layanan(id,jenis_id,layanan,deskripsi) VALUES($1,$1,'Test','Test')", id); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM layanan WHERE id=$1", id)
	defer db.Exec("DELETE FROM jadwal_jenis_layanan WHERE jenis_id=$1", id)
	repo := Repository{DB: db}
	for _, day := range []string{"Senin", "Selasa"} {
		if err = repo.ReplaceSchedules(ctx, id, []entity.Schedule{{Hari: day, JamBuka: "08:00", JamTutup: "15:00"}}); err != nil {
			t.Fatal(err)
		}
	}
	serviceType, err := repo.Type(ctx, id)
	got := serviceType.Jadwal
	if err != nil || len(got) != 1 || got[0].Hari != "Selasa" {
		t.Fatalf("schedule replacement: %v %v", got, err)
	}
	b, err := os.ReadFile("../../../api/standar-pelayanan-dummy.json")
	if err != nil {
		t.Fatal(err)
	}
	var v entity.Standard
	if err = json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if err = repo.SaveStandard(ctx, id, v); err != nil {
		t.Fatal(err)
	}
	out, err := repo.Standard(ctx, id)
	var saved entity.Standard
	if err == nil {
		err = json.Unmarshal(out, &saved)
	}
	if err != nil || saved != v {
		t.Fatalf("standard roundtrip: %v", err)
	}
	var requirement string
	if err = db.Get(&requirement, "SELECT persyaratan->>'uraian' FROM layanan WHERE id=$1", id); err != nil || requirement != v.Persyaratan {
		t.Fatal("requirements not synchronized")
	}
}

func TestRequestedSeedAndPreservation(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	for table, want := range map[string]int{"instansi_perangkat_daerah": 5, "jenis_layanan": 9, "layanan": 18, "jadwal_jenis_layanan": 23} {
		var count int
		if err := db.Get(&count, "SELECT count(*) FROM "+table); err != nil || count != want {
			t.Fatalf("%s: got %d want %d: %v", table, count, want, err)
		}
	}
	repo := Repository{DB: db}
	b, err := repo.Standard(testsupport.AsSuper(context.Background()), "184526")
	if err != nil {
		t.Fatal(err)
	}
	var minimal struct {
		Waktu  int    `json:"waktu_menit"`
		Produk string `json:"produk"`
	}
	if err = json.Unmarshal(b, &minimal); err != nil || minimal.Waktu != 20 || minimal.Produk != "Perekaman biometrik KTP-el" {
		t.Fatalf("minimal standard lost: %s %v", b, err)
	}
	a, err := repo.Standard(testsupport.AsSuper(context.Background()), "5314315")
	if err != nil {
		t.Fatal(err)
	}
	b, err = repo.Standard(testsupport.AsSuper(context.Background()), "5314316")
	if err != nil || string(a) != string(b) {
		t.Fatal("PDF standards must remain identical")
	}
	if _, err = db.Exec(`UPDATE layanan SET persyaratan='{"dokumen":["Edited"]}',standar_pelayanan='{"produk":"Edited"}' WHERE id='184526'; UPDATE jadwal_jenis_layanan SET jam_buka='09:30' WHERE jenis_id='162407' AND hari='Senin'`); err != nil {
		t.Fatal(err)
	}
	testsupport.Apply(t, db)
	var product, start string
	if err = db.Get(&product, "SELECT standar_pelayanan->>'produk' FROM layanan WHERE id='184526'"); err != nil || product != "Edited" {
		t.Fatal("seed overwrote edited standard")
	}
	if err = db.Get(&start, "SELECT to_char(jam_buka,'HH24:MI') FROM jadwal_jenis_layanan WHERE jenis_id='162407' AND hari='Senin'"); err != nil || start != "09:30" {
		t.Fatal("seed overwrote edited schedule")
	}
}
