package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/pkg/apperror"
	"time"
)

const packageQuery = `SELECT jsonb_build_object('jenis',jsonb_build_object('id',j.id,'kode_ipp',j.kode_ipp,'kode_gerai',j.kode_gerai,'jenis_layanan',j.jenis_layanan,'kuota',j.kuota,'status_verifikasi',j.status_verifikasi,'revision',j.revision,'catatan',j.catatan),'jadwal',(SELECT COALESCE(jsonb_agg(jsonb_build_object('hari',d.hari,'jam_buka',to_char(d.jam_buka,'HH24:MI'),'jam_tutup',to_char(d.jam_tutup,'HH24:MI')) ORDER BY d.hari),'[]'::jsonb) FROM jadwal_jenis_layanan d WHERE d.jenis_id=j.id),'layanan',(SELECT COALESCE(jsonb_agg(to_jsonb(l)-'deleted_at' ORDER BY l.id),'[]'::jsonb) FROM layanan l WHERE l.jenis_id=j.id AND l.deleted_at IS NULL)) FROM jenis_layanan j WHERE j.id=$1`

func snapshot(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, key string) (json.RawMessage, error) {
	var b json.RawMessage
	err := db.QueryRowContext(ctx, packageQuery, key).Scan(&b)
	return b, err
}
func (r Repository) Manage(ctx context.Context) (json.RawMessage, error) {
	manage, scope := id.Manager(ctx)
	if !manage {
		return nil, apperror.Forbidden("Hanya pengelola katalog")
	}
	types, err := r.Types(ctx, scope)
	if err != nil {
		return nil, err
	}
	items := []json.RawMessage{}
	for _, v := range types {
		b, err := snapshot(ctx, r.DB, v.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return json.Marshal(items)
}
func (r Repository) Submissions(ctx context.Context) (json.RawMessage, error) {
	manage, scope := id.Manager(ctx)
	if !manage {
		return nil, apperror.Forbidden("Hanya pengelola katalog")
	}
	var out json.RawMessage
	err := r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(to_jsonb(x)),'[]'::jsonb) FROM (SELECT p.* FROM pengajuan_katalog p JOIN jenis_layanan j ON j.id=p.jenis_id WHERE ($1='' OR j.kode_ipp=$1) ORDER BY p.submitted_at DESC,p.id LIMIT 200) x`, scope)
	return out, err
}
func (r Repository) Submit(ctx context.Context, key, submission string, now time.Time) (json.RawMessage, error) {
	p, err := owner(ctx)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = lockOwnedType(ctx, tx, key); err != nil {
		return nil, err
	}
	var complete bool
	err = tx.GetContext(ctx, &complete, `SELECT EXISTS(SELECT 1 FROM jadwal_jenis_layanan WHERE jenis_id=$1) AND EXISTS(SELECT 1 FROM layanan WHERE jenis_id=$1 AND deleted_at IS NULL AND is_aktif) AND NOT EXISTS(SELECT 1 FROM layanan WHERE jenis_id=$1 AND deleted_at IS NULL AND is_aktif AND (persyaratan='{}'::jsonb OR standar_pelayanan='{}'::jsonb))`, key)
	if err != nil {
		return nil, err
	}
	if !complete {
		return nil, apperror.Conflict("Lengkapi jadwal, layanan aktif, persyaratan dan standar sebelum pengajuan")
	}
	var revision int64
	var state string
	err = tx.QueryRowContext(ctx, "SELECT revision,status_verifikasi FROM jenis_layanan WHERE id=$1", key).Scan(&revision, &state)
	if err != nil {
		return nil, err
	}
	var submitted bool
	err = tx.GetContext(ctx, &submitted, "SELECT EXISTS(SELECT 1 FROM pengajuan_katalog WHERE jenis_id=$1 AND revision=$2)", key, revision)
	if err != nil {
		return nil, err
	}
	if submitted || state == "approved" {
		return nil, apperror.Conflict("Revisi sudah diajukan; ubah data sebelum mengajukan ulang")
	}
	if _, err = tx.ExecContext(ctx, "UPDATE jenis_layanan SET status_verifikasi='pending' WHERE id=$1", key); err != nil {
		return nil, err
	}
	b, err := snapshot(ctx, tx, key)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO pengajuan_katalog(id,jenis_id,revision,status,snapshot,submitted_by,submitted_at) VALUES($1,$2,$3,'pending',$4::jsonb,$5,$6)", submission, key, revision, string(b), p.ID, now)
	if err != nil {
		return nil, catalogError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"id": submission, "jenis_id": key, "revision": revision, "status": "pending", "submitted_at": now})
}
func (r Repository) Review(ctx context.Context, key, decision, note string, now time.Time) (json.RawMessage, error) {
	p, err := id.Require(ctx, id.SuperAdmin)
	if err != nil {
		return nil, err
	}
	if decision != "approved" && decision != "rejected" {
		return nil, apperror.BadRequest("Keputusan tidak valid")
	}
	if decision == "rejected" && note == "" {
		return nil, apperror.BadRequest("Alasan penolakan wajib")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var parent string
	err = tx.GetContext(ctx, &parent, "SELECT jenis_id FROM pengajuan_katalog WHERE id=$1", key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.NotFound("Pengajuan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	var current int64
	err = tx.GetContext(ctx, &current, "SELECT revision FROM jenis_layanan WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", parent)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.Conflict("Jenis sudah dihapus")
	}
	if err != nil {
		return nil, err
	}
	var revision int64
	var state string
	err = tx.QueryRowContext(ctx, "SELECT revision,status FROM pengajuan_katalog WHERE id=$1 FOR UPDATE", key).Scan(&revision, &state)
	if err != nil {
		return nil, err
	}
	if state != "pending" || revision != current {
		return nil, apperror.Conflict("Pengajuan tidak lagi sesuai revisi terbaru")
	}
	_, err = tx.ExecContext(ctx, "UPDATE pengajuan_katalog SET status=$2,reviewed_by=$3,reviewed_at=$4,catatan=NULLIF($5,'') WHERE id=$1", key, decision, p.ID, now, note)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE jenis_layanan SET status_verifikasi=$2 WHERE id=$1", parent, decision); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"id": key, "jenis_id": parent, "status": decision, "catatan": note, "reviewed_by": p.ID, "reviewed_at": now})
}
func (r Repository) CreateService(ctx context.Context, key string, v entity.ServiceInput) (json.RawMessage, error) {
	return r.writeService(ctx, key, v, false)
}
func (r Repository) UpdateService(ctx context.Context, key string, v entity.ServiceInput) (json.RawMessage, error) {
	return r.writeService(ctx, key, v, true)
}
func (r Repository) writeService(ctx context.Context, key string, v entity.ServiceInput, update bool) (json.RawMessage, error) {
	actor, err := owner(ctx)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = lockOwnedType(ctx, tx, v.JenisID); err != nil {
		return nil, err
	}
	if update {
		var parent string
		err = tx.GetContext(ctx, &parent, "SELECT l.jenis_id FROM layanan l JOIN jenis_layanan j ON j.id=l.jenis_id WHERE l.id=$1 AND l.deleted_at IS NULL AND j.deleted_at IS NULL AND j.kode_ipp=$2 FOR UPDATE OF l", key, *actor.KodeIPP)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NotFound("Layanan tidak ditemukan")
		}
		if err != nil {
			return nil, err
		}
		if parent != v.JenisID {
			return nil, apperror.Conflict("Jenis layanan tidak dapat dipindah melalui update")
		}
	}
	if err = touchType(ctx, tx, v.JenisID); err != nil {
		return nil, err
	}
	if update {
		_, err = tx.ExecContext(ctx, "UPDATE layanan SET layanan=$2,deskripsi=$3,estimasi_durasi=$4,persyaratan=$5::jsonb,standar_pelayanan=$6::jsonb,is_aktif=$7 WHERE id=$1", key, v.Nama, v.Deskripsi, v.Estimasi, string(v.Persyaratan), string(v.Standar), *v.Aktif)
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO layanan(id,jenis_id,layanan,deskripsi,estimasi_durasi,persyaratan,standar_pelayanan,is_aktif) VALUES($1,$2,$3,$4,$5,$6::jsonb,$7::jsonb,$8)", key, v.JenisID, v.Nama, v.Deskripsi, v.Estimasi, string(v.Persyaratan), string(v.Standar), *v.Aktif)
	}
	if err != nil {
		return nil, catalogError(err)
	}
	var out json.RawMessage
	err = tx.GetContext(ctx, &out, "SELECT to_jsonb(l)-'deleted_at' FROM layanan l WHERE id=$1", key)
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}
func (r Repository) DeleteService(ctx context.Context, key string) error {
	if _, err := owner(ctx); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var parent string
	err = tx.GetContext(ctx, &parent, "SELECT jenis_id FROM layanan WHERE id=$1 AND deleted_at IS NULL", key)
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Layanan tidak ditemukan")
	}
	if err != nil {
		return err
	}
	if err = lockOwnedType(ctx, tx, parent); err != nil {
		return err
	}
	if err = touchType(ctx, tx, parent); err != nil {
		return err
	}
	result, execErr := tx.ExecContext(ctx, "UPDATE layanan SET deleted_at=now() WHERE id=$1 AND deleted_at IS NULL", key)
	err = execErr
	if err == nil {
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 {
			return apperror.NotFound("Layanan tidak ditemukan")
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r Repository) IPPs(ctx context.Context) ([]entity.IPP, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id,kode_ipp,ipp,logo_img,kode_gerai,singkatan FROM instansi_perangkat_daerah ORDER BY kode_ipp,id")
	out := []entity.IPP{}
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var v entity.IPP
		if err = rows.Scan(&v.ID, &v.Kode, &v.Nama, &v.Logo, &v.KodeGerai, &v.Singkatan); err != nil {
			return out, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r Repository) VerifyType(ctx context.Context, key, state, note string, now time.Time) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	var submission string
	err := r.DB.GetContext(ctx, &submission, `SELECT p.id FROM pengajuan_katalog p JOIN jenis_layanan j ON j.id=p.jenis_id WHERE j.id=$1 AND j.deleted_at IS NULL AND p.status='pending' AND p.revision=j.revision`, key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.Conflict("Tidak ada pengajuan aktif untuk jenis layanan ini; Admin IPP harus submit terlebih dahulu")
	}
	if err != nil {
		return nil, err
	}
	// Review re-locks parent and submission and checks revision; edits cannot publish a stale package.
	if _, err = r.Review(ctx, submission, state, note, now); err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"id": key, "status_verifikasi": state, "catatan": note})
}

func (r Repository) VerificationList(ctx context.Context, code, status string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT j.kode_ipp, i.ipp, COALESCE(p.snapshot->'jenis'->>'jenis_layanan', j.jenis_layanan),
		       COALESCE((p.snapshot->'jenis'->>'kuota')::integer, j.kuota), j.revision, j.id,
		       p.submitted_at, j.status_verifikasi
		FROM jenis_layanan j
		JOIN instansi_perangkat_daerah i ON i.kode_ipp = j.kode_ipp
		LEFT JOIN pengajuan_katalog p ON p.jenis_id = j.id AND p.revision = j.revision AND p.status = $2
		WHERE j.status_verifikasi = $2 AND j.deleted_at IS NULL
		  AND ($1 = '' OR j.kode_ipp = $1)
		  AND ($2 <> 'pending' OR p.id IS NOT NULL)
		ORDER BY p.submitted_at NULLS LAST, p.id, j.id`, code, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []entity.VerificationSummary{}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	for rows.Next() {
		var v entity.VerificationSummary
		if err = rows.Scan(&v.KodeIPP, &v.NamaIPP, &v.JenisLayanan, &v.KuotaHarian, &v.Revision, &v.JenisLayananID, &v.SubmittedAt, &v.Status); err != nil {
			return nil, err
		}
		if v.SubmittedAt != nil {
			local := v.SubmittedAt.In(loc)
			v.SubmittedAt = &local
		}
		out = append(out, v)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return json.Marshal(out)
}
