package service

import (
	"context"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/harilibur/entity"
	"mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Repository interface {
	List(context.Context, string, string) ([]entity.HariLibur, error)
	Save(context.Context, string, entity.Input, bool) (entity.HariLibur, error)
	Delete(context.Context, string) error
}
type Service struct{ Repo Repository }

func (s Service) List(ctx context.Context, code, date string) ([]entity.HariLibur, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil || len(date) != 10 {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.List(ctx, strings.TrimSpace(code), date)
}
func (s Service) Save(ctx context.Context, key string, v entity.Input, update bool) (entity.HariLibur, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return entity.HariLibur{}, err
	}
	v.Keterangan = strings.TrimSpace(v.Keterangan)
	if _, err := time.Parse("2006-01-02", v.Tanggal); err != nil || len(v.Tanggal) != 10 || v.Keterangan == "" || len(v.Keterangan) > 1000 {
		return entity.HariLibur{}, apperror.BadRequest("Tanggal YYYY-MM-DD dan keterangan 1–1000 byte wajib valid")
	}
	if v.KodeIPP != nil {
		code := strings.TrimSpace(*v.KodeIPP)
		if code == "" || len(code) > 100 {
			return entity.HariLibur{}, apperror.BadRequest("kode_ipp harus valid atau null untuk libur global")
		}
		v.KodeIPP = &code
	}
	if !update {
		var err error
		key, err = token.Generate()
		if err != nil {
			return entity.HariLibur{}, err
		}
	}
	return s.Repo.Save(ctx, key, v, update)
}
func (s Service) Delete(ctx context.Context, key string) error {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return err
	}
	return s.Repo.Delete(ctx, key)
}
