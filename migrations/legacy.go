package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type Executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Apply executes a migration through the caller's database/transaction handle.
// The conditional legacy bridge uses metadata queries instead of PL/pgSQL.
func Apply(ctx context.Context, db Executor, name string) error {
	b, err := Files.ReadFile(name)
	if err != nil {
		return err
	}
	if name == "008_identity_workforce.sql" {
		var consolidated bool
		if err := db.QueryRowContext(ctx, "SELECT to_regclass('gerai_legacy') IS NOT NULL").Scan(&consolidated); err != nil {
			return err
		}
		if consolidated {
			start := strings.Index(string(b), "CREATE TABLE IF NOT EXISTS gerai (")
			end := strings.Index(string(b), "CREATE TABLE IF NOT EXISTS loket (")
			if start >= 0 && end > start {
				b = []byte(string(b[:start]) + string(b[end:]))
			}
		}
	}
	if name == "011_merge_gerai_into_ipp.sql" {
		var archived bool
		if err := db.QueryRowContext(ctx, "SELECT to_regclass('gerai_legacy') IS NOT NULL").Scan(&archived); err != nil {
			return err
		}
		if !archived {
			if _, err := db.ExecContext(ctx, "ALTER TABLE gerai RENAME TO gerai_legacy"); err != nil {
				return err
			}
		}
	}
	if name != "005_upgrade_legacy_catalog.sql" {
		_, err = db.ExecContext(ctx, string(b))
		if err == nil && name == "009_employee_pii.sql" {
			return protectEmployees(ctx, db)
		}
		return err
	}
	sections := map[string]string{}
	for _, part := range strings.Split(string(b), "-- step: ")[1:] {
		header, body, ok := strings.Cut(part, "\n")
		if !ok {
			return fmt.Errorf("invalid legacy migration section")
		}
		sections[strings.TrimSpace(header)] = body
	}
	hasTable := func(table string) (bool, error) {
		var yes bool
		err := db.QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&yes)
		return yes, err
	}
	hasColumn := func(table, column, typ string) (bool, error) {
		var yes bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name=$1 AND column_name=$2 AND ($3='' OR data_type=$3))`, table, column, typ).Scan(&yes)
		return yes, err
	}
	steps := []struct {
		name      string
		condition func() (bool, error)
	}{
		{"copy-ipp", func() (bool, error) { return hasTable("ipp") }},
		{"rename-jenis", func() (bool, error) { return hasColumn("jenis_layanan", "ipp_id", "") }},
		{"rename-layanan", func() (bool, error) { return hasColumn("layanan", "nama", "") }},
		{"rename-estimasi", func() (bool, error) { return hasColumn("layanan", "estimasi_durat", "") }},
		{"add-fields", func() (bool, error) { return true, nil }},
		{"convert-persyaratan", func() (bool, error) { return hasColumn("layanan", "persyaratan", "text") }},
		{"ensure-defaults", func() (bool, error) { return true, nil }},
		{"copy-standard", func() (bool, error) { return hasTable("standar_pelayanan") }},
		{"convert-hari", func() (bool, error) { return hasColumn("jadwal_jenis_layanan", "hari", "smallint") }},
	}
	for _, step := range steps {
		run, err := step.condition()
		if err != nil {
			return err
		}
		if run {
			script, ok := sections[step.name]
			if !ok {
				return fmt.Errorf("missing legacy step %s", step.name)
			}
			if _, err = db.ExecContext(ctx, script); err != nil {
				return fmt.Errorf("%s: %w", step.name, err)
			}
		}
	}
	return nil
}
