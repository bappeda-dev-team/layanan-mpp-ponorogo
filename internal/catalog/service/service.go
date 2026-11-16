package service

import (
	"context"
	"encoding/json"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Repository interface {
	ReplaceSchedules(context.Context, string, []entity.Schedule) error
	Standard(context.Context, string) (json.RawMessage, error)
	SaveStandard(context.Context, string, entity.Standard) error
}
type Service struct{ Repo Repository }

func (s Service) PutSchedules(ctx context.Context, id string, items []entity.Schedule) error {
	if _, err := identity.Require(ctx, identity.AdminIPP); err != nil {
		return err
	}
	if err := ValidateSchedules(items); err != nil {
		return err
	}
	return s.Repo.ReplaceSchedules(ctx, id, items)
}
func ValidateSchedules(items []entity.Schedule) error {
	fields := map[string]string{}
	seen := map[string]bool{}
	if len(items) > 7 {
		fields["jadwal"] = "Maksimal 7 hari"
	}
	for _, v := range items {
		a, e1 := time.Parse("15:04", v.JamBuka)
		b, e2 := time.Parse("15:04", v.JamTutup)
		if entity.DayOrder(v.Hari) == 0 || seen[v.Hari] || e1 != nil || e2 != nil || len(v.JamBuka) != 5 || len(v.JamTutup) != 5 || !a.Before(b) {
			fields["jadwal"] = "Hari harus unik Senin–Minggu, jam HH:MM, jam buka sebelum jam tutup"
		}
		seen[v.Hari] = true
	}
	if len(fields) > 0 {
		return apperror.Validation(fields)
	}
	return nil
}
func (s Service) PutStandard(ctx context.Context, id string, v entity.Standard) error {
	if _, err := identity.Require(ctx, identity.AdminIPP); err != nil {
		return err
	}
	b, _ := json.Marshal(v)
	var m map[string]string
	_ = json.Unmarshal(b, &m)
	fields := map[string]string{}
	for k, value := range m {
		if k != "sumber" && (strings.TrimSpace(value) == "" || len(value) > 16000) {
			fields[k] = "Wajib diisi, maksimal 16000 byte"
		}
	}
	if len(v.Sumber) > 1000 {
		fields["sumber"] = "Maksimal 1000 byte"
	}
	if len(fields) > 0 {
		return apperror.Validation(fields)
	}
	return s.Repo.SaveStandard(ctx, id, v)
}
