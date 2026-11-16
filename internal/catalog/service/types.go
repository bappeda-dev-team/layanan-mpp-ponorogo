package service

import (
	"context"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

// TypeRepository is separate so existing schedule/standard adapters stay small.
type TypeRepository interface {
	GeraiForIPP(context.Context, string) (string, error)
	Types(context.Context, string) ([]entity.ServiceType, error)
	IPPs(context.Context) ([]entity.IPP, error)
	Type(context.Context, string) (entity.ServiceType, error)
	CreateType(context.Context, entity.ServiceType) error
	UpdateType(context.Context, string, entity.ServiceType) error
	DeleteType(context.Context, string) error
}
type TypeService struct {
	Repo TypeRepository
	Now  func() time.Time
}

func (s TypeService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
func (s TypeService) List(ctx context.Context, kode string) ([]entity.ServiceType, error) {
	out, err := s.Repo.Types(ctx, kode)
	if err != nil {
		return nil, err
	}
	now := s.now()
	for i := range out {
		out[i].Status = entity.ScheduleStatus(out[i].Jadwal, now)
	}
	return out, nil
}
func (s TypeService) Get(ctx context.Context, id string) (entity.ServiceType, error) {
	v, err := s.Repo.Type(ctx, id)
	if err == nil {
		v.Status = entity.ScheduleStatus(v.Jadwal, s.now())
	}
	return v, err
}
func input(v entity.TypeInput) (entity.ServiceType, error) {
	fields := map[string]string{}
	v.KodeIPP = strings.TrimSpace(v.KodeIPP)
	v.KodeGerai = strings.TrimSpace(v.KodeGerai)
	v.Nama = strings.TrimSpace(v.Nama)
	if v.KodeIPP == "" || len(v.KodeIPP) > 100 {
		fields["kode_ipp"] = "Wajib diisi, maksimal 100 byte"
	}
	if v.KodeGerai == "" || len(v.KodeGerai) > 100 {
		fields["kode_gerai"] = "Wajib diisi, maksimal 100 byte"
	}
	if v.Nama == "" || len(v.Nama) > 255 {
		fields["jenis_layanan"] = "Wajib diisi, maksimal 255 byte"
	}
	if v.Kuota == nil || *v.Kuota < 0 {
		fields["kuota"] = "Wajib diisi, minimal 0"
	}
	if v.Catatan != nil && len(*v.Catatan) > 4000 {
		fields["catatan"] = "Maksimal 4000 byte"
	}
	if v.Jadwal == nil {
		fields["jadwal"] = "Wajib berupa array; gunakan [] jika belum ada jadwal"
	}
	if len(fields) > 0 {
		return entity.ServiceType{}, apperror.Validation(fields)
	}
	if err := ValidateSchedules(*v.Jadwal); err != nil {
		return entity.ServiceType{}, err
	}
	return entity.ServiceType{KodeIPP: v.KodeIPP, KodeGerai: v.KodeGerai, Nama: v.Nama, Kuota: *v.Kuota, Catatan: v.Catatan, Jadwal: *v.Jadwal}, nil
}
func (s TypeService) Create(ctx context.Context, req entity.TypeInput) (entity.ServiceType, error) {
	actor, err := identity.Require(ctx, identity.AdminIPP)
	if err != nil {
		return entity.ServiceType{}, err
	}
	if actor.KodeIPP == nil || *actor.KodeIPP == "" {
		return entity.ServiceType{}, apperror.Forbidden("Scope IPP tidak valid")
	}
	if strings.TrimSpace(req.KodeIPP) == "" {
		return entity.ServiceType{}, apperror.Validation(map[string]string{"kode_ipp": "Wajib diisi"})
	}
	if strings.TrimSpace(req.KodeIPP) != *actor.KodeIPP {
		return entity.ServiceType{}, apperror.Forbidden("Tidak boleh membuat jenis layanan untuk IPP lain")
	}
	gerai, err := s.Repo.GeraiForIPP(ctx, *actor.KodeIPP)
	if err != nil {
		return entity.ServiceType{}, err
	}
	if strings.TrimSpace(req.KodeGerai) != "" && strings.TrimSpace(req.KodeGerai) != gerai {
		return entity.ServiceType{}, apperror.BadRequest("Kode gerai harus sesuai master IPP Anda")
	}
	req.KodeIPP = *actor.KodeIPP
	req.KodeGerai = gerai
	v, err := input(req)
	if err != nil {
		return v, err
	}
	key, err := opaque.GenerateBytes(16)
	if err != nil {
		return v, err
	}
	v.ID = key
	v.Status = entity.ScheduleStatus(v.Jadwal, s.now())
	err = s.Repo.CreateType(ctx, v)
	if err != nil {
		return v, err
	}
	return s.Get(ctx, v.ID)
}
func (s TypeService) Update(ctx context.Context, id string, req entity.TypeInput) (entity.ServiceType, error) {
	if _, err := identity.Require(ctx, identity.AdminIPP); err != nil {
		return entity.ServiceType{}, err
	}
	v, err := input(req)
	if err != nil {
		return v, err
	}
	v.ID = id
	v.Status = entity.ScheduleStatus(v.Jadwal, s.now())
	err = s.Repo.UpdateType(ctx, id, v)
	if err != nil {
		return v, err
	}
	return s.Get(ctx, id)
}
