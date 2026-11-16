package migrations_test

import (
	"context"
	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/migrations"
	"testing"
)

func TestDownAllConfirmationAndIsolation(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	ctx := context.Background()
	var name string
	if err := db.Get(&name, "SELECT current_database()"); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = migrations.DownAll(ctx, tx, ""); err == nil {
		t.Fatal("empty confirmation accepted")
	}
	tx.Rollback()
	if _, err = db.Exec("CREATE TABLE unrelated_fixture(id integer)"); err != nil {
		t.Fatal(err)
	}
	tx, err = db.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = migrations.DownAll(ctx, tx, name); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var exists bool
	if err = db.Get(&exists, "SELECT to_regclass(current_schema()||'.jenis_layanan') IS NOT NULL"); err != nil || exists {
		t.Fatal("application table still exists")
	}
	if err = db.Get(&exists, "SELECT to_regclass(current_schema()||'.unrelated_fixture') IS NOT NULL"); err != nil || !exists {
		t.Fatal("unrelated table removed")
	}
	testsupport.Apply(t, db)
	if _, err = db.Exec("CREATE TABLE dependent_fixture(kind text REFERENCES jenis_layanan(id))"); err != nil {
		t.Fatal(err)
	}
	tx, err = db.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = migrations.DownAll(ctx, tx, name); err == nil {
		tx.Rollback()
		t.Fatal("external dependency silently removed")
	}
	tx.Rollback()
	if err = db.Get(&exists, "SELECT to_regclass(current_schema()||'.jenis_layanan') IS NOT NULL"); err != nil || !exists {
		t.Fatal("failed drop was not rolled back")
	}
}
