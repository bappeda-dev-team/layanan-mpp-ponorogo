package repository

import (
	"context"
	"encoding/json"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/loket/entity"
	"mpp-be-consent/internal/platform/dbaccess"
)

type Repository struct{ DB *sqlx.DB }

func (r Repository) CreateLoket(ctx context.Context, key string, v entity.LoketInput) (entity.Loket, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return entity.Loket{}, err
	}
	var namaIPP string
	if err := r.DB.GetContext(ctx, &namaIPP, "SELECT ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1", *p.KodeIPP); err != nil {
		return entity.Loket{}, err
	}
	_, err = r.DB.ExecContext(ctx, "INSERT INTO loket(id,kode_ipp,kode_gerai,nomor_loket) VALUES($1,$2,$3,$4)", key, *p.KodeIPP, v.KodeGerai, v.Nomor)
	return entity.Loket{NamaIPP: namaIPP, ID: key, KodeIPP: *p.KodeIPP, KodeGerai: v.KodeGerai, Nomor: v.Nomor}, dbaccess.MapError(err)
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
