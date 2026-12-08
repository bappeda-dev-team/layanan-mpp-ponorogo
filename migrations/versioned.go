package migrations

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/jmoiron/sqlx"
)

// Lock serializes migration, seed and reset operations for the current schema.
func Lock(ctx context.Context, tx *sqlx.Tx) error {
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('mpp_schema_migrations'), hashtext(current_schema()))")
	return err
}

// ApplyPending records changes in the same transaction as the schema updates.
// The caller must acquire Lock before calling it.
func ApplyPending(ctx context.Context, tx *sqlx.Tx, baseline string) error {
	names, err := Names(false)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS mpp_schema_migrations (
		name text PRIMARY KEY,
		checksum bytea NOT NULL,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`)
	if err != nil {
		return err
	}
	var history []struct {
		Name     string
		Checksum []byte
	}
	if err := tx.SelectContext(ctx, &history, "SELECT name,checksum FROM mpp_schema_migrations ORDER BY name"); err != nil {
		return err
	}
	for i, entry := range history {
		if i >= len(names) || entry.Name != names[i] {
			return fmt.Errorf("unexpected migration in history: %s", entry.Name)
		}
	}
	baselineIndex := -1
	if len(history) == 0 {
		var legacy bool
		err = tx.GetContext(ctx, &legacy, `SELECT EXISTS (
			SELECT FROM pg_tables WHERE schemaname=current_schema()
			AND tablename IN ('ipp','instansi_perangkat_daerah','pegawai','jenis_layanan','pendaftaran','user')
		)`)
		if err != nil {
			return err
		}
		if legacy {
			baselineIndex = slices.Index(names, baseline)
			if baselineIndex < 0 {
				return fmt.Errorf("existing MPP schema without migration history: set DB_MIGRATION_BASELINE to the verified last applied SQL filename")
			}
		}
	}

	for i, name := range names {
		body, err := Files.ReadFile(name)
		if err != nil {
			return err
		}
		checksum := sha256.Sum256(body)
		if i < len(history) {
			if !slices.Equal(checksum[:], history[i].Checksum) {
				return fmt.Errorf("migration checksum mismatch: %s", name)
			}
			continue
		}
		if i > baselineIndex {
			if err := Apply(ctx, tx, name); err != nil {
				return fmt.Errorf("migration %s: %w", name, err)
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO mpp_schema_migrations(name,checksum) VALUES($1,$2)", name, checksum[:]); err != nil {
			return err
		}
	}
	return nil
}
