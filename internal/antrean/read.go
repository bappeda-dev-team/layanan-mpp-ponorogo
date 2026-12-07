package antrean

import (
	"context"
	"time"

	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
)

type Display struct {
	LoketID      string     `db:"loket_id" json:"loketId"`
	NomorLoket   string     `db:"nomor_loket" json:"nomorLoket"`
	AntreanID    *int64     `db:"antrean_id" json:"antreanId"`
	NomorAntrean *string    `db:"nomor_antrean" json:"nomorAntrean"`
	Status       *string    `db:"status" json:"status"`
	PanggilanID  *int64     `db:"panggilan_id" json:"panggilanId"`
	WaktuPanggil *time.Time `db:"waktu_panggil" json:"waktuPanggil"`
}

func (s Store) monitor(ctx context.Context, gerai, day string) ([]Display, error) {
	rows := make([]Display, 0)
	err := s.DB.SelectContext(ctx, &rows, `
        SELECT l.id AS loket_id,l.nomor_loket,a.id AS antrean_id,a.nomor_antrean,a.status,
               call.id AS panggilan_id,call.waktu AS waktu_panggil
        FROM instansi_perangkat_daerah i
        JOIN loket l ON (l.kode_ipp,l.kode_gerai)=(i.kode_ipp,i.kode_gerai) AND l.aktif
        LEFT JOIN antrean a ON a.loket_id=l.id AND a.tanggal=$2 AND a.status IN ('called','serving')
        LEFT JOIN LATERAL (
            SELECT id,waktu FROM riwayat_antrean
            WHERE antrean_id=a.id AND status='called' ORDER BY id DESC LIMIT 1
        ) call ON true
        WHERE i.kode_gerai=$1 ORDER BY l.nomor_loket,l.id`, gerai, day)
	return rows, err
}

type Event struct {
	ID          int64     `db:"id" json:"id"`
	Status      string    `db:"status" json:"status"`
	Waktu       time.Time `db:"waktu" json:"waktu"`
	LoketID     *string   `db:"loket_id" json:"loketId"`
	PegawaiID   *string   `db:"pegawai_id" json:"pegawaiId"`
	WaktuDaftar time.Time `db:"waktu_daftar" json:"waktuDaftar"`
}

func (s Store) history(ctx context.Context, actor identity.Principal, ticketID int64) ([]Event, error) {
	rows := make([]Event, 0)
	err := s.DB.SelectContext(ctx, &rows, `
        SELECT r.id,r.status,r.waktu,r.loket_id,r.pegawai_id,p.created_at AS waktu_daftar
        FROM antrean a JOIN pendaftaran p ON p.id=a.pendaftaran_id
        JOIN riwayat_antrean r ON r.antrean_id=a.id
        WHERE a.id=$1 AND ($2='super_admin' OR a.kode_ipp=$3) ORDER BY r.id`,
		ticketID, actor.Role, actor.KodeIPP)
	if err == nil && len(rows) == 0 {
		return nil, apperror.NotFound("Antrean tidak ditemukan")
	}
	return rows, err
}

func (s Store) operatorTickets(ctx context.Context, actor identity.Principal, day string, now time.Time) ([]Ticket, error) {
	if actor.PenugasanID == nil {
		return nil, apperror.Forbidden("Penugasan shift tidak aktif")
	}
	var ipp, loket string
	if err := s.DB.QueryRowContext(ctx, operatorLoketSQL, *actor.PenugasanID, actor.ID, now).Scan(&ipp, &loket); err != nil {
		return nil, operatorLoketError(err)
	}
	rows := make([]Ticket, 0)
	err := s.DB.SelectContext(ctx, &rows, "SELECT "+ticketColumns+` FROM antrean
        WHERE kode_ipp=$1 AND tanggal=$2
          AND (status='check_in' OR (loket_id=$3 AND status IN ('called','serving','awaiting')))
        ORDER BY urutan`, ipp, day, loket)
	return rows, err
}
