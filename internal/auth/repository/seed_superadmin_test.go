package repository

import (
	"context"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/security/password"
	"mpp-be-consent/internal/testsupport"
	"testing"
)

func TestSeedSuperAdminOnly(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	for i := 0; i < 2; i++ {
		tx, err := db.BeginTxx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err = SeedSuperAdmin(context.Background(), tx, "super@adminpng.com", "test123", password.Hasher{Cost: 4}); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.Get(&count, "SELECT count(*) FROM pegawai"); err != nil || count != 1 {
		t.Fatal("unexpected account count")
	}
	p, _ := pii.Load()
	var role, hash string
	if err := db.QueryRow("SELECT role,password_hash FROM pegawai WHERE email=$1", p.Hash("email", "super@adminpng.com")).Scan(&role, &hash); err != nil || role != "super_admin" || !(password.Hasher{}).Verify(hash, "test123") {
		t.Fatal("invalid seeded super admin")
	}
}
