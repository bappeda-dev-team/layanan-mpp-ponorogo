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
	CreateShiftDays(context.Context, string, entity.ShiftDaysInput) (entity.ShiftDays, error)
	ListShiftDays(context.Context) (json.RawMessage, error)
	CreateShift(ctx context.Context, key string, v entity.ShiftInput) (entity.Shift, error)
	Assign(ctx context.Context, key string, v entity.AssignmentInput) (entity.Assignment, error)
	ListShifts(context.Context, string, string) (json.RawMessage, error)
	ListAssignments(context.Context, string) (json.RawMessage, error)
}
type Service struct{ Repo Repository }

func (s Service) CreateShiftDays(ctx context.Context, v entity.ShiftDaysInput) (entity.ShiftDays, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return entity.ShiftDays{}, err
	}
	if err := validateDays([]string{v.Hari}); err != nil {
		return entity.ShiftDays{}, err
	}
	key, err := opaque.Generate()
	if err != nil {
		return entity.ShiftDays{}, err
	}
	return s.Repo.CreateShiftDays(ctx, key, v)
}

func (s Service) ListShiftDays(ctx context.Context) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	return s.Repo.ListShiftDays(ctx)
}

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
	v.ShiftHariID = strings.TrimSpace(v.ShiftHariID)
	if v.PegawaiID == "" || v.LoketID == "" || v.ShiftID == "" {
		return out, apperror.BadRequest("Pegawai, loket dan shift wajib diisi")
	}
	if v.ShiftHariID != "" && v.Hari != nil {
		return out, apperror.BadRequest("Kirim shift_hari_id tanpa field hari")
	}
	if v.ShiftHariID == "" {
		if v.Hari == nil {
			return out, apperror.BadRequest("shift_hari_id wajib diisi")
		}
		if err := validateDays(v.Hari); err != nil {
			return out, err
		}
	}
	key, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	return s.Repo.Assign(ctx, key, v)
}
func (s Service) ListShifts(ctx context.Context, date, groupID string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.ListShifts(ctx, date, groupID)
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

func validateDays(days []string) error {
	if len(days) == 0 || len(days) > len(entity.Days) {
		return apperror.BadRequest("Pilih satu sampai tujuh hari")
	}
	seen := map[string]bool{}
	for _, day := range days {
		valid := false
		for _, name := range entity.Days {
			valid = valid || day == name
		}
		if !valid || seen[day] {
			return apperror.BadRequest("Hari harus Senin sampai Minggu dan tidak boleh duplikat")
		}
		seen[day] = true
	}
	return nil
}
