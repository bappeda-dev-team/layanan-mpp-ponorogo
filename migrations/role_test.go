package migrations_test

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/migrations"
	"testing"
)

func TestRoleHasManyPegawai(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	first := testsupport.Actor(t, db, id.Operator, "2.12.01")
	testsupport.Actor(t, db, id.Operator, "2.12.01")
	var count int
	if err := db.Get(&count, `SELECT count(*) FROM pegawai p JOIN role r ON p.role=r.kode WHERE r.kode='operator'`); err != nil || count != 2 {
		t.Fatalf("role relation: %d %v", count, err)
	}
	_, err := db.Exec(`DELETE FROM role WHERE kode='operator'`)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23503" {
		t.Fatalf("referenced role deletion allowed: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := migrations.Apply(context.Background(), db, "010_create_role_table.sql"); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Get(&count, `SELECT count(*) FROM role`); err != nil || count != 3 {
		t.Fatal("role seed not idempotent")
	}
	var role string
	if err := db.Get(&role, `SELECT role FROM pegawai WHERE id=$1`, first.ID); err != nil || role != "operator" {
		t.Fatal("existing role changed")
	}
}
