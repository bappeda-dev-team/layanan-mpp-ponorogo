package service

import (
	"context"
	"mpp-be-consent/internal/jadwal/entity"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Repository interface {
	Calendar(context.Context, string) (entity.Kalender, error)
	Availability(context.Context, string, string, string, time.Time) (entity.Ketersediaan, error)
}
type Service struct {
	Repo Repository
	Now  func() time.Time
}

func code(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 100 {
		return "", apperror.Validation(map[string]string{"kode_ipp": "Wajib diisi, maksimal 100 byte"})
	}
	return value, nil
}
func (s Service) Calendar(ctx context.Context, kode string) (entity.Kalender, error) {
	v, err := code(kode)
	if err != nil {
		return entity.Kalender{}, err
	}
	return s.Repo.Calendar(ctx, v)
}
func (s Service) Availability(ctx context.Context, kode, kind, date string) (entity.Ketersediaan, error) {
	v, err := code(kode)
	if err != nil {
		return entity.Ketersediaan{}, err
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if _, err = time.ParseInLocation("2006-01-02", date, loc); err != nil || len(date) != 10 {
		return entity.Ketersediaan{}, apperror.Validation(map[string]string{"tanggal": "Wajib YYYY-MM-DD yang valid"})
	}
	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	return s.Repo.Availability(ctx, v, strings.TrimSpace(kind), date, now)
}
