package migrations

import (
	"context"
	"fmt"
	"strings"
)

// DownAll drops only known MPP tables, never the schema or unrelated tables.
// The caller must supply a transaction so any dependency error rolls everything back.
func DownAll(ctx context.Context, db Executor, confirmation string) error {
	var name, schema string
	if err := db.QueryRowContext(ctx, "SELECT current_database(),current_schema()").Scan(&name, &schema); err != nil {
		return err
	}
	if confirmation == "" || confirmation != name {
		return fmt.Errorf("reset rejected: CONFIRM must exactly match the database name in DATABASE_URL")
	}
	if schema == "" {
		return fmt.Errorf("no current schema")
	}
	tables := []string{"mpp_schema_migrations", "oss_import_rows", "oss_import_months", "oss_national_holidays", "riwayat_antrean", "antrean", "urutan_antrean_harian", "user_sessions", "auth_captcha", "auth_sessions", "auth_login_limit", "absensi", "penugasan_operator", "penugasan_mingguan", "shift", "shift_hari", "loket", "gerai", "gerai_legacy", "pengajuan_katalog", "pegawai", "role", "standar_pelayanan", "pendaftaran_jenis", "pendaftaran", "user", "hari_libur", "layanan", "jadwal_jenis_layanan", "jenis_layanan", "ipp", "instansi_perangkat_daerah"}
	names := make([]string, 0, len(tables))
	for _, table := range tables {
		names = append(names, quote(schema)+"."+quote(table))
	}
	// No CASCADE: unknown dependencies must fail instead of silently deleting other objects.
	_, err := db.ExecContext(ctx, "DROP TABLE IF EXISTS "+strings.Join(names, ","))
	return err
}
func quote(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
