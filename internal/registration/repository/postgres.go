package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	identity "mpp-be-consent/internal/auth/entity"
	catalogdomain "mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/registration/entity"
	"mpp-be-consent/internal/registration/service"
	"time"
)

type Repository struct{ DB *sqlx.DB }

func (r Repository) Catalog(ctx context.Context) ([]entity.Service, error) {
	out := []entity.Service{}
	manage, scope := identity.Manager(ctx)
	err := r.DB.SelectContext(ctx, &out, `SELECT j.revision,l.id,l.layanan AS nama,l.jenis_id,j.jenis_layanan AS jenis,
 i.id AS ipp_id,j.kode_ipp,i.ipp,i.singkatan,i.logo_img,j.kode_gerai,j.status AS status_jenis,j.catatan,
 l.deskripsi,l.estimasi_durasi,l.is_aktif,l.persyaratan,l.standar_pelayanan,
 (SELECT COALESCE(jsonb_agg(jsonb_build_object('hari',d.hari,'jam_buka',to_char(d.jam_buka,'HH24:MI'),'jam_tutup',to_char(d.jam_tutup,'HH24:MI')) ORDER BY CASE d.hari WHEN 'Senin' THEN 1 WHEN 'Selasa' THEN 2 WHEN 'Rabu' THEN 3 WHEN 'Kamis' THEN 4 WHEN 'Jumat' THEN 5 WHEN 'Sabtu' THEN 6 ELSE 7 END),'[]'::jsonb) FROM jadwal_jenis_layanan d WHERE d.jenis_id=j.id) AS jadwal
 FROM layanan l JOIN jenis_layanan j ON j.id=l.jenis_id JOIN instansi_perangkat_daerah i ON i.kode_ipp=j.kode_ipp WHERE l.deleted_at IS NULL AND j.deleted_at IS NULL AND ($1 OR (l.is_aktif AND j.status_verifikasi='approved')) AND ($2='' OR j.kode_ipp=$2) ORDER BY i.id,j.id,l.id`, manage, scope)
	if err == nil {
		now := time.Now()
		for i := range out {
			var schedule []catalogdomain.Schedule
			if e := json.Unmarshal(out[i].Jadwal, &schedule); e != nil {
				return nil, e
			}
			out[i].StatusJenis = catalogdomain.ScheduleStatus(schedule, now)
		}
	}
	return out, err
}
func (r Repository) Find(ctx context.Context, hash string) (entity.Registration, error) {
	return r.findRegistration(ctx, `SELECT snapshot FROM pendaftaran WHERE token_hash=$1`, hash)
}

func (r Repository) FindByManualCode(ctx context.Context, code, scope string) (entity.Registration, error) {
	return r.findRegistration(ctx, `SELECT snapshot FROM pendaftaran
		WHERE manual_code=$1 AND ($2='' OR snapshot->'layanan' @> jsonb_build_array(jsonb_build_object('kode_ipp',$2::text)))`, code, scope)
}

func (r Repository) findRegistration(ctx context.Context, query string, args ...any) (entity.Registration, error) {
	var b []byte
	var out entity.Registration
	err := r.DB.GetContext(ctx, &b, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return out, service.ErrNotFound
	}
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(b, &out)
	return out, err
}
