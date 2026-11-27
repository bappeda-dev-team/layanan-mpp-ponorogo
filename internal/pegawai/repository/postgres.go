package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jmoiron/sqlx"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/pegawai/entity"
	"mpp-be-consent/internal/platform/dbaccess"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/pkg/apperror"
)

type Repository struct{ DB *sqlx.DB }

func (r Repository) CreateEmployee(ctx context.Context, key string, v entity.OperatorInput, hash string) (id.Principal, error) {
	p, ok := id.FromContext(ctx)
	if !ok {
		return id.Principal{}, apperror.Unauthorized("Authentication required")
	}
	role := id.Operator
	var code string
	switch p.Role {
	case id.SuperAdmin:
		role = id.AdminIPP
		if v.KodeIPP == nil || *v.KodeIPP == "" {
			return id.Principal{}, apperror.BadRequest("kode_ipp wajib diisi")
		}
		code = *v.KodeIPP
	case id.AdminIPP:
		if p.KodeIPP == nil || v.KodeIPP != nil {
			return id.Principal{}, apperror.Forbidden("Scope IPP tidak valid")
		}
		code = *p.KodeIPP
	default:
		return id.Principal{}, apperror.Forbidden("Role tidak diizinkan")
	}
	var err error
	var namaIPP string
	if err := r.DB.GetContext(ctx, &namaIPP, "SELECT ipp FROM instansi_perangkat_daerah WHERE kode_ipp=$1", code); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return id.Principal{}, apperror.BadRequest("IPP tidak ditemukan")
		}
		return id.Principal{}, err
	}
	protector, err := pii.Load()
	if err != nil {
		return id.Principal{}, err
	}
	emailEncrypted, err := protector.EncryptEmployeeEmail(key, v.Email)
	if err != nil {
		return id.Principal{}, err
	}
	var encrypted, nipHash *string
	if v.NIP != nil {
		value, e := protector.Encrypt(key, *v.NIP)
		if e != nil {
			return id.Principal{}, e
		}
		encrypted = &value
		h := protector.Hash("nip", *v.NIP)
		nipHash = &h
	}
	_, err = r.DB.ExecContext(ctx, "INSERT INTO pegawai(id,kode_ipp,role,nama,email,nip,password_hash,created_by,nip_hash,email_encrypted) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)", key, code, role, v.Nama, protector.Hash("email", v.Email), encrypted, hash, p.ID, nipHash, emailEncrypted)
	return id.Principal{ID: key, KodeIPP: &code, Role: role, Nama: v.Nama, Email: v.Email, NamaIPP: namaIPP}, dbaccess.MapError(err)
}
func employeeScope(ctx context.Context) (id.Role, *string, error) {
	p, ok := id.FromContext(ctx)
	if !ok {
		return "", nil, apperror.Unauthorized("Authentication required")
	}
	if ok, _ := id.Manager(ctx); !ok {
		return "", nil, apperror.Forbidden("Hanya Admin IPP dan Super Admin")
	}
	if p.Role == id.SuperAdmin {
		return id.AdminIPP, nil, nil
	}
	return id.Operator, p.KodeIPP, nil
}

const scopedEmployees = `
	SELECT p.id, p.nama, p.nip, p.email, p.aktif,
	       p.kode_ipp, i.ipp, p.role, p.created_at, NULL::timestamptz AS updated_at
	FROM pegawai p
	JOIN instansi_perangkat_daerah i ON i.kode_ipp = p.kode_ipp
	WHERE p.role = $1 AND ($2::text IS NULL OR p.kode_ipp = $2)`

func (r Repository) ListEmployees(ctx context.Context, date string) (json.RawMessage, error) {
	role, code, err := employeeScope(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `
		SELECT COALESCE(jsonb_agg(to_jsonb(x)), '[]'::jsonb)
		FROM (`+scopedEmployees+`
			ORDER BY p.nama, p.id
			LIMIT 200
		) x`, role, code)
	return out, err
}

func (r Repository) GetEmployee(ctx context.Context, employeeID string) (json.RawMessage, error) {
	role, code, err := employeeScope(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `
		SELECT to_jsonb(x) || CASE WHEN x.role = 'operator' THEN jsonb_build_object(
			'status_penugasan', CASE
				WHEN x.aktif AND EXISTS (
					SELECT 1
					FROM penugasan_mingguan n
					JOIN shift s ON (s.id, s.kode_ipp) = (n.shift_id, n.kode_ipp)
					JOIN loket l ON (l.id, l.kode_ipp) = (n.loket_id, n.kode_ipp)
					WHERE (n.pegawai_id, n.kode_ipp) = (x.id, x.kode_ipp)
					  AND n.aktif AND s.aktif AND l.aktif
				) THEN 'active'
				ELSE 'nonactive'
			END
		) ELSE '{}'::jsonb END
		FROM (`+scopedEmployees+` AND p.id = $3) x`, role, code, employeeID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.NotFound("Pegawai tidak ditemukan")
	}
	return out, err
}

func (r Repository) ReadEmailByHash(ctx context.Context, emailHash string) (string, error) {
	role, code, err := employeeScope(ctx)
	if err != nil {
		return "", err
	}
	var employeeID string
	var encrypted sql.NullString
	err = r.DB.QueryRowContext(ctx, `
		SELECT id, email_encrypted
		FROM pegawai
		WHERE email = $1 AND role = $2 AND ($3::text IS NULL OR kode_ipp = $3)
	`, emailHash, role, code).Scan(&employeeID, &encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return "", apperror.NotFound("Hash tidak ditemukan")
	}
	if err != nil {
		return "", err
	}
	if !encrypted.Valid {
		return "", apperror.Conflict("Email belum tersedia. Minta pegawai login terlebih dahulu")
	}
	protector, err := pii.Load()
	if err != nil {
		return "", err
	}
	return protector.DecryptEmployeeEmail(employeeID, encrypted.String)
}

func (r Repository) DecryptNIP(ctx context.Context, encrypted string) (string, error) {
	role, code, err := employeeScope(ctx)
	if err != nil {
		return "", err
	}
	var employeeID string
	err = r.DB.GetContext(ctx, &employeeID, `
		SELECT id
		FROM pegawai
		WHERE nip = $1 AND role = $2 AND ($3::text IS NULL OR kode_ipp = $3)
	`, encrypted, role, code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", apperror.NotFound("NIP tidak ditemukan")
	}
	if err != nil {
		return "", err
	}
	protector, err := pii.Load()
	if err != nil {
		return "", err
	}
	return protector.Decrypt(employeeID, encrypted)
}
