package service

import (
	"context"
	"encoding/json"
	id "mpp-be-consent/internal/auth/entity"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/internal/shiftpenugasan/entity"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Repository interface {
	CreateShift(ctx context.Context, key string, v entity.ShiftInput) (entity.Shift, error)
	Assign(ctx context.Context, key string, v entity.AssignmentInput) (entity.Assignment, error)
	ListShifts(context.Context, string) (json.RawMessage, error)
	ListAssignments(context.Context, string) (json.RawMessage, error)
}
type Service struct{ Repo Repository }

func (s Service) CreateShift(ctx context.Context, v entity.ShiftInput) (entity.Shift, error) {
	var out entity.Shift
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return out, err
	}
	v.Nama = strings.TrimSpace(v.Nama)
	_, a := time.Parse("15:04", v.Mulai)
	_, b := time.Parse("15:04", v.Selesai)
	if v.Nama == "" || len(v.Nama) > 100 || a != nil || b != nil || len(v.Mulai) != 5 || len(v.Selesai) != 5 || v.Mulai == v.Selesai {
		return out, apperror.BadRequest("Nama dan jam shift HH:MM wajib valid; awal dan akhir berbeda")
	}
	key, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	return s.Repo.CreateShift(ctx, key, v)
}
func (s Service) Assign(ctx context.Context, v entity.AssignmentInput) (entity.Assignment, error) {
	var out entity.Assignment
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return out, err
	}
	if v.PegawaiID == "" || v.LoketID == "" || v.ShiftID == "" || len(v.Hari) == 0 || len(v.Hari) > 7 {
		return out, apperror.BadRequest("Pegawai, loket, shift dan hari wajib diisi")
	}
	seen := map[string]bool{}
	for _, day := range v.Hari {
		valid := false
		for _, name := range entity.Days {
			valid = valid || day == name
		}
		if !valid || seen[day] {
			return out, apperror.BadRequest("Hari harus Senin sampai Minggu dan tidak boleh duplikat")
		}
		seen[day] = true
	}
	key, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	return s.Repo.Assign(ctx, key, v)
}
func (s Service) ListShifts(ctx context.Context, date string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.ListShifts(ctx, date)
}
func (s Service) ListAssignments(ctx context.Context, date string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.ListAssignments(ctx, date)
}
