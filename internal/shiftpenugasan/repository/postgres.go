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

type Repository struct{ DB *sqlx.DB }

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
	var duplicate bool
	if err = tx.GetContext(ctx, &duplicate, "SELECT EXISTS(SELECT 1 FROM shift WHERE kode_ipp=$1 AND lower(btrim(nama))=lower(btrim($2)))", *p.KodeIPP, v.Nama); err != nil {
		return entity.Shift{}, err
	}
	if duplicate {
		return entity.Shift{}, apperror.Conflict("Nama shift sudah digunakan pada IPP ini")
	}
	var overlap bool
	err = tx.GetContext(ctx, &overlap, `WITH proposed AS (
 SELECT extract(epoch FROM $2::time) AS start,extract(epoch FROM $3::time)+CASE WHEN $3::time<$2::time THEN 86400 ELSE 0 END AS finish
 ), existing AS (
 SELECT extract(epoch FROM jam_mulai) AS start,extract(epoch FROM jam_selesai)+CASE WHEN jam_selesai<jam_mulai THEN 86400 ELSE 0 END AS finish FROM shift WHERE kode_ipp=$1
 ) SELECT EXISTS(SELECT 1 FROM proposed n CROSS JOIN existing s CROSS JOIN generate_series(-1,1) d(day)
 WHERE n.start<s.finish+d.day*86400 AND s.start+d.day*86400<n.finish)`, *p.KodeIPP, v.Mulai, v.Selesai)
	if err != nil {
		return entity.Shift{}, err
	}
	if overlap {
		return entity.Shift{}, apperror.Conflict("Jam shift bentrok dengan shift lain pada IPP ini")
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO shift(id,kode_ipp,nama,jam_mulai,jam_selesai) VALUES($1,$2,$3,$4::time,$5::time)", key, *p.KodeIPP, v.Nama, v.Mulai, v.Selesai)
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
	var startClock, endClock string
	err = tx.QueryRowContext(ctx, "SELECT nama,to_char(jam_mulai,'HH24:MI'),to_char(jam_selesai,'HH24:MI') FROM shift WHERE id=$1 AND kode_ipp=$2 AND aktif", v.ShiftID, *p.KodeIPP).Scan(&namaShift, &startClock, &endClock)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperror.NotFound("Shift tidak ditemukan pada IPP Anda")
	}
	if err != nil {
		return out, err
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	start, err := time.ParseInLocation("2006-01-02 15:04", v.Tanggal+" "+startClock, loc)
	if err != nil {
		return out, err
	}
	end, err := time.ParseInLocation("2006-01-02 15:04", v.Tanggal+" "+endClock, loc)
	if err != nil {
		return out, err
	}
	if !end.After(start) {
		end = end.AddDate(0, 0, 1)
	}
	var overlap bool
	err = tx.GetContext(ctx, &overlap, "SELECT EXISTS(SELECT 1 FROM penugasan_operator WHERE aktif AND (pegawai_id=$1 OR loket_id=$2) AND mulai_at<$4 AND selesai_at>$3)", v.PegawaiID, v.LoketID, start, end)
	if err != nil {
		return out, err
	}
	if overlap {
		return out, apperror.Conflict("Penugasan pegawai atau loket bertumpang tindih")
	}
	if err = tx.GetContext(ctx, &namaIPP, "SELECT ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1", *p.KodeIPP); err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO penugasan_operator(id,kode_ipp,pegawai_id,loket_id,shift_id,tanggal,mulai_at,selesai_at) VALUES($1,$2,$3,$4,$5,$6::date,$7,$8)", key, *p.KodeIPP, v.PegawaiID, v.LoketID, v.ShiftID, v.Tanggal, start, end)
	if err != nil {
		return out, dbaccess.MapError(err)
	}
	out = entity.Assignment{NamaIPP: namaIPP, NamaPegawai: namaPegawai, NomorLoket: nomorLoket, NamaShift: namaShift, ID: key, KodeIPP: *p.KodeIPP, AssignmentInput: v, Mulai: start, Selesai: end}
	return out, tx.Commit()
}
func (r Repository) ListShifts(ctx context.Context, date string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(to_jsonb(x)),'[]'::jsonb) FROM (SELECT id,kode_ipp,nama,to_char(jam_mulai,'HH24:MI') AS jam_mulai,to_char(jam_selesai,'HH24:MI') AS jam_selesai,aktif FROM shift WHERE kode_ipp=$1 ORDER BY id LIMIT 200) x`, *p.KodeIPP)

	return out, err
}
func (r Repository) ListAssignments(ctx context.Context, date string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(json_agg(row_to_json(x)),'[]'::json) FROM (SELECT n.id,n.pegawai_id,p.nama,n.aktif,n.kode_ipp,i.ipp,s.nama AS shift,
 CASE extract(isodow FROM n.tanggal)::int WHEN 1 THEN 'Senin' WHEN 2 THEN 'Selasa' WHEN 3 THEN 'Rabu' WHEN 4 THEN 'Kamis' WHEN 5 THEN 'Jumat' WHEN 6 THEN 'Sabtu' ELSE 'Minggu' END AS hari,
 n.tanggal,l.nomor_loket,
 to_char(n.mulai_at AT TIME ZONE 'Asia/Jakarta','YYYY-MM-DD"T"HH24:MI:SS')||'+07:00' AS mulai,
 to_char(n.selesai_at AT TIME ZONE 'Asia/Jakarta','YYYY-MM-DD"T"HH24:MI:SS')||'+07:00' AS selesai
 FROM penugasan_operator n JOIN pegawai p ON p.id=n.pegawai_id JOIN loket l ON l.id=n.loket_id
 JOIN shift s ON s.id=n.shift_id JOIN instansi_perangkat_daerah i ON i.kode_ipp=n.kode_ipp
 WHERE n.kode_ipp=$1 AND ($2='' OR n.tanggal=NULLIF($2,'')::date) ORDER BY n.mulai_at DESC,n.id LIMIT 200) x`, *p.KodeIPP, date)

	return out, err
}
