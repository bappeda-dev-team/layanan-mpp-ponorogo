package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Repository struct{ DB *sqlx.DB }

func (r Repository) exists(ctx context.Context, query, id string) error {
	var ok bool
	if err := r.DB.GetContext(ctx, &ok, query, id); err != nil {
		return err
	}
	if !ok {
		return apperror.NotFound("Data katalog tidak ditemukan")
	}
	return nil
}
func (r Repository) ReplaceSchedules(ctx context.Context, id string, items []entity.Schedule) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockOwnedType(ctx, tx, id); err != nil {
		return err
	}
	if err = touchType(ctx, tx, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM jadwal_jenis_layanan WHERE jenis_id=$1", id); err != nil {
		return err
	}
	for _, v := range items {
		if _, err = tx.ExecContext(ctx, "INSERT INTO jadwal_jenis_layanan VALUES($1,$2,$3::time,$4::time)", id, v.Hari, v.JamBuka, v.JamTutup); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (r Repository) Standard(ctx context.Context, id string) (json.RawMessage, error) {
	var b json.RawMessage
	manage, scope := idctx(ctx)
	err := r.DB.GetContext(ctx, &b, "SELECT l.standar_pelayanan FROM layanan l JOIN jenis_layanan j ON j.id=l.jenis_id WHERE l.id=$1 AND l.deleted_at IS NULL AND j.deleted_at IS NULL AND ($2 OR (j.status_verifikasi='approved' AND l.is_aktif)) AND ($3='' OR j.kode_ipp=$3) AND l.standar_pelayanan<>'{}'::jsonb", id, manage, scope)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.NotFound("Standar pelayanan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}
func (r Repository) SaveStandard(ctx context.Context, id string, v entity.Standard) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var parent string
	err = tx.GetContext(ctx, &parent, "SELECT jenis_id FROM layanan WHERE id=$1 AND deleted_at IS NULL", id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Layanan tidak ditemukan")
	}
	if err != nil {
		return err
	}
	if err = lockOwnedType(ctx, tx, parent); err != nil {
		return err
	}
	var locked string
	if err = tx.GetContext(ctx, &locked, "SELECT id FROM layanan WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", id); errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Layanan tidak ditemukan")
	}
	if err != nil {
		return err
	}
	if err = touchType(ctx, tx, parent); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	requirement, err := json.Marshal(map[string]string{"uraian": v.Persyaratan})
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE layanan SET standar_pelayanan=$2::jsonb,persyaratan=$3::jsonb WHERE id=$1", id, string(b), string(requirement))
	if err != nil {
		return err
	}
	return tx.Commit()
}
