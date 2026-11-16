package repository

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/harilibur/entity"
	"mpp-be-consent/pkg/apperror"
)

type Repository struct{ DB *sqlx.DB }

// Global and IPP holidays take the same ordered master locks as registration.
func lockIPPs(ctx context.Context, tx *sqlx.Tx) error {
	rows, err := tx.QueryxContext(ctx, "SELECT kode_ipp FROM instansi_perangkat_daerah ORDER BY kode_ipp FOR UPDATE")
	if err != nil {
		return err
	}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
	}
	err = rows.Err()
	rows.Close()
	return err
}
func mapError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return apperror.Conflict("Hari libur pada tanggal dan IPP ini sudah ada")
		case "23503":
			return apperror.BadRequest("IPP tidak ditemukan")
		}
	}
	return err
}
func (r Repository) List(ctx context.Context, code, date string) ([]entity.HariLibur, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	out := []entity.HariLibur{}
	rows, err := r.DB.QueryxContext(ctx, `SELECT id,to_char(tanggal,'YYYY-MM-DD'),kode_ipp,keterangan FROM hari_libur WHERE deleted_at IS NULL AND ($1='' OR kode_ipp IS NULL OR kode_ipp=$1) AND ($2='' OR tanggal=NULLIF($2,'')::date) ORDER BY tanggal,kode_ipp NULLS FIRST,id`, code, date)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var h entity.HariLibur
		if err = rows.Scan(&h.ID, &h.Tanggal, &h.KodeIPP, &h.Keterangan); err != nil {
			return out, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
func (r Repository) Save(ctx context.Context, key string, v entity.Input, update bool) (entity.HariLibur, error) {
	var out entity.HariLibur
	actor, err := id.Require(ctx, id.SuperAdmin)
	if err != nil {
		return out, err
	}
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if err = lockIPPs(ctx, tx); err != nil {
		return out, err
	}
	if update {
		result, e := tx.ExecContext(ctx, "UPDATE hari_libur SET tanggal=$2::date,kode_ipp=$3,keterangan=$4 WHERE id=$1 AND deleted_at IS NULL", key, v.Tanggal, v.KodeIPP, v.Keterangan)
		if e != nil {
			return out, mapError(e)
		}
		n, e := result.RowsAffected()
		if e != nil {
			return out, e
		}
		if n == 0 {
			return out, apperror.NotFound("Hari libur tidak ditemukan")
		}
	} else {
		if _, err = tx.ExecContext(ctx, "INSERT INTO hari_libur(id,tanggal,kode_ipp,keterangan,created_by) VALUES($1,$2::date,$3,$4,$5)", key, v.Tanggal, v.KodeIPP, v.Keterangan, actor.ID); err != nil {
			return out, mapError(err)
		}
	}
	out = entity.HariLibur{ID: key, Tanggal: v.Tanggal, KodeIPP: v.KodeIPP, Keterangan: v.Keterangan}
	return out, tx.Commit()
}
func (r Repository) Delete(ctx context.Context, key string) error {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return err
	}
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockIPPs(ctx, tx); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, "UPDATE hari_libur SET deleted_at=now() WHERE id=$1 AND deleted_at IS NULL", key)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return apperror.NotFound("Hari libur tidak ditemukan")
	}
	return tx.Commit()
}
