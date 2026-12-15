package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
)

func owner(ctx context.Context) (id.Principal, error) {
	p, err := id.Require(ctx, id.AdminIPP)
	if err == nil && p.KodeIPP == nil {
		err = apperror.Forbidden("Scope IPP tidak valid")
	}
	return p, err
}
func lockOwnedType(ctx context.Context, tx *sqlx.Tx, key string) error {
	p, err := owner(ctx)
	if err != nil {
		return err
	}
	var locked string
	err = tx.GetContext(ctx, &locked, "SELECT id FROM jenis_layanan WHERE id=$1 AND kode_ipp=$2 AND deleted_at IS NULL FOR UPDATE", key, *p.KodeIPP)
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Jenis layanan tidak ditemukan pada IPP Anda")
	}
	return err
}
func touchType(ctx context.Context, tx *sqlx.Tx, key string) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE jenis_layanan j SET revision=revision+1,status_verifikasi='draft'
		WHERE j.id=$1 AND NOT EXISTS (
			SELECT 1 FROM pengajuan_katalog p
			WHERE p.jenis_id=j.id AND p.revision=j.revision AND p.status='pending'
		)
	`, key)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return apperror.Conflict("Layanan ini sudah diajukan, tunggu verifikasi dari Super Admin")
	}
	return nil
}
func (r Repository) readable(ctx context.Context, key string) error {
	manage, scope := id.Manager(ctx)
	var exists bool
	err := r.DB.GetContext(ctx, &exists, "SELECT EXISTS(SELECT 1 FROM jenis_layanan WHERE id=$1 AND deleted_at IS NULL AND ($2 OR status_verifikasi='approved') AND ($3='' OR kode_ipp=$3))", key, manage, scope)
	if err != nil {
		return err
	}
	if !exists {
		return apperror.NotFound("Jenis layanan tidak ditemukan")
	}
	return nil
}
func idctx(ctx context.Context) (bool, string) { return id.Manager(ctx) }
