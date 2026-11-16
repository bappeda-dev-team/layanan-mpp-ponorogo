package migrations_test

import (
	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/migrations"
	"testing"
)

func TestSQLSeedsOnlyIPP(t *testing.T) {
	names, err := migrations.Names(true)
	if err != nil || len(names) != 1 || names[0] != "seeds/001_catalog.sql" {
		t.Fatalf("unexpected seed list: %v %v", names, err)
	}
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	testsupport.Apply(t, db)
	var n int
	if err = db.Get(&n, "SELECT count(*) FROM instansi_perangkat_daerah"); err != nil || n != 4 {
		t.Fatal("IPP seed not idempotent", n, err)
	}
	for _, table := range []string{"pegawai", "jenis_layanan", "layanan", "jadwal_jenis_layanan", "loket", "shift", "penugasan_operator", "pendaftaran", "hari_libur", "\"user\""} {
		if err = db.Get(&n, "SELECT count(*) FROM "+table); err != nil || n != 0 {
			t.Fatalf("unexpected dummy in %s: %d %v", table, n, err)
		}
	}
}
