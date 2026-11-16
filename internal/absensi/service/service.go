package service

import (
	"context"
	"encoding/json"
	"mpp-be-consent/internal/absensi/entity"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Repository interface {
	ListAttendance(context.Context, string) (json.RawMessage, error)
}
type Service struct{ Repo Repository }

func (s Service) ListAttendance(ctx context.Context, filter entity.Filter) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	date := filter.Tanggal
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, apperror.BadRequest("Tanggal harus YYYY-MM-DD")
		}
	}
	return s.Repo.ListAttendance(ctx, date)
}
