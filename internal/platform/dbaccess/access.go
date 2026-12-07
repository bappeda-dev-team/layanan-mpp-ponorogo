package dbaccess

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
)

func MapError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		if pg.Code == "23505" {
			switch pg.ConstraintName {
			case "loket_kode_ipp_nomor_loket_key":
				return apperror.Conflict("Nomor loket sudah digunakan pada IPP ini")
			case "shift_ipp_nama_unique":
				return apperror.Conflict("Nama shift sudah digunakan pada IPP ini")
			case "shift_ipp_hari_nama_unique":
				return apperror.Conflict("Nama shift sudah digunakan dalam grup hari yang dipilih")
			case "one_admin_per_ipp":
				return apperror.Conflict("IPP ini sudah memiliki Admin IPP aktif")
			case "pegawai_email_key":
				return apperror.Conflict("Email sudah digunakan")
			case "pegawai_nip_key", "pegawai_nip_hash_unique":
				return apperror.Conflict("NIP sudah digunakan")
			}

			return apperror.Conflict("Email, NIP, kode atau nomor sudah digunakan")
		}
		if pg.Code == "23503" {
			return apperror.BadRequest("Referensi tidak ditemukan pada IPP Anda")
		}
	}
	return err
}
func RequireAdmin(ctx context.Context) (id.Principal, error) {
	p, err := id.Require(ctx, id.AdminIPP)
	if err == nil && p.KodeIPP == nil {
		err = apperror.Forbidden("Scope IPP tidak valid")
	}
	return p, err
}
