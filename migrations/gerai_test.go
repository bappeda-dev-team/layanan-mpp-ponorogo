package migrations_test

import (
	"context"
	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/migrations"
	"testing"
)

func TestGeraiMergedIntoIPP(t *testing.T) {
	db := testsupport.Database(t)
	ctx := context.Background()
	names, _ := migrations.Names(false)
	for _, n := range names {
		if n == "011_merge_gerai_into_ipp.sql" {
			continue
		}
		if err := migrations.Apply(ctx, db, n); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO instansi_perangkat_daerah(id,kode_ipp,ipp) VALUES('a','IPP1','Example'); INSERT INTO gerai(kode_ipp,kode_gerai,nama) VALUES('IPP1','G1','Legacy name'); INSERT INTO loket(id,kode_ipp,kode_gerai,nomor_loket) VALUES('l1','IPP1','G1','1'),('l2','IPP1','G1','2')`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		for _, n := range names {
			if err := migrations.Apply(ctx, db, n); err != nil {
				t.Fatal(err)
			}
		}
	}
	var code string
	if err := db.Get(&code, `SELECT kode_gerai FROM instansi_perangkat_daerah WHERE kode_ipp='IPP1'`); err != nil || code != "G1" {
		t.Fatal("gerai mapping lost")
	}
	var count int
	if err := db.Get(&count, `SELECT count(*) FROM loket l JOIN instansi_perangkat_daerah i ON (l.kode_ipp,l.kode_gerai)=(i.kode_ipp,i.kode_gerai)`); err != nil || count != 2 {
		t.Fatal("loket relation lost")
	}
	if err := db.Get(&code, `SELECT nama FROM gerai_legacy WHERE kode_ipp='IPP1'`); err != nil || code != "Legacy name" {
		t.Fatal("legacy data lost")
	}
	if _, err := db.Exec(`INSERT INTO loket(id,kode_ipp,kode_gerai,nomor_loket) VALUES('bad','IPP1','OTHER','3')`); err == nil {
		t.Fatal("second gerai accepted")
	}
}
