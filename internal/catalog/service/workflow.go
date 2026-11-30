package service

import (
	"context"
	"encoding/json"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/catalog/entity"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type WorkflowRepository interface {
	VerificationList(context.Context, string, string) (json.RawMessage, error)
	VerifyType(context.Context, string, string, string, time.Time) (json.RawMessage, error)
	Manage(context.Context) (json.RawMessage, error)
	Submissions(context.Context) (json.RawMessage, error)
	Submit(context.Context, string, string, time.Time) (json.RawMessage, error)
	Review(context.Context, string, string, string, time.Time) (json.RawMessage, error)
	CreateService(context.Context, string, entity.ServiceInput) (json.RawMessage, error)
	UpdateService(context.Context, string, entity.ServiceInput) (json.RawMessage, error)
	DeleteService(context.Context, string) error
}
type WorkflowService struct {
	Repo WorkflowRepository
	Now  func() time.Time
}

func (s WorkflowService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
func normalize(v entity.ServiceInput) (entity.ServiceInput, error) {
	v.Nama = strings.TrimSpace(v.Nama)
	v.Deskripsi = strings.TrimSpace(v.Deskripsi)
	if v.JenisID == "" || v.Nama == "" || len(v.Nama) > 255 || len(v.Deskripsi) > 4000 || (v.Estimasi != nil && *v.Estimasi < 0) {
		return v, apperror.BadRequest("Jenis, nama layanan, deskripsi atau estimasi tidak valid")
	}
	for _, field := range []*json.RawMessage{&v.Persyaratan, &v.Standar} {
		if len(*field) == 0 {
			*field = json.RawMessage(`{}`)
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(*field, &object); err != nil || object == nil {
			return v, apperror.BadRequest("Persyaratan dan standar pelayanan harus object JSON")
		}
	}
	if v.Aktif == nil {
		active := true
		v.Aktif = &active
	}
	return v, nil
}
func (s WorkflowService) CreateService(ctx context.Context, req entity.CreateServiceInput) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	active := true
	v, err := normalize(entity.ServiceInput{JenisID: req.JenisID, Nama: req.Nama, Deskripsi: req.Deskripsi, Estimasi: req.Estimasi, Persyaratan: req.Persyaratan, Standar: req.Standar, Aktif: &active})
	if err != nil {
		return nil, err
	}
	key, err := opaque.Generate()
	if err != nil {
		return nil, err
	}
	return s.Repo.CreateService(ctx, key, v)
}
func (s WorkflowService) UpdateService(ctx context.Context, key string, v entity.ServiceInput) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	v, err := normalize(v)
	if err != nil {
		return nil, err
	}
	return s.Repo.UpdateService(ctx, key, v)
}
func (s WorkflowService) Submit(ctx context.Context, key string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.AdminIPP); err != nil {
		return nil, err
	}
	submission, err := opaque.Generate()
	if err != nil {
		return nil, err
	}
	return s.Repo.Submit(ctx, key, submission, s.now())
}
func (s WorkflowService) Review(ctx context.Context, key, decision, note string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	note = strings.TrimSpace(note)
	if (decision != "approved" && decision != "rejected") || len(note) > 4000 || (decision == "rejected" && note == "") {
		return nil, apperror.Validation(map[string]string{"catatan": "Alasan wajib untuk reject; maksimal 4000 byte"})
	}
	return s.Repo.Review(ctx, key, decision, note, s.now())
}

// VerifyType reviews the current pending submission for a jenis-layanan ID.
func (s WorkflowService) VerifyType(ctx context.Context, key, state, note string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	key = strings.TrimSpace(key)
	note = strings.TrimSpace(note)
	fields := map[string]string{}
	if key == "" {
		fields["id"] = "ID jenis layanan wajib diisi"
	}
	if state != "approved" && state != "rejected" {
		fields["status_verifikasi"] = "Harus approved atau rejected"
	}
	if len(note) > 4000 || (state == "rejected" && note == "") {
		fields["catatan"] = "Wajib untuk rejected; maksimal 4000 byte"
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	if state == "approved" {
		note = ""
	}
	return s.Repo.VerifyType(ctx, key, state, note, s.now())
}

func (s WorkflowService) VerificationList(ctx context.Context, code, status string) (json.RawMessage, error) {
	if _, err := id.Require(ctx, id.SuperAdmin); err != nil {
		return nil, err
	}
	code = strings.TrimSpace(code)
	if len(code) > 100 {
		return nil, apperror.BadRequest("kode_ipp maksimal 100 byte")
	}
	switch status {
	case "":
		status = "pending"
	case "draft", "pending", "approved", "rejected":
	default:
		return nil, apperror.BadRequest("status harus draft, pending, approved, atau rejected")
	}
	return s.Repo.VerificationList(ctx, code, status)
}
