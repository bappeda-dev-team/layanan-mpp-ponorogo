package service

import (
	"context"
	"encoding/json"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/loket/entity"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Repository interface {
	CreateLoket(ctx context.Context, key string, v entity.LoketInput) (entity.Loket, error)
	ListLokets(context.Context, string) (json.RawMessage, error)
}
type Service struct{ Repo Repository }

func (s Service) CreateLoket(ctx context.Context, v entity.LoketInput) (entity.Loket, error) {
	var out entity.Loket
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return out, err
	}
	v.KodeGerai = strings.TrimSpace(v.KodeGerai)
	v.Nomor = strings.TrimSpace(v.Nomor)
	if v.KodeGerai == "" || v.Nomor == "" || len(v.KodeGerai) > 100 || len(v.Nomor) > 30 {
		return out, apperror.BadRequest("Kode gerai dan nomor loket wajib diisi")
	}
	key, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	return s.Repo.CreateLoket(ctx, key, v)
}
func (s Service) ListLokets(ctx context.Context, date string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.ListLokets(ctx, date)
}
