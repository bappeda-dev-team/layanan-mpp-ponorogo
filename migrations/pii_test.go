package migrations_test

import (
	"context"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/migrations"
	"strings"
	"testing"
)

func TestEmployeePrivacyMigration(t *testing.T) {
	db := testsupport.Database(t)
	names, _ := migrations.Names(false)
	for _, n := range names {
		if n == "009_employee_pii.sql" {
			continue
		}
		if err := migrations.Apply(context.Background(), db, n); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO pegawai(id,role,nama,email,nip,password_hash) VALUES('old','super_admin','Old','old@example.com','123456','test')`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		tx, err := db.BeginTxx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = migrations.Apply(context.Background(), tx, "009_employee_pii.sql"); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	var email, nip, hash string
	if err := db.QueryRow(`SELECT email,nip,nip_hash FROM pegawai WHERE id='old'`).Scan(&email, &nip, &hash); err != nil {
		t.Fatal(err)
	}
	p, _ := pii.Load()
	if email != p.Hash("email", "old@example.com") || hash != p.Hash("nip", "123456") || !strings.HasPrefix(nip, "enc1:") {
		t.Fatal("plaintext persisted")
	}
	if plain, err := p.Decrypt("old", nip); err != nil || plain != "123456" {
		t.Fatal("migration lost NIP")
	}
}
