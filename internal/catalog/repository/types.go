package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	quota "mpp-be-consent/internal/jadwal/repository"
	"mpp-be-consent/pkg/apperror"
	"time"
)

const typeQuery = `SELECT j.id,j.kode_ipp,j.kode_gerai,j.jenis_layanan,j.kuota,j.status,j.status_verifikasi,j.catatan,i.ipp,
 (SELECT COALESCE(jsonb_agg(jsonb_build_object('hari',d.hari,'jam_buka',to_char(d.jam_buka,'HH24:MI'),'jam_tutup',to_char(d.jam_tutup,'HH24:MI')) ORDER BY CASE d.hari WHEN 'Senin' THEN 1 WHEN 'Selasa' THEN 2 WHEN 'Rabu' THEN 3 WHEN 'Kamis' THEN 4 WHEN 'Jumat' THEN 5 WHEN 'Sabtu' THEN 6 ELSE 7 END),'[]'::jsonb) FROM jadwal_jenis_layanan d WHERE d.jenis_id=j.id) FROM jenis_layanan j JOIN instansi_perangkat_daerah i ON i.kode_ipp=j.kode_ipp WHERE j.deleted_at IS NULL`

func scanType(row interface{ Scan(...any) error }) (entity.ServiceType, error) {
	var v entity.ServiceType
	var b []byte
	err := row.Scan(&v.ID, &v.KodeIPP, &v.KodeGerai, &v.Nama, &v.Kuota, &v.Status, &v.StatusVerifikasi, &v.Catatan, &v.NamaIPP, &b)
	if err == nil {
		err = json.Unmarshal(b, &v.Jadwal)
	}
	return v, err
}
func (r Repository) Types(ctx context.Context, kode string) ([]entity.ServiceType, error) {
	out := []entity.ServiceType{}
	manage, scope := id.Manager(ctx)
	rows, err := r.DB.QueryContext(ctx, typeQuery+" AND ($1='' OR j.kode_ipp=$1) AND ($2 OR j.status_verifikasi='approved') AND ($3='' OR j.kode_ipp=$3) ORDER BY j.id", kode, manage, scope)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		v, err := scanType(rows)
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r Repository) Type(ctx context.Context, id string) (entity.ServiceType, error) {
	manage, scope := idctx(ctx)
	v, err := scanType(r.DB.QueryRowContext(ctx, typeQuery+" AND j.id=$1 AND ($2 OR j.status_verifikasi='approved') AND ($3='' OR j.kode_ipp=$3)", id, manage, scope))
	if errors.Is(err, sql.ErrNoRows) {
		err = apperror.NotFound("Jenis layanan tidak ditemukan")
	}
	return v, err
}
func catalogError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23503":
			return apperror.BadRequest("kode_ipp tidak ditemukan atau data masih direferensikan")
		case "23505":
			if pg.ConstraintName == "jenis_layanan_ipp_nama_unique" {
				return apperror.Conflict("Nama jenis layanan sudah digunakan pada IPP ini")
			}
			return apperror.Conflict("Jenis layanan sudah terdaftar")
		}
	}
	return err
}
func writeSchedules(ctx context.Context, tx *sqlx.Tx, id string, items []entity.Schedule) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM jadwal_jenis_layanan WHERE jenis_id=$1", id); err != nil {
		return err
	}
	for _, v := range items {
		if _, err := tx.ExecContext(ctx, "INSERT INTO jadwal_jenis_layanan(jenis_id,hari,jam_buka,jam_tutup) VALUES($1,$2,$3::time,$4::time)", id, v.Hari, v.JamBuka, v.JamTutup); err != nil {
			return err
		}
	}
	return nil
}
func (r Repository) CreateType(ctx context.Context, v entity.ServiceType) error {
	return r.writeType(ctx, v, false)
}
func (r Repository) UpdateType(ctx context.Context, id string, v entity.ServiceType) error {
	v.ID = id
	return r.writeType(ctx, v, true)
}
func (r Repository) writeType(ctx context.Context, v entity.ServiceType, update bool) error {
	p, err := owner(ctx)
	if err != nil {
		return err
	}
	if v.KodeIPP != *p.KodeIPP {
		return apperror.Forbidden("Tidak boleh mengubah IPP lain")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var lockedIPP string
	if err = tx.GetContext(ctx, &lockedIPP, "SELECT kode_ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1 FOR UPDATE", v.KodeIPP); err != nil {
		return catalogError(err)
	}
	var duplicate bool
	if err = tx.GetContext(ctx, &duplicate, `SELECT EXISTS(SELECT 1 FROM jenis_layanan WHERE kode_ipp=$1 AND lower(btrim(jenis_layanan))=lower(btrim($2)) AND id<>$3 AND deleted_at IS NULL)`, v.KodeIPP, v.Nama, v.ID); err != nil {
		return err
	}
	if duplicate {
		return apperror.Conflict("Nama jenis layanan sudah digunakan pada IPP ini")
	}
	var validGerai bool
	if err = tx.GetContext(ctx, &validGerai, "SELECT EXISTS(SELECT 1 FROM instansi_perangkat_daerah WHERE kode_ipp=$1 AND kode_gerai=$2)", v.KodeIPP, v.KodeGerai); err != nil {
		return err
	}
	if !validGerai {
		return apperror.BadRequest("Gerai tidak ditemukan pada IPP Anda")
	}
	if update {
		if err = lockOwnedType(ctx, tx, v.ID); err != nil {
			return err
		}
		// Moving a populated type would silently move its services to another IPP.
		var old string
		if err = tx.GetContext(ctx, &old, "SELECT kode_ipp FROM jenis_layanan WHERE id=$1", v.ID); err != nil {
			return err
		}
		if old != v.KodeIPP {
			var used bool
			if err = tx.GetContext(ctx, &used, "SELECT EXISTS(SELECT 1 FROM layanan WHERE jenis_id=$1)", v.ID); err != nil {
				return err
			}
			if used {
				return apperror.Conflict("kode_ipp tidak dapat diubah selama jenis memiliki layanan")
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE jenis_layanan SET kode_ipp=$2,kode_gerai=$3,jenis_layanan=$4,kuota=$5,status=$6,catatan=$7 WHERE id=$1", v.ID, v.KodeIPP, v.KodeGerai, v.Nama, v.Kuota, v.Status, v.Catatan)
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO jenis_layanan(id,kode_ipp,kode_gerai,jenis_layanan,kuota,status,catatan) VALUES($1,$2,$3,$4,$5,$6,$7)", v.ID, v.KodeIPP, v.KodeGerai, v.Nama, v.Kuota, v.Status, v.Catatan)
	}
	if err != nil {
		return catalogError(err)
	}
	if err = touchType(ctx, tx, v.ID); err != nil {
		return err
	}
	if err = writeSchedules(ctx, tx, v.ID, v.Jadwal); err != nil {
		return err
	}
	return tx.Commit()
}
func (r Repository) DeleteType(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockOwnedType(ctx, tx, key); err != nil {
		return err
	}
	if err = touchType(ctx, tx, key); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE jenis_layanan SET deleted_at=now(),status='nonaktif' WHERE id=$1", key); err != nil {
		return err
	}
	return tx.Commit()
}

// GeraiForIPP returns the master gerai, never a caller-controlled association.
func (r Repository) GeraiForIPP(ctx context.Context, code string) (string, error) {
	var gerai sql.NullString
	err := r.DB.GetContext(ctx, &gerai, "SELECT kode_gerai FROM instansi_perangkat_daerah WHERE kode_ipp=$1", code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", apperror.BadRequest("IPP akun tidak ditemukan")
	}
	if err != nil {
		return "", err
	}
	if !gerai.Valid || gerai.String == "" {
		return "", apperror.Conflict("Kode gerai pada master IPP belum diatur")
	}
	return gerai.String, nil
}

func (r Repository) CreateIPP(ctx context.Context, ipp entity.IPP) error {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return err
	}
	_, err := r.DB.ExecContext(ctx, `INSERT INTO instansi_perangkat_daerah(id,kode_ipp,ipp,kode_gerai,logo_img,singkatan) VALUES($1,$2,$3,$4,$5,$6)`, ipp.ID, ipp.Kode, ipp.Nama, ipp.KodeGerai, ipp.Logo, ipp.Singkatan)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return apperror.Conflict("Kode IPP atau kode gerai sudah digunakan")
	}
	return err
}

func (r Repository) UsedQuota(ctx context.Context, kode, tanggal string) (map[string]int, error) {
	return quota.UsedQuota(ctx, r.DB, kode, tanggal)
}
