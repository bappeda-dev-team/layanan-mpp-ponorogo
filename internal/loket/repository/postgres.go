package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/loket/entity"
	"mpp-be-consent/internal/platform/dbaccess"
	"mpp-be-consent/pkg/apperror"
)

type Repository struct{ DB *sqlx.DB }

func (r Repository) CreateLoket(ctx context.Context, key string, v entity.LoketInput) (entity.Loket, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return entity.Loket{}, err
	}
	out := entity.Loket{ID: key, KodeIPP: *p.KodeIPP, Nomor: v.Nomor}
	err = r.DB.QueryRowContext(ctx, `
		WITH created AS (
			INSERT INTO loket(id,kode_ipp,kode_gerai,nomor_loket)
			SELECT $1,i.kode_ipp,i.kode_gerai,$3
			FROM instansi_perangkat_daerah i
			WHERE i.kode_ipp=$2 AND NULLIF(btrim(i.kode_gerai),'') IS NOT NULL
			RETURNING kode_ipp,kode_gerai
		)
		SELECT i.ipp,c.kode_gerai
		FROM created c JOIN instansi_perangkat_daerah i ON i.kode_ipp=c.kode_ipp
	`, key, *p.KodeIPP, v.Nomor).Scan(&out.NamaIPP, &out.KodeGerai)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Loket{}, apperror.Conflict("Kode gerai IPP belum diatur")
	}
	return out, dbaccess.MapError(err)
}
func (r Repository) ListLokets(ctx context.Context, date string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(to_jsonb(x)),'[]'::jsonb) FROM (SELECT l.id AS loket_id,i.ipp AS nama_ipp,l.kode_gerai,l.nomor_loket FROM loket l JOIN instansi_perangkat_daerah i ON i.kode_ipp=l.kode_ipp WHERE l.kode_ipp=$1 ORDER BY l.nomor_loket,l.id LIMIT 200) x`, *p.KodeIPP)

	return out, err
}
