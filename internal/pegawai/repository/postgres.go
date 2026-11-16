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
	_, err = r.DB.ExecContext(ctx, "INSERT INTO pegawai(id,kode_ipp,role,nama,email,nip,password_hash,created_by,nip_hash) VALUES($1,$2,$9,$3,$4,$5,$6,$7,$8)", key, code, v.Nama, protector.Hash("email", v.Email), encrypted, hash, p.ID, nipHash, role)
	return id.Principal{ID: key, KodeIPP: &code, Role: role, Nama: v.Nama, Email: v.Email, NamaIPP: namaIPP}, dbaccess.MapError(err)
}
func (r Repository) ListEmployees(ctx context.Context, date string) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(to_jsonb(x)),'[]'::jsonb) FROM (SELECT id,kode_ipp,role,nama,NULL::text AS email,nip,aktif FROM pegawai WHERE kode_ipp=$1 AND role='operator' ORDER BY nama,id LIMIT 200) x`, *p.KodeIPP)
	if err == nil {
		protector, e := pii.Load()
		if e != nil {
			return nil, e
		}
		var rows []map[string]any
		if e = json.Unmarshal(out, &rows); e != nil {
			return nil, e
		}
		for _, row := range rows {
			if encrypted, ok := row["nip"].(string); ok {
				value, e := protector.Decrypt(row["id"].(string), encrypted)
				if e != nil {
					return nil, e
				}
				row["nip"] = value
			}
		}
		out, err = json.Marshal(rows)
	}
	return out, err
}
