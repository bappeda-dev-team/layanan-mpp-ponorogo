package repository

import (
	"context"
	"strings"
	"testing"

	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/internal/user/entity"
)

func TestUserNIKEncryptedAtRest(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	repo := Repository{DB: db}
	ctx := context.Background()
	nik := "0012345678901234"
	input := entity.RegisterInput{
		Nama: "User Uji", Alamat: "Alamat Uji", Email: "nik@example.com",
		JenisKelamin: "L", TempatLahir: "Ponorogo", TanggalLahir: "1990-01-01",
		NomorTelepon: "081234567890", NIK: &nik,
	}
	if _, err := repo.Create(ctx, "nik-user", input, "test-hash"); err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := db.Get(&stored, `SELECT nik FROM "user" WHERE user_id='nik-user'`); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored, "enc1:") || stored == nik {
		t.Fatal("expected ciphertext in the NIK column")
	}
	profile, err := repo.Profile(ctx, "nik-user")
	if err != nil || profile.NIK == nil || *profile.NIK != nik {
		t.Fatalf("profile did not recover the NIK: %v", err)
	}

	input.Email, input.NIK = "no-nik@example.com", nil
	profile, err = repo.Create(ctx, "no-nik-user", input, "test-hash")
	if err != nil || profile.NIK != nil {
		t.Fatalf("missing NIK should remain null: %v", err)
	}
}
