package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Repository struct{ DB *sqlx.DB }

const accountColumns = "id,nama,'' AS email,role,kode_ipp,password_hash,aktif"

func account(row interface{ Scan(...any) error }) (entity.Account, error) {
	var a entity.Account
	err := row.Scan(&a.ID, &a.Nama, &a.Email, &a.Role, &a.KodeIPP, &a.PasswordHash, &a.Aktif)
	return a, err
}
func (r Repository) Account(ctx context.Context, email string) (entity.Account, error) {
	p, err := pii.Load()
	if err != nil {
		return entity.Account{}, err
	}
	a, err := account(r.DB.QueryRowContext(ctx, "SELECT "+accountColumns+" FROM pegawai WHERE email=$1", p.Hash("email", email)))
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Account{}, nil
	}
	return a, err
}
func (r Repository) StartSession(ctx context.Context, checked entity.Account, id, hash string, now, expires time.Time, beforeCommit func(context.Context) error) (entity.LoginResult, error) {
	var out entity.LoginResult
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	a, err := account(tx.QueryRowContext(ctx, "SELECT "+accountColumns+" FROM pegawai WHERE id=$1 FOR UPDATE", checked.ID))
	if err != nil {
		return out, err
	}
	if !a.Aktif || a.PasswordHash != checked.PasswordHash {
		return out, apperror.Unauthorized("Akun berubah, silakan login kembali")
	}
	out.User = a.Principal
	out.User.SessionID = id
	out.ExpiresAt = expires
	if a.Role == entity.Operator {
		// Materialize only the current occurrence. Each week keeps separate attendance.
		_, err = tx.ExecContext(ctx, `INSERT INTO penugasan_operator(id,kode_ipp,pegawai_id,loket_id,shift_id,tanggal,mulai_at,selesai_at,mingguan_id)
 SELECT md5(n.id||':'||d::date::text),n.kode_ipp,n.pegawai_id,n.loket_id,n.shift_id,d::date,
 (d::date+s.jam_mulai) AT TIME ZONE 'Asia/Jakarta',
 (d::date+s.jam_selesai+CASE WHEN s.jam_selesai<s.jam_mulai THEN interval '1 day' ELSE interval '0 day' END) AT TIME ZONE 'Asia/Jakarta',n.id
 FROM penugasan_mingguan n JOIN shift s ON s.id=n.shift_id JOIN loket l ON l.id=n.loket_id
 CROSS JOIN LATERAL generate_series(($2::timestamptz AT TIME ZONE 'Asia/Jakarta')::date-1,($2::timestamptz AT TIME ZONE 'Asia/Jakarta')::date,interval '1 day') d
 WHERE n.pegawai_id=$1 AND n.aktif AND s.aktif AND l.aktif AND extract(isodow FROM d)::int=ANY(n.hari)
 AND (d::date+s.jam_mulai) AT TIME ZONE 'Asia/Jakarta'<=$2
 AND $2<(d::date+s.jam_selesai+CASE WHEN s.jam_selesai<s.jam_mulai THEN interval '1 day' ELSE interval '0 day' END) AT TIME ZONE 'Asia/Jakarta'
 ON CONFLICT(mingguan_id,tanggal) DO NOTHING`, a.ID, now)
		if err != nil {
			return out, err
		}
		rows, err := tx.QueryContext(ctx, `SELECT n.id,n.loket_id,l.nomor_loket,s.nama,to_char(n.tanggal,'YYYY-MM-DD'),n.mulai_at,n.selesai_at FROM penugasan_operator n JOIN penugasan_mingguan w ON w.id=n.mingguan_id AND w.aktif JOIN loket l ON (l.id,l.kode_ipp)=(n.loket_id,n.kode_ipp) JOIN shift s ON (s.id,s.kode_ipp)=(n.shift_id,n.kode_ipp) WHERE n.pegawai_id=$1 AND n.aktif AND l.aktif AND s.aktif AND n.mulai_at<=$2 AND $2<n.selesai_at ORDER BY n.id LIMIT 2 FOR UPDATE OF n`, a.ID, now)
		if err != nil {
			return out, err
		}
		var assignment, loket, nomor string
		details := &entity.OperatorLoginDetails{}
		count := 0
		for rows.Next() {
			if err = rows.Scan(&assignment, &loket, &nomor, &details.Shift, &details.Tanggal, &details.Mulai, &details.Selesai); err != nil {
				rows.Close()
				return out, err
			}
			count++
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return out, err
		}
		if count == 0 {
			return out, apperror.Forbidden("Tidak ada penugasan shift aktif saat ini")
		}
		if count > 1 {
			return out, apperror.Conflict("Penugasan bertumpang tindih")
		}
		var encryptedNIP *string
		if err = tx.QueryRowContext(ctx, "SELECT p.nip,i.ipp FROM pegawai p JOIN instansi_perangkat_daerah i ON i.kode_ipp=p.kode_ipp WHERE p.id=$1", a.ID).Scan(&encryptedNIP, &details.IPP); err != nil {
			return out, err
		}
		if encryptedNIP != nil {
			protector, e := pii.Load()
			if e != nil {
				return out, e
			}
			plain, e := protector.Decrypt(a.ID, *encryptedNIP)
			if e != nil {
				return out, e
			}
			details.NIP = &plain
		}
		out.Operator = details
		out.User.PenugasanID = &assignment
		out.LoketID = &loket
		out.NomorLoket = &nomor
		var entered time.Time
		err = tx.GetContext(ctx, &entered, `INSERT INTO absensi(id,penugasan_id,jam_masuk) VALUES($1,$2,$3) ON CONFLICT(penugasan_id) DO UPDATE SET jam_pulang=NULL RETURNING jam_masuk`, id, assignment, now)
		if err != nil {
			return out, err
		}
		out.JamMasuk = &entered
		// A new operator login replaces older access sessions without fabricating logout attendance.
		if _, err = tx.ExecContext(ctx, "UPDATE auth_sessions SET revoked_at=$2,ended_reason='replaced' WHERE pegawai_id=$1 AND revoked_at IS NULL", a.ID, now); err != nil {
			return out, err
		}
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO auth_sessions(id,token_hash,pegawai_id,penugasan_id,created_at,expires_at) VALUES($1,$2,$3,$4,$5,$6)", id, hash, a.ID, out.User.PenugasanID, now, expires)
	if err != nil {
		return out, err
	}
	if a.Role == entity.AdminIPP || a.Role == entity.Operator {
		protector, err := pii.Load()
		if err != nil {
			return out, err
		}
		encrypted, err := protector.EncryptEmployeeEmail(a.ID, checked.Email)
		if err != nil {
			return out, err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE pegawai SET email_encrypted = $1
			WHERE id = $2 AND email = $3 AND email_encrypted IS NULL
		`, encrypted, a.ID, protector.Hash("email", checked.Email))
		if err != nil {
			return out, err
		}
	}
	if beforeCommit == nil {
		return out, apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi")
	}
	if err = beforeCommit(ctx); err != nil {
		return out, err
	}

	err = tx.Commit()
	return out, err
}
func (r Repository) Authenticate(ctx context.Context, hash string, now time.Time) (entity.Principal, error) {
	var p entity.Principal
	err := r.DB.QueryRowContext(ctx, `SELECT p.id,p.nama,'' AS email,p.role,p.kode_ipp,s.id,s.penugasan_id FROM auth_sessions s JOIN pegawai p ON p.id=s.pegawai_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>$2 AND p.aktif`, hash, now).Scan(&p.ID, &p.Nama, &p.Email, &p.Role, &p.KodeIPP, &p.SessionID, &p.PenugasanID)
	if errors.Is(err, sql.ErrNoRows) {
		return p, apperror.Unauthorized("Token tidak valid atau kedaluwarsa")
	}
	return p, err
}
func (r Repository) Logout(ctx context.Context, p entity.Principal, now time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var locked string
	if err = tx.GetContext(ctx, &locked, "SELECT id FROM pegawai WHERE id=$1 FOR UPDATE", p.ID); err != nil {
		return err
	}
	var assignment *string
	err = tx.GetContext(ctx, &assignment, "UPDATE auth_sessions SET revoked_at=$2,logout_at=$2,ended_reason='logout' WHERE id=$1 AND pegawai_id=$3 AND revoked_at IS NULL RETURNING penugasan_id", p.SessionID, now, p.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.Unauthorized("Sesi sudah berakhir")
	}
	if err != nil {
		return err
	}
	if assignment != nil {
		if _, err = tx.ExecContext(ctx, "UPDATE absensi SET jam_pulang=$2 WHERE penugasan_id=$1", *assignment, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (r Repository) OperatorContext(ctx context.Context, p entity.Principal, now time.Time) (any, error) {
	if p.Role != entity.Operator || p.PenugasanID == nil {
		return nil, apperror.Forbidden("Hanya operator boleh mengakses loket")
	}
	var assignment, loket, nomor string
	var start, end time.Time
	err := r.DB.QueryRowContext(ctx, `SELECT n.id,l.id,l.nomor_loket,n.mulai_at,n.selesai_at FROM penugasan_operator n JOIN penugasan_mingguan w ON w.id=n.mingguan_id AND w.aktif JOIN loket l ON (l.id,l.kode_ipp)=(n.loket_id,n.kode_ipp) JOIN shift s ON (s.id,s.kode_ipp)=(n.shift_id,n.kode_ipp) WHERE n.id=$1 AND n.pegawai_id=$2 AND n.aktif AND l.aktif AND s.aktif AND n.mulai_at<=$3 AND $3<n.selesai_at`, *p.PenugasanID, p.ID, now).Scan(&assignment, &loket, &nomor, &start, &end)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.Forbidden("Penugasan shift tidak aktif")
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"penugasan_id": assignment, "loket_id": loket, "nomor_loket": nomor, "mulai_at": start, "selesai_at": end}, nil
}
