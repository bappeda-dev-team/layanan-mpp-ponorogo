package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/platform/dbaccess"
	"mpp-be-consent/internal/shiftpenugasan/entity"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Repository struct {
	DB  *sqlx.DB
	Now func() time.Time
}

func (r Repository) CreateShift(ctx context.Context, key string, v entity.ShiftInput) (entity.Shift, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return entity.Shift{}, err
	}
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return entity.Shift{}, err
	}
	defer tx.Rollback()
	// Serialize shift creation per IPP, including the empty schedule case.
	var namaIPP string
	if err = tx.GetContext(ctx, &namaIPP, "SELECT ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1 FOR UPDATE", *p.KodeIPP); err != nil {
		return entity.Shift{}, err
	}
	days, err := shiftGroupDays(ctx, tx, *p.KodeIPP, v.ShiftHariID)
	if err != nil {
		return entity.Shift{}, err
	}
	var duplicate bool
	if err = tx.GetContext(ctx, &duplicate, `
		SELECT EXISTS(SELECT 1 FROM shift
			WHERE kode_ipp=$1 AND COALESCE(shift_hari_id,'')=$2 AND lower(btrim(nama))=lower(btrim($3)))
	`, *p.KodeIPP, v.ShiftHariID, v.Nama); err != nil {
		return entity.Shift{}, err
	}
	if duplicate {
		return entity.Shift{}, apperror.Conflict("Nama shift sudah digunakan dalam grup hari yang dipilih")
	}
	var overlap bool
	err = tx.GetContext(ctx, &overlap, `WITH proposed AS (
 SELECT (d-1)*86400+extract(epoch FROM $2::time) AS start,
 (d-1)*86400+extract(epoch FROM $3::time)+CASE WHEN $3::time<$2::time THEN 86400 ELSE 0 END AS finish
 FROM unnest($4::int[]) d
 ), existing AS (
 SELECT (d-1)*86400+extract(epoch FROM s.jam_mulai) AS start,
 (d-1)*86400+extract(epoch FROM s.jam_selesai)+CASE WHEN s.jam_selesai<s.jam_mulai THEN 86400 ELSE 0 END AS finish
 FROM shift s LEFT JOIN shift_hari h ON h.id=s.shift_hari_id
 CROSS JOIN LATERAL unnest(COALESCE(h.hari,`+allDaysSQL+`)) d
 WHERE s.kode_ipp=$1
 ) SELECT EXISTS(SELECT 1 FROM proposed n CROSS JOIN existing s CROSS JOIN generate_series(-1,1) w
 WHERE n.start<s.finish+w*604800 AND s.start+w*604800<n.finish)`, *p.KodeIPP, v.Mulai, v.Selesai, days)
	if err != nil {
		return entity.Shift{}, err
	}
	if overlap {
		return entity.Shift{}, apperror.Conflict("Jam shift bentrok dengan shift lain pada IPP ini")
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO shift(id,kode_ipp,nama,jam_mulai,jam_selesai,shift_hari_id) VALUES($1,$2,$3,$4::time,$5::time,NULLIF($6,''))", key, *p.KodeIPP, v.Nama, v.Mulai, v.Selesai, v.ShiftHariID)
	if err != nil {
		return entity.Shift{}, dbaccess.MapError(err)
	}
	if err = tx.Commit(); err != nil {
		return entity.Shift{}, err
	}
	return entity.Shift{NamaIPP: namaIPP, ID: key, KodeIPP: *p.KodeIPP, ShiftInput: v}, nil
}
func (r Repository) Assign(ctx context.Context, key string, v entity.AssignmentInput) (entity.Assignment, error) {
	var out entity.Assignment
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var namaPegawai, nomorLoket, namaShift, namaIPP string
	err = tx.GetContext(ctx, &namaPegawai, "SELECT nama FROM pegawai WHERE id=$1 AND kode_ipp=$2 AND role='operator' AND aktif FOR UPDATE", v.PegawaiID, *p.KodeIPP)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperror.NotFound("Operator tidak ditemukan pada IPP Anda")
	}
	if err != nil {
		return out, err
	}
	err = tx.GetContext(ctx, &nomorLoket, "SELECT nomor_loket FROM loket WHERE id=$1 AND kode_ipp=$2 AND aktif FOR UPDATE", v.LoketID, *p.KodeIPP)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperror.NotFound("Loket tidak ditemukan pada IPP Anda")
	}
	if err != nil {
		return out, err
	}
	var startClock, endClock, shiftGroupID string
	var groupDays json.RawMessage
	err = tx.QueryRowContext(ctx, `
        SELECT s.nama,to_char(s.jam_mulai,'HH24:MI'),to_char(s.jam_selesai,'HH24:MI'),
               COALESCE(s.shift_hari_id,''),
               to_json(ARRAY(SELECT (`+dayNamesSQL+`)[d] FROM unnest(h.hari) d ORDER BY d))
        FROM shift s LEFT JOIN shift_hari h ON h.id=s.shift_hari_id
        WHERE s.id=$1 AND s.kode_ipp=$2 AND s.aktif`, v.ShiftID, *p.KodeIPP).Scan(&namaShift, &startClock, &endClock, &shiftGroupID, &groupDays)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperror.NotFound("Shift tidak ditemukan pada IPP Anda")
	}
	if err != nil {
		return out, err
	}
	if shiftGroupID != v.ShiftHariID {
		return out, apperror.BadRequest("shift_hari_id harus sesuai dengan grup hari shift yang dipilih")
	}
	if shiftGroupID != "" {
		if err := json.Unmarshal(groupDays, &v.Hari); err != nil {
			return out, err
		}
	}
	days := orderedDays(v.Hari)
	var overlap bool
	// Compare intervals on a weekly timeline, including Sunday-to-Monday wrap.
	err = tx.GetContext(ctx, &overlap, `WITH proposed AS (
 SELECT (d-1)*86400+extract(epoch FROM $4::time) AS start,
 (d-1)*86400+extract(epoch FROM $5::time)+CASE WHEN $5::time<$4::time THEN 86400 ELSE 0 END AS finish
 FROM unnest($3::int[]) d
 ), existing AS (
 SELECT (d-1)*86400+extract(epoch FROM s.jam_mulai) AS start,
 (d-1)*86400+extract(epoch FROM s.jam_selesai)+CASE WHEN s.jam_selesai<s.jam_mulai THEN 86400 ELSE 0 END AS finish
 FROM penugasan_mingguan n JOIN shift s ON s.id=n.shift_id CROSS JOIN LATERAL unnest(n.hari) d
 WHERE n.aktif AND (n.pegawai_id=$1 OR n.loket_id=$2)
 ) SELECT EXISTS(SELECT 1 FROM proposed p CROSS JOIN existing e CROSS JOIN generate_series(-1,1) w
 WHERE p.start<e.finish+w*604800 AND e.start+w*604800<p.finish)`, v.PegawaiID, v.LoketID, days, startClock, endClock)
	if err != nil {
		return out, err
	}
	if overlap {
		return out, apperror.Conflict("Penugasan pegawai atau loket bertumpang tindih")
	}
	if err = tx.GetContext(ctx, &namaIPP, "SELECT ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1", *p.KodeIPP); err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO penugasan_mingguan(id,kode_ipp,pegawai_id,loket_id,shift_id,hari)
 VALUES($1,$2,$3,$4,$5,$6)`, key, *p.KodeIPP, v.PegawaiID, v.LoketID, v.ShiftID, days)
	if err != nil {
		return out, dbaccess.MapError(err)
	}
	out = entity.Assignment{NamaIPP: namaIPP, NamaPegawai: namaPegawai, NomorLoket: nomorLoket, NamaShift: namaShift, ID: key, KodeIPP: *p.KodeIPP, AssignmentInput: v}
	return out, tx.Commit()
}

func (r Repository) ListShifts(ctx context.Context, date, groupID string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(json_agg(x ORDER BY x.jam_mulai, x.id),'[]'::json)
        FROM (
            SELECT s.id,
                (SELECT string_agg((`+dayNamesSQL+`)[d], ', ' ORDER BY d)
                    FROM unnest(COALESCE(h.hari,`+allDaysSQL+`)) d) AS hari,
                s.nama,s.aktif,to_char(s.jam_mulai,'HH24:MI') AS jam_mulai,
                to_char(s.jam_selesai,'HH24:MI') AS jam_selesai,
                (SELECT COALESCE(json_agg(x ORDER BY x.nomor_loket,x.nama,x.id),'[]'::json)
                    FROM (
                        SELECT n.id,n.pegawai_id,n.loket_id,p.nama,l.nomor_loket,
                            `+assignmentActiveSQL+` AS is_active,''::text AS created_at
                        FROM penugasan_mingguan n
                        JOIN pegawai p ON (p.id,p.kode_ipp)=(n.pegawai_id,n.kode_ipp)
                        JOIN loket l ON (l.id,l.kode_ipp)=(n.loket_id,n.kode_ipp)
                        WHERE n.shift_id=s.id AND n.kode_ipp=s.kode_ipp
                    ) x) AS pegawai
            FROM shift s LEFT JOIN shift_hari h ON h.id=s.shift_hari_id
            WHERE s.kode_ipp=$1 AND ($2='' OR s.shift_hari_id=$2)
            ORDER BY s.jam_mulai,s.id LIMIT 200
        ) x`, *p.KodeIPP, groupID, r.now())

	return out, err
}
func (r Repository) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

const assignmentActiveSQL = `p.role = 'operator' AND p.aktif AND EXISTS (
  SELECT 1
  FROM auth_sessions session
  JOIN penugasan_operator occurrence ON occurrence.id = session.penugasan_id
  WHERE session.pegawai_id = n.pegawai_id AND occurrence.mingguan_id = n.id
    AND session.revoked_at IS NULL AND session.expires_at > $3
 )`

func (r Repository) ListAssignments(ctx context.Context, date string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(json_agg(row_to_json(x)),'[]'::json) FROM (
 SELECT n.id,n.pegawai_id,n.loket_id,n.shift_id,p.nama,n.kode_ipp,i.ipp,
 (SELECT string_agg((`+dayNamesSQL+`)[d], ', ' ORDER BY d) FROM unnest(n.hari) d) AS hari,
 s.nama AS shift,l.nomor_loket,
 `+assignmentActiveSQL+` AS is_active,
 to_char(s.jam_mulai,'HH24:MI') AS jam_mulai,to_char(s.jam_selesai,'HH24:MI') AS jam_selesai
 FROM penugasan_mingguan n JOIN pegawai p ON p.id=n.pegawai_id JOIN loket l ON l.id=n.loket_id
 JOIN shift s ON s.id=n.shift_id JOIN instansi_perangkat_daerah i ON i.kode_ipp=n.kode_ipp
 WHERE n.kode_ipp=$1 AND ($2='' OR extract(isodow FROM NULLIF($2,'')::date)::int=ANY(n.hari))
 ORDER BY n.id LIMIT 200) x`, *p.KodeIPP, date, r.now())
	return out, err
}
