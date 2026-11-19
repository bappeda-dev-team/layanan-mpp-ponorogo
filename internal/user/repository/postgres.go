package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	auth "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/user/entity"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Repository struct{ DB *sqlx.DB }

const columns = `user_id,nama,alamat,jenis_kelamin,tempat_lahir,to_char(tanggal_lahir,'YYYY-MM-DD'),nomor_telepon,password,aktif,nik`

func scan(row interface{ Scan(...any) error }) (entity.Account, error) {
	var a entity.Account
	var phone string
	var encryptedNIK *string
	err := row.Scan(&a.ID, &a.Nama, &a.Alamat, &a.JenisKelamin, &a.TempatLahir, &a.TanggalLahir, &phone, &a.PasswordHash, &a.Aktif, &encryptedNIK)
	if err != nil {
		return a, err
	}
	p, err := pii.Load()
	if err != nil {
		return a, err
	}
	a.NomorTelepon, err = p.DecryptPhone(a.ID, phone)
	if err != nil {
		return a, err
	}
	if encryptedNIK != nil {
		nik, err := p.Decrypt("user:"+a.ID, *encryptedNIK)
		if err != nil {
			return a, err
		}
		a.NIK = &nik
	}
	return a, nil
}
func (r Repository) Create(ctx context.Context, key string, v entity.RegisterInput, hash string) (entity.User, error) {
	p, err := pii.Load()
	if err != nil {
		return entity.User{}, err
	}
	phone, err := p.EncryptPhone(key, v.NomorTelepon)
	if err != nil {
		return entity.User{}, err
	}
	var encryptedNIK *string
	if v.NIK != nil {
		// The user prefix keeps ciphertext bound to the account type as well as the ID.
		value, err := p.Encrypt("user:"+key, *v.NIK)
		if err != nil {
			return entity.User{}, err
		}
		encryptedNIK = &value
	}
	_, err = r.DB.ExecContext(ctx, `INSERT INTO "user"(user_id,nama,alamat,email,jenis_kelamin,tempat_lahir,tanggal_lahir,nomor_telepon,password,nik) VALUES($1,$2,$3,$4,$5,$6,$7::date,$8,$9,$10)`, key, v.Nama, v.Alamat, p.Hash("user-email", v.Email), v.JenisKelamin, v.TempatLahir, v.TanggalLahir, phone, hash, encryptedNIK)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return entity.User{}, apperror.Conflict("Email sudah digunakan")
	}
	if err != nil {
		return entity.User{}, err
	}
	out, err := r.Profile(ctx, key)
	out.Email = &v.Email
	return out, err
}
func (r Repository) Account(ctx context.Context, email string) (entity.Account, error) {
	p, err := pii.Load()
	if err != nil {
		return entity.Account{}, err
	}
	a, err := scan(r.DB.QueryRowContext(ctx, `SELECT `+columns+` FROM "user" WHERE email=$1`, p.Hash("user-email", email)))
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Account{}, nil
	}
	return a, err
}
func (r Repository) Profile(ctx context.Context, key string) (entity.User, error) {
	a, err := scan(r.DB.QueryRowContext(ctx, `SELECT `+columns+` FROM "user" WHERE user_id=$1 AND aktif`, key))
	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, apperror.NotFound("User tidak ditemukan")
	}
	return a.User, err
}
func (r Repository) Session(ctx context.Context, checked entity.Account, key, hash string, now, expiry time.Time, gate func(context.Context) error) (entity.User, error) {
	var out entity.User
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	a, err := scan(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM "user" WHERE user_id=$1 FOR UPDATE`, checked.ID))
	if err != nil {
		return out, err
	}
	if !a.Aktif || a.PasswordHash != checked.PasswordHash {
		return out, apperror.Unauthorized("Akun berubah, silakan login kembali")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO user_sessions(id,user_id,token_hash,created_at,expires_at) VALUES($1,$2,$3,$4,$5)`, key, a.ID, hash, now, expiry); err != nil {
		return out, err
	}
	if err = gate(ctx); err != nil {
		return out, err
	}
	return a.User, tx.Commit()
}
func (r Repository) Authenticate(ctx context.Context, hash string, now time.Time) (auth.Principal, error) {
	var p auth.Principal
	err := r.DB.QueryRowContext(ctx, `SELECT u.user_id,u.nama,s.id FROM user_sessions s JOIN "user" u ON u.user_id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>$2 AND u.aktif`, hash, now).Scan(&p.ID, &p.Nama, &p.SessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return p, apperror.Unauthorized("Token user tidak valid atau kedaluwarsa")
	}
	p.Role = auth.Masyarakat
	return p, err
}
func (r Repository) Logout(ctx context.Context, user, sid string, now time.Time) error {
	_, err := r.DB.ExecContext(ctx, "UPDATE user_sessions SET revoked_at=$3 WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL", sid, user, now)
	return err
}
func (r Repository) History(ctx context.Context, user string) (json.RawMessage, error) {
	var ready bool
	err := r.DB.GetContext(ctx, &ready, `SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='pendaftaran' AND column_name='user_id')`)
	if err != nil {
		return nil, err
	}
	if !ready {
		return nil, apperror.Unavailable("Riwayat belum aktif; migrasi pendaftaran diperlukan")
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(snapshot ORDER BY created_at DESC,id),'[]'::jsonb) FROM pendaftaran WHERE user_id=$1`, user)
	return out, err
}
