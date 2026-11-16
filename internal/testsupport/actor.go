package testsupport

import (
	"context"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/pii"
	opaque "mpp-be-consent/internal/platform/security/token"
	"testing"
)

const Password = "TestPassword123!"

func Actor(t *testing.T, db *sqlx.DB, role id.Role, code string) id.Principal {
	t.Helper()
	key, err := opaque.Generate()
	if err != nil {
		t.Fatal(err)
	}
	var scope *string
	if role != id.SuperAdmin {
		scope = &code
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(Password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	email := "test." + key + "@mpp.local"
	protector, err := pii.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO pegawai(id,kode_ipp,role,nama,email,password_hash) VALUES($1,$2,$3,'Test Actor',$4,$5)", key, scope, role, protector.Hash("email", email), string(hash)); err != nil {
		t.Fatal(err)
	}
	return id.Principal{ID: key, Nama: "Test Actor", Email: email, Role: role, KodeIPP: scope}
}
func AsAdmin(ctx context.Context, code string) context.Context {
	return id.WithPrincipal(ctx, id.Principal{ID: "fixture-admin", Role: id.AdminIPP, KodeIPP: &code})
}
func AsSuper(ctx context.Context) context.Context {
	return id.WithPrincipal(ctx, id.Principal{ID: "fixture-super", Role: id.SuperAdmin})
}
