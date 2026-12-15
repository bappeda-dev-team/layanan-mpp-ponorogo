package antrean

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
)

type Store struct {
	DB                  *sqlx.DB
	AllowOffDateCheckIn bool
}

type Ticket struct {
	ID            int64   `db:"id" json:"id"`
	PendaftaranID string  `db:"pendaftaran_id" json:"pendaftaranId"`
	KodeGerai     string  `db:"kode_gerai" json:"kodeGerai"`
	Nomor         string  `db:"nomor_antrean" json:"nomorAntrean"`
	Status        string  `db:"status" json:"status"`
	LoketID       *string `db:"loket_id" json:"loketId"`
}

const ticketColumns = "id, pendaftaran_id, kode_gerai, nomor_antrean, status, loket_id"

func record(ctx context.Context, tx *sqlx.Tx, t Ticket, actor string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO riwayat_antrean(antrean_id,status,waktu,loket_id,pegawai_id)
        VALUES($1,$2,$3,$4,$5)`, t.ID, t.Status, now, t.LoketID, actor)
	return err
}

func (s Store) checkIn(ctx context.Context, actor identity.Principal, barcodeHash, manual, day string, now time.Time) ([]Ticket, error) {
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var registrationID, status string
	var date *string
	err = tx.QueryRowContext(ctx, `
        SELECT id, status, tanggal_kunjungan::text
        FROM pendaftaran
        WHERE ($1 <> '' AND token_hash=$1) OR ($2 <> '' AND manual_code=$2)
        FOR UPDATE`, barcodeHash, manual).Scan(&registrationID, &status, &date)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.NotFound("Pendaftaran tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	type gerai struct {
		IPP  string  `db:"kode_ipp"`
		Code *string `db:"kode_gerai"`
	}
	var counters []gerai
	err = tx.SelectContext(ctx, &counters, `
        SELECT i.kode_ipp, i.kode_gerai
        FROM pendaftaran p
        CROSS JOIN LATERAL jsonb_array_elements(p.snapshot->'layanan') AS layanan
        JOIN instansi_perangkat_daerah i ON i.kode_ipp=layanan->>'kode_ipp'
        WHERE p.id=$1 AND ($2='super_admin' OR i.kode_ipp=$3)
        GROUP BY i.kode_ipp, i.kode_gerai ORDER BY i.kode_ipp`, registrationID, actor.Role, actor.KodeIPP)
	if err != nil {
		return nil, err
	}
	if len(counters) == 0 {
		return nil, apperror.NotFound("Pendaftaran tidak ditemukan")
	}
	if status == "canceled" || date == nil || (!s.AllowOffDateCheckIn && *date != day) {
		return nil, apperror.Conflict("Pendaftaran tidak berlaku untuk check-in hari ini")
	}

	tickets := make([]Ticket, 0, len(counters))
	for _, counter := range counters {
		var t Ticket
		err = tx.GetContext(ctx, &t, "SELECT "+ticketColumns+" FROM antrean WHERE pendaftaran_id=$1 AND kode_ipp=$2", registrationID, counter.IPP)
		if errors.Is(err, sql.ErrNoRows) {
			if counter.Code == nil || *counter.Code == "" {
				return nil, apperror.Conflict("Kode gerai belum diatur")
			}
			var number int64
			err = tx.GetContext(ctx, &number, `
                INSERT INTO urutan_antrean_harian(kode_ipp,tanggal,nomor_terakhir) VALUES($1,$2,1)
                ON CONFLICT(kode_ipp,tanggal) DO UPDATE
                SET nomor_terakhir=urutan_antrean_harian.nomor_terakhir+1
                RETURNING nomor_terakhir`, counter.IPP, day)
			if err != nil {
				return nil, err
			}
			err = tx.GetContext(ctx, &t, `
                INSERT INTO antrean(pendaftaran_id,kode_ipp,kode_gerai,tanggal,urutan,nomor_antrean,status)
                VALUES($1,$2,$3,$4,$5,$6,'check_in') RETURNING `+ticketColumns,
				registrationID, counter.IPP, *counter.Code, day, number, fmt.Sprintf("%s-%03d", *counter.Code, number))
			if err == nil {
				err = record(ctx, tx, t, actor.ID, now)
			}
		}
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	_, err = tx.ExecContext(ctx, `UPDATE pendaftaran SET status='check_in',
        snapshot=jsonb_set(
            jsonb_set(snapshot,'{status}','"check_in"'::jsonb),
            '{nomor_antrean}',
            COALESCE((SELECT to_jsonb(a.nomor_antrean) FROM antrean a WHERE a.pendaftaran_id=$1
                AND 1=(SELECT count(DISTINCT x->>'kode_ipp') FROM jsonb_array_elements(snapshot->'layanan') x)),
                'null'::jsonb))
        WHERE id=$1 AND status='booked'`, registrationID)
	if err != nil {
		return nil, err
	}
	return tickets, tx.Commit()
}

func (s Store) change(ctx context.Context, actor identity.Principal, day string, now time.Time, ticketID int64, action string) (Ticket, error) {
	var t Ticket
	if actor.PenugasanID == nil {
		return t, apperror.Forbidden("Penugasan shift tidak aktif")
	}
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		return t, err
	}
	defer tx.Rollback()

	// Lock the gerai row to serialize calls across its loket.
	var ipp, loket string
	err = tx.QueryRowContext(ctx, operatorLoketSQL+" FOR NO KEY UPDATE OF i", *actor.PenugasanID, actor.ID, now).Scan(&ipp, &loket)
	if err != nil {
		return t, operatorLoketError(err)
	}
	if action == "next" {
		err = tx.GetContext(ctx, &t, "SELECT "+ticketColumns+` FROM antrean
            WHERE kode_ipp=$1 AND tanggal=$2 AND status='check_in'
            ORDER BY urutan LIMIT 1`, ipp, day)
	} else {
		err = tx.GetContext(ctx, &t, "SELECT "+ticketColumns+` FROM antrean
            WHERE id=$1 AND kode_ipp=$2 AND tanggal=$3 AND loket_id=$4`, ticketID, ipp, day, loket)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return t, apperror.NotFound("Antrean tidak ditemukan")
	}
	if err != nil {
		return t, err
	}
	// Cancellation and check-in take the registration lock before modifying its tickets.
	var registrationID string
	err = tx.GetContext(ctx, &registrationID, "SELECT id FROM pendaftaran WHERE id=$1 FOR NO KEY UPDATE", t.PendaftaranID)
	if err != nil {
		return t, err
	}
	err = tx.GetContext(ctx, &t, "SELECT "+ticketColumns+" FROM antrean WHERE id=$1 FOR UPDATE", t.ID)
	if err != nil {
		return t, err
	}
	next := transition(action, t.Status)
	if next == "" {
		return t, apperror.Conflict("Status antrean tidak mengizinkan tindakan ini")
	}
	if next == "called" {
		var occupied bool
		err = tx.GetContext(ctx, &occupied, `SELECT EXISTS(SELECT 1 FROM antrean
            WHERE loket_id=$1 AND tanggal=$2 AND id<>$3 AND status IN ('called','serving'))`, loket, day, t.ID)
		if err != nil {
			return t, err
		}
		if occupied {
			return t, apperror.Conflict("Loket masih memiliki antrean aktif")
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE antrean SET status=$2,loket_id=$3 WHERE id=$1", t.ID, next, loket)
	if err != nil {
		return t, err
	}
	t.Status, t.LoketID = next, &loket
	if err = record(ctx, tx, t, actor.ID, now); err != nil {
		return t, err
	}
	// A single gerai can publish its precise lifecycle in the booking snapshot.
	// Multi-gerai bookings become completed after all gerai have finished.
	_, err = tx.ExecContext(ctx, `
        WITH gerai AS (
            SELECT count(DISTINCT x->>'kode_ipp') AS total
            FROM pendaftaran p CROSS JOIN LATERAL jsonb_array_elements(p.snapshot->'layanan') x
            WHERE p.id=$1
        ), progress AS (
            SELECT CASE WHEN g.total=1 THEN $2::text
                        WHEN g.total>0 AND g.total=(SELECT count(*) FROM antrean WHERE pendaftaran_id=$1 AND status='completed') THEN 'completed'
                        ELSE 'check_in' END AS status
            FROM gerai g
        )
        UPDATE pendaftaran p SET status=progress.status,
            snapshot=jsonb_set(p.snapshot,'{status}',to_jsonb(progress.status))
        FROM progress WHERE p.id=$1 AND p.status<>'canceled'`, registrationID, t.Status)
	if err != nil {
		return t, err
	}
	return t, tx.Commit()
}

func transition(action, status string) string {
	switch {
	case action == "next" && status == "check_in":
		return "called"
	case action == "recall" && (status == "called" || status == "awaiting"):
		return "called"
	case action == "start" && status == "called":
		return "serving"
	case action == "complete" && status == "serving":
		return "completed"
	case action == "await" && status == "called":
		return "awaiting"
	}
	return ""
}

const operatorLoketSQL = `SELECT l.kode_ipp,l.id
        FROM penugasan_operator n
        JOIN penugasan_mingguan w ON w.id=n.mingguan_id AND w.aktif
        JOIN loket l ON (l.id,l.kode_ipp)=(n.loket_id,n.kode_ipp) AND l.aktif
        JOIN shift s ON (s.id,s.kode_ipp)=(n.shift_id,n.kode_ipp) AND s.aktif
        JOIN instansi_perangkat_daerah i ON i.kode_ipp=l.kode_ipp
        WHERE n.id=$1 AND n.pegawai_id=$2 AND n.aktif AND n.mulai_at<=$3 AND $3<n.selesai_at`

func operatorLoketError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.Forbidden("Penugasan shift tidak aktif")
	}
	return err
}
