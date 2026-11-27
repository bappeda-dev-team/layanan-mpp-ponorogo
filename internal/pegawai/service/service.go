package service

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/pegawai/entity"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"net/mail"
	"strings"
	"time"
)

type Repository interface {
	CreateEmployee(ctx context.Context, key string, v entity.OperatorInput, hash string) (id.Principal, error)
	ListEmployees(context.Context, string) (json.RawMessage, error)
	GetEmployee(context.Context, string) (json.RawMessage, error)
	ReadEmailByHash(context.Context, string) (string, error)
	DecryptNIP(context.Context, string) (string, error)
}

type Hasher interface{ Hash(string) (string, error) }
type Service struct {
	Repo      Repository
	Passwords Hasher
}

func (s Service) CreateEmployee(ctx context.Context, v entity.OperatorInput) (id.Principal, error) {
	var out id.Principal
	actor, ok := id.FromContext(ctx)
	if !ok {
		return out, apperror.Unauthorized("Authentication required")
	}
	if actor.Role != id.AdminIPP && actor.Role != id.SuperAdmin {
		return out, apperror.Forbidden("Hanya Admin IPP dan Super Admin")
	}
	if actor.Role == id.SuperAdmin {
		if v.KodeIPP == nil || strings.TrimSpace(*v.KodeIPP) == "" {
			return out, apperror.BadRequest("kode_ipp wajib diisi untuk akun Admin IPP")
		}
		code := strings.TrimSpace(*v.KodeIPP)
		v.KodeIPP = &code
	} else if v.KodeIPP != nil {
		return out, apperror.Forbidden("IPP operator ditentukan dari akun Admin IPP")
	}

	v.Nama = strings.TrimSpace(v.Nama)
	v.Email = strings.ToLower(strings.TrimSpace(v.Email))
	email, err := mail.ParseAddress(v.Email)
	if err != nil || email.Address != v.Email || len(v.Email) > 254 || v.Nama == "" || len(v.Nama) > 150 || len(v.Password) < 1 || len(v.Password) > 72 {
		return out, apperror.BadRequest("Nama/email valid dan password 1–72 byte wajib diisi")
	}
	if v.NIP != nil {
		nip := strings.TrimSpace(*v.NIP)
		if len(nip) > 50 {
			return out, apperror.BadRequest("NIP maksimal 50 byte")
		}
		if nip == "" {
			v.NIP = nil
		} else {
			v.NIP = &nip
		}
	}
	hash, err := s.Passwords.Hash(v.Password)
	if err != nil {
		return out, err
	}
	key, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	return s.Repo.CreateEmployee(ctx, key, v, hash)
}
func (s Service) ListEmployees(ctx context.Context, date string) (json.RawMessage, error) {
	if _, ok := id.FromContext(ctx); !ok {
		return nil, apperror.Unauthorized("Authentication required")
	}
	if ok, _ := id.Manager(ctx); !ok {
		return nil, apperror.Forbidden("Hanya Admin IPP dan Super Admin")
	}
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.ListEmployees(ctx, date)
}

func (s Service) GetEmployee(ctx context.Context, employeeID string) (json.RawMessage, error) {
	return s.Repo.GetEmployee(ctx, employeeID)
}

func (s Service) ReadHash(ctx context.Context, hash string) (string, error) {
	digest, ok := strings.CutPrefix(hash, "h1:")
	if !ok || len(digest) != 64 || digest != strings.ToLower(digest) {
		return "", apperror.BadRequest("hash tidak valid")
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return "", apperror.BadRequest("hash tidak valid")
	}
	return s.Repo.ReadEmailByHash(ctx, hash)
}

func (s Service) DecryptNIP(ctx context.Context, nip string) (string, error) {
	encoded, ok := strings.CutPrefix(nip, "enc1:")
	if !ok || encoded == "" {
		return "", apperror.BadRequest("Format NIP terenkripsi tidak valid")
	}
	if _, err := base64.StdEncoding.DecodeString(encoded); err != nil {
		return "", apperror.BadRequest("Format NIP terenkripsi tidak valid")
	}
	return s.Repo.DecryptNIP(ctx, nip)
}
