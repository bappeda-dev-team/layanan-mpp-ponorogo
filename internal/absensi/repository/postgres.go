package repository

import (
	"context"
	"encoding/json"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/platform/dbaccess"
)

type Repository struct{ DB *sqlx.DB }

func (r Repository) ListAttendance(ctx context.Context, date string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(to_jsonb(x)),'[]'::jsonb) FROM (SELECT a.id,a.penugasan_id,n.kode_ipp,n.pegawai_id,p.nama,n.loket_id,l.nomor_loket,n.shift_id,n.tanggal,a.jam_masuk,a.jam_pulang,CASE WHEN a.jam_pulang IS NULL THEN 'belum_logout' ELSE 'selesai' END AS status,(SELECT count(*) FROM auth_sessions s WHERE s.penugasan_id=n.id) AS jumlah_sesi FROM absensi a JOIN penugasan_operator n ON n.id=a.penugasan_id JOIN pegawai p ON p.id=n.pegawai_id JOIN loket l ON l.id=n.loket_id WHERE n.kode_ipp=$1 AND ($2='' OR n.tanggal=NULLIF($2,'')::date) ORDER BY n.tanggal DESC,a.id LIMIT 200) x`, *p.KodeIPP, date)

	return out, err
}
