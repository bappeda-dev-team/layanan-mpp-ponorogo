package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	id "mpp-be-consent/internal/auth/entity"
	availability "mpp-be-consent/internal/jadwal/repository"
	"mpp-be-consent/internal/registration/entity"
	"mpp-be-consent/internal/registration/service"
	"mpp-be-consent/pkg/apperror"
	"sort"
	"time"
)

func (r Repository) Save(ctx context.Context, v entity.Stored) error {
	var snapshot entity.Registration
	if err := json.Unmarshal(v.Snapshot, &snapshot); err != nil {
		return err
	}
	if len(v.Selected) == 0 {
		return apperror.BadRequest("Layanan wajib dipilih")
	}
	tx, err := r.DB.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := rejectDuplicateApplicant(ctx, tx, snapshot.Pemohon); err != nil {
		return err
	}
	ipps := map[string]bool{}
	kinds := map[string]entity.Service{}
	services := append([]entity.Service(nil), v.Selected...)
	for _, s := range services {
		ipps[s.KodeIPP] = true
		kinds[s.JenisID] = s
	}
	codes := []string{}
	for code := range ipps {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		var locked string
		if err = tx.GetContext(ctx, &locked, "SELECT kode_ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1 FOR UPDATE", code); err != nil {
			return err
		}
	}
	ids := []string{}
	for key := range kinds {
		ids = append(ids, key)
	}
	sort.Strings(ids)
	for _, key := range ids {
		var code, state string
		var revision int64
		err = tx.QueryRowContext(ctx, "SELECT kode_ipp,status_verifikasi,revision FROM jenis_layanan WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", key).Scan(&code, &state, &revision)
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.Conflict("Jenis layanan tidak lagi tersedia")
		}
		if err != nil {
			return err
		}
		if state != "approved" || revision != kinds[key].Revision || code != kinds[key].KodeIPP {
			return apperror.Conflict("Katalog berubah; pilih ulang layanan")
		}
	}
	sort.Slice(services, func(i, j int) bool { return services[i].ID < services[j].ID })
	for _, s := range services {
		var kind string
		err = tx.GetContext(ctx, &kind, "SELECT jenis_id FROM layanan WHERE id=$1 AND is_aktif AND deleted_at IS NULL FOR SHARE", s.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.Conflict("Layanan tidak lagi tersedia")
		}
		if err != nil {
			return err
		}
		if kind != s.JenisID {
			return apperror.Conflict("Jenis layanan berubah")
		}
	}
	now := v.Now
	if now.IsZero() {
		now = time.Now()
	}
	for _, key := range ids {
		if err = availability.CheckRegistration(ctx, tx, kinds[key].KodeIPP, key, snapshot.Tanggal, now); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO pendaftaran(id,token_hash,snapshot,tanggal_kunjungan,status,user_id,manual_code) VALUES($1,$2,$3::jsonb,$4::date,'booked',$5,$6) ON CONFLICT (manual_code) DO NOTHING", v.ID, v.Hash, string(v.Snapshot), snapshot.Tanggal, v.UserID, snapshot.ManualCode)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return service.ErrManualCodeCollision
	}
	// One registration consumes one slot for each distinct selected jenis layanan.
	for _, key := range ids {
		if _, err = tx.ExecContext(ctx, "INSERT INTO pendaftaran_jenis(pendaftaran_id,jenis_id,tanggal) VALUES($1,$2,$3::date)", v.ID, key, snapshot.Tanggal); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func rejectDuplicateApplicant(ctx context.Context, tx *sqlx.Tx, applicant entity.Applicant) error {
	if applicant.Nama == "" || applicant.Email == "" || applicant.NIK == "" || applicant.NomorTelepon == "" {
		return nil
	}
	args := []any{applicant.Nama, applicant.Email, applicant.NIK, applicant.NomorTelepon}
	// Serialize matching applicants across IPPs before checking for previous registrations.
	if _, err := tx.ExecContext(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended(
			jsonb_build_array('pendaftaran-pemohon'::text, lower(btrim($1)), lower(btrim($2)), $3::text, $4::text)::text,
			0
		))
	`, args...); err != nil {
		return err
	}
	var previousDate string
	err := tx.GetContext(ctx, &previousDate, `
		SELECT COALESCE(to_char(tanggal_kunjungan, 'YYYY-MM-DD'),
			NULLIF(snapshot->>'tanggal_kunjungan', ''),
			to_char(created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD'))
		FROM pendaftaran
		WHERE lower(btrim(snapshot#>>'{pemohon,nama}')) = lower(btrim($1))
		  AND lower(btrim(snapshot#>>'{pemohon,email}')) = lower(btrim($2))
		  AND snapshot#>>'{pemohon,nik}' = $3
		  AND snapshot#>>'{pemohon,nomor_telepon}' = $4
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return apperror.Conflict("Anda sudah melakukan pendaftaran sebelumnya di tanggal " + previousDate)
}

func (r Repository) Cancel(ctx context.Context, code string, actor id.Principal) (entity.Registration, error) {
	var out entity.Registration
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var raw []byte
	var key, status string
	err = tx.QueryRowContext(ctx, `
		SELECT id, status, snapshot
		FROM pendaftaran
		WHERE manual_code = $1 AND (
			$2 = 'super_admin'
			OR ($2 = 'masyarakat' AND user_id = $3)
			OR ($2 IN ('admin_ipp', 'operator') AND $4::text <> ''
				AND snapshot->'layanan' @> jsonb_build_array(jsonb_build_object('kode_ipp', $4::text))
				AND NOT EXISTS (
					SELECT 1 FROM jsonb_array_elements(snapshot->'layanan') AS layanan
					WHERE layanan->>'kode_ipp' IS DISTINCT FROM $4
				))
		)
		FOR UPDATE`, code, actor.Role, actor.ID, actor.KodeIPP).Scan(&key, &status, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, service.ErrNotFound
	}
	if err != nil {
		return out, err
	}
	if status != "canceled" {
		var blocked bool
		err = tx.GetContext(ctx, &blocked, `
            SELECT EXISTS (SELECT 1 FROM antrean WHERE pendaftaran_id=$1 AND status IN ('called','serving','completed'))`, key)
		if err != nil {
			return out, err
		}
		if blocked {
			return out, apperror.Conflict("Pendaftaran sudah dipanggil atau dilayani")
		}
		_, err = tx.ExecContext(ctx, `
            WITH canceled AS (
                UPDATE antrean SET status='canceled' WHERE pendaftaran_id=$1 AND status IN ('check_in','awaiting')
                RETURNING id,loket_id
            )
            INSERT INTO riwayat_antrean(antrean_id,status,waktu,loket_id,pegawai_id)
            SELECT id,'canceled',now(),loket_id,CASE WHEN $2='masyarakat' THEN NULL ELSE $3 END FROM canceled`,
			key, actor.Role, actor.ID)
		if err != nil {
			return out, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE pendaftaran SET status='canceled',snapshot=jsonb_set(snapshot,'{status}','"canceled"'::jsonb) WHERE id=$1`, key)
		if err != nil {
			return out, err
		}
	}
	if err = json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	out.Status = "canceled"
	return out, tx.Commit()
}
