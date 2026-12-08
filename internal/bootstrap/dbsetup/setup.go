package dbsetup

import (
	"context"
	"os"

	"github.com/jmoiron/sqlx"

	authrepo "mpp-be-consent/internal/auth/repository"
	"mpp-be-consent/internal/platform/security/password"
	"mpp-be-consent/migrations"
)

// Run applies database initialization before the HTTP server starts.
func Run(ctx context.Context, db *sqlx.DB) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := migrations.Lock(ctx, tx); err != nil {
		return err
	}
	if err := migrations.ApplyPending(ctx, tx, os.Getenv("DB_MIGRATION_BASELINE")); err != nil {
		return err
	}
	if err := Seed(ctx, tx, false); err != nil {
		return err
	}
	return tx.Commit()
}

// Seed installs catalog data and creates the configured Super Admin.
func Seed(ctx context.Context, tx *sqlx.Tx, requireAdmin bool) error {
	names, err := migrations.Names(true)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := migrations.Apply(ctx, tx, name); err != nil {
			return err
		}
	}
	email := os.Getenv("SEED_SUPERADMIN_EMAIL")
	pass := os.Getenv("SEED_SUPERADMIN_PASSWORD")
	if requireAdmin || email != "" || pass != "" {
		return authrepo.SeedSuperAdmin(ctx, tx, email, pass, password.Hasher{})
	}
	return nil
}
