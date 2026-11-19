package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/jadwal/entity"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Repository struct{ DB *sqlx.DB }

const calendarSQL = `SELECT i.kode_ipp,i.ipp,COALESCE((SELECT jsonb_agg(jsonb_build_object(
 'id',j.id,'jenisLayanan',j.jenis_layanan,'kuota',j.kuota,
 'jadwal',(SELECT COALESCE(jsonb_agg(jsonb_build_object('hari',d.hari,'jam_buka',to_char(d.jam_buka,'HH24:MI'),'jam_tutup',to_char(d.jam_tutup,'HH24:MI')) ORDER BY CASE d.hari WHEN 'Senin' THEN 1 WHEN 'Selasa' THEN 2 WHEN 'Rabu' THEN 3 WHEN 'Kamis' THEN 4 WHEN 'Jumat' THEN 5 WHEN 'Sabtu' THEN 6 ELSE 7 END),'[]'::jsonb) FROM jadwal_jenis_layanan d WHERE d.jenis_id=j.id),
 'layanan',(SELECT jsonb_agg(jsonb_build_object('id',l.id,'layanan',l.layanan,'estimasiDurasi',l.estimasi_durasi) ORDER BY l.id) FROM layanan l WHERE l.jenis_id=j.id AND l.is_aktif AND l.deleted_at IS NULL)) ORDER BY j.id)
 FROM jenis_layanan j WHERE j.kode_ipp=i.kode_ipp AND j.deleted_at IS NULL AND j.status_verifikasi='approved'
 AND EXISTS(SELECT 1 FROM layanan l WHERE l.jenis_id=j.id AND l.is_aktif AND l.deleted_at IS NULL)),'[]'::jsonb)
 FROM instansi_perangkat_daerah i WHERE i.kode_ipp=$1`

func readCalendar(ctx context.Context, db sqlx.QueryerContext, code string) (entity.Kalender, error) {
	out := entity.Kalender{Jenis: []entity.Jenis{}}
	var raw []byte
	err := db.QueryRowxContext(ctx, calendarSQL, code).Scan(&out.KodeIPP, &out.IPP, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperror.NotFound("IPP tidak ditemukan")
	}
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(raw, &out.Jenis)
	return out, err
}
func readAvailability(ctx context.Context, db sqlx.QueryerContext, code, kind, date string, now time.Time) (entity.Ketersediaan, error) {
	var out entity.Ketersediaan
	cal, err := readCalendar(ctx, db, code)
	if err != nil {
		return out, err
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	day, err := time.ParseInLocation("2006-01-02", date, loc)
	if err != nil {
		return out, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
	}
	out = entity.Ketersediaan{KodeIPP: code, IPP: cal.IPP, Tanggal: date, Hari: entity.Hari(day), HariLibur: []entity.Libur{}, Jenis: []entity.KetersediaanJenis{}}
	rows, err := db.QueryxContext(ctx, "SELECT kode_ipp,keterangan FROM hari_libur WHERE tanggal=$1::date AND deleted_at IS NULL AND (kode_ipp IS NULL OR kode_ipp=$2) ORDER BY kode_ipp NULLS FIRST,id", date, code)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var h entity.Libur
		if err = rows.Scan(&h.KodeIPP, &h.Keterangan); err != nil {
			rows.Close()
			return out, err
		}
		out.HariLibur = append(out.HariLibur, h)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	used, err := UsedQuota(ctx, db, code, date)
	if err != nil {
		return out, err
	}
	for _, j := range cal.Jenis {
		if kind != "" && j.ID != kind {
			continue
		}
		value := entity.Evaluate(j, day, now, len(out.HariLibur) > 0, used[j.ID])
		out.Jenis = append(out.Jenis, value)
		out.Available = out.Available || value.Available
	}
	if kind != "" && len(out.Jenis) == 0 {
		return out, apperror.NotFound("Jenis layanan publik tidak tersedia pada IPP ini")
	}
	return out, nil
}
func (r Repository) Availability(ctx context.Context, code, kind, date string, now time.Time) (entity.Ketersediaan, error) {
	// One read-only snapshot keeps holiday/catalog/quota reads consistent.
	tx, err := r.DB.BeginTxx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return entity.Ketersediaan{}, err
	}
	defer tx.Rollback()
	out, err := readAvailability(ctx, tx, code, kind, date, now)
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}

// CheckRegistration runs under the caller's IPP/type locks before quota is consumed.
func CheckRegistration(ctx context.Context, tx *sqlx.Tx, code, kind, date string, now time.Time) error {
	out, err := readAvailability(ctx, tx, code, kind, date, now)
	if err != nil {
		return err
	}
	if !out.Available {
		return apperror.Conflict("Tanggal tidak available: " + out.Jenis[0].Alasan)
	}
	return nil
}

func UsedQuota(ctx context.Context, db sqlx.QueryerContext, code, date string) (map[string]int, error) {
	used := map[string]int{}
	rows, err := db.QueryxContext(ctx, `SELECT pj.jenis_id,count(*) FROM pendaftaran_jenis pj JOIN pendaftaran p ON p.id=pj.pendaftaran_id JOIN jenis_layanan j ON j.id=pj.jenis_id WHERE pj.tanggal=$1::date AND j.kode_ipp=$2 AND p.status<>'canceled' GROUP BY pj.jenis_id`, date, code)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var n int
		if err = rows.Scan(&id, &n); err != nil {
			rows.Close()
			return nil, err
		}
		used[id] = n
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	return used, nil
}
