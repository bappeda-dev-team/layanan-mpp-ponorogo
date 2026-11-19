package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
func (r Repository) Cancel(ctx context.Context, hash string) (entity.Registration, error) {
	var out entity.Registration
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var raw []byte
	var key, status string
	err = tx.QueryRowContext(ctx, "SELECT id,status,snapshot FROM pendaftaran WHERE token_hash=$1 FOR UPDATE", hash).Scan(&key, &status, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, service.ErrNotFound
	}
	if err != nil {
		return out, err
	}
	if status != "canceled" {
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
