// Package testsupport provides isolated PostgreSQL schemas for integration tests.
package testsupport

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/migrations"
	"os"
	"testing"
	"time"
)

func Database(t *testing.T) *sqlx.DB {
	t.Helper()
	t.Setenv("PII_MASTER_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	root, err := sqlx.ConnectContext(ctx, "pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("mpp_test_%d", time.Now().UnixNano())
	if _, err = root.ExecContext(ctx, fmt.Sprintf("CREATE SCHEMA %q", schema)); err != nil {
		root.Close()
		t.Fatal(err)
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.RuntimeParams["search_path"] = schema
	db := sqlx.NewDb(stdlib.OpenDB(*cfg), "pgx")
	db.SetMaxOpenConns(5)
	t.Cleanup(func() {
		db.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := root.ExecContext(ctx, fmt.Sprintf("DROP SCHEMA %q CASCADE", schema))
		if err != nil {
			t.Error(err)
		}
		root.Close()
	})
	return db
}
func Apply(t *testing.T, db *sqlx.DB) {
	t.Helper()
	for _, seed := range []bool{false, true} {
		names, err := migrations.Names(seed)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err = migrations.Apply(ctx, db, name)
			cancel()
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	}
}
