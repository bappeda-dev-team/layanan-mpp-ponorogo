package repository

import (
	"context"
	"mpp-be-consent/internal/testsupport"
	"testing"
)

func TestLegacyUpgrade(t *testing.T) {
	db := testsupport.Database(t)
	_, err := db.Exec(`CREATE TABLE ipp(id text PRIMARY KEY,nama text NOT NULL);
 CREATE TABLE jenis_layanan(id text PRIMARY KEY,ipp_id text REFERENCES ipp(id),nama text,kapasitas int CHECK(kapasitas>=0));
 CREATE TABLE layanan(id text PRIMARY KEY,jenis_id text REFERENCES jenis_layanan(id),nama text,persyaratan text NOT NULL,aktif boolean DEFAULT true,disetujui boolean DEFAULT true);
 CREATE TABLE jadwal_jenis_layanan(jenis_id text REFERENCES jenis_layanan(id),hari smallint CHECK(hari BETWEEN 1 AND 7),jam_buka time,jam_tutup time,PRIMARY KEY(jenis_id,hari));
 CREATE TABLE standar_pelayanan(layanan_id text PRIMARY KEY REFERENCES layanan(id),komponen jsonb,updated_at timestamptz DEFAULT now());
 CREATE TABLE pendaftaran(id text PRIMARY KEY,token_hash text UNIQUE,snapshot jsonb,created_at timestamptz DEFAULT now());
 INSERT INTO ipp VALUES('legacy','Instansi Lama');
 INSERT INTO jenis_layanan VALUES('legacy','legacy','Jenis Lama',10);
 INSERT INTO layanan VALUES('legacy','legacy','Layanan Lama','Dokumen lama',true,true);
 INSERT INTO jadwal_jenis_layanan VALUES('legacy',1,'08:00','15:00');
 INSERT INTO standar_pelayanan(layanan_id,komponen) VALUES('legacy','{"biaya":"GRATIS"}');
 INSERT INTO pendaftaran(id,token_hash,snapshot) VALUES('legacy','legacy','{"id":"legacy","layanan":[{"id":"legacy","nama":"Nama Snapshot","jenis":"Jenis Snapshot","ipp_id":"legacy","persyaratan":"KTP"}]}');`)
	if err != nil {
		t.Fatal(err)
	}
	testsupport.Apply(t, db)
	testsupport.Apply(t, db)
	var day, requirement, standard string
	if err = db.Get(&day, "SELECT hari FROM jadwal_jenis_layanan WHERE jenis_id='legacy'"); err != nil || day != "Senin" {
		t.Fatalf("weekday conversion %s %v", day, err)
	}
	if err = db.Get(&requirement, "SELECT persyaratan->>'uraian' FROM layanan WHERE id='legacy'"); err != nil || requirement != "Dokumen lama" {
		t.Fatalf("requirements conversion %v", err)
	}
	if err = db.Get(&standard, "SELECT standar_pelayanan->>'biaya' FROM layanan WHERE id='legacy'"); err != nil || standard != "GRATIS" {
		t.Fatalf("standard conversion %v", err)
	}
	out, err := (Repository{DB: db}).Find(context.Background(), "legacy")
	if err != nil || len(out.Layanan) != 1 || out.Layanan[0].Nama != "Nama Snapshot" {
		t.Fatalf("snapshot compatibility %+v %v", out, err)
	}
	if _, err = db.Exec("UPDATE jenis_layanan SET status_verifikasi='approved'"); err != nil {
		t.Fatal(err)
	}
	catalog, err := (Repository{DB: db}).Catalog(context.Background())
	if err != nil || len(catalog) < 1 {
		t.Fatalf("catalog after upgrade %v", err)
	}
}
