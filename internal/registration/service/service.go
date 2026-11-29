package service

import (
	"context"
	"encoding/json"
	"errors"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/registration/entity"
	"mpp-be-consent/pkg/apperror"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

var ErrInvalid = errors.New("INVALID_REQUEST")
var ErrNotFound = errors.New("NOT_FOUND")
var ErrManualCodeCollision = errors.New("manual booking code already exists")

type Repository interface {
	Catalog(context.Context) ([]entity.Service, error)
	Save(context.Context, entity.Stored) error
	Find(context.Context, string) (entity.Registration, error)
	FindByManualCode(context.Context, string, string) (entity.Registration, error)
	Cancel(context.Context, string, identity.Principal) (entity.Registration, error)
}
type Service struct {
	Repo Repository
	Now  func() time.Time
}

func (s Service) Create(ctx context.Context, r entity.Request) (entity.Created, error) {
	var out entity.Created
	r.Pemohon.Nama = strings.TrimSpace(r.Pemohon.Nama)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if !validApplicant(r.Pemohon, s.Now().In(loc)) || len(r.Layanan) == 0 || len(r.Layanan) > 50 {
		return out, ErrInvalid
	}
	date, err := time.ParseInLocation("2006-01-02", r.Tanggal, loc)
	if err != nil || date.Format("2006-01-02") < s.Now().In(loc).Format("2006-01-02") {
		return out, ErrInvalid
	}
	catalog, err := s.Repo.Catalog(identity.Public(ctx))
	if err != nil {
		return out, err
	}
	selected := []entity.Service{}
	seen := map[string]bool{}
	for _, id := range r.Layanan {
		if seen[id] {
			return out, ErrInvalid
		}
		seen[id] = true
		found := false
		for _, v := range catalog {
			if v.ID == id {
				selected = append(selected, v)
				found = true
				break
			}
		}
		if !found {
			return out, ErrInvalid
		}
	}
	token := Token()
	out = entity.Created{Registration: entity.Registration{ID: Token(), Pemohon: r.Pemohon, Tanggal: r.Tanggal, Layanan: selected, Status: "booked", CreatedAt: s.Now().UTC().Format(time.RFC3339)}, BarcodeToken: token, BarcodeFormat: "CODE_128"}
	var userID *string
	if actor, ok := identity.FromContext(ctx); ok && actor.Role == identity.Masyarakat {
		value := actor.ID
		userID = &value
	}
	for range 5 {
		out.ManualCode, err = newManualCode()
		if err != nil {
			return entity.Created{}, err
		}
		payload, err := json.Marshal(out.Registration)
		if err != nil {
			return entity.Created{}, err
		}
		err = s.Repo.Save(ctx, entity.Stored{UserID: userID, ID: out.ID, Hash: Hash(token), Snapshot: payload, Selected: selected, Now: s.Now()})
		if !errors.Is(err, ErrManualCodeCollision) {
			return out, err
		}
	}
	return entity.Created{}, ErrManualCodeCollision
}
func (s Service) Scan(ctx context.Context, token string) (entity.Registration, error) {
	if len(token) != 48 || strings.Trim(token, "0123456789abcdef") != "" {
		return entity.Registration{}, ErrInvalid
	}
	return s.Repo.Find(ctx, Hash(token))
}

func (s Service) ScanManual(ctx context.Context, input string) (entity.Registration, error) {
	actor, ok := identity.FromContext(ctx)
	if !ok {
		return entity.Registration{}, apperror.Unauthorized("Login petugas diperlukan untuk mencari kode manual")
	}
	scope := ""
	switch actor.Role {
	case identity.SuperAdmin:
	case identity.AdminIPP, identity.Operator:
		if actor.KodeIPP == nil || *actor.KodeIPP == "" {
			return entity.Registration{}, apperror.Forbidden("Akun petugas belum terhubung ke IPP")
		}
		scope = *actor.KodeIPP
	default:
		return entity.Registration{}, apperror.Forbidden("Kode manual hanya dapat dicari oleh petugas")
	}
	code := strings.ToUpper(strings.TrimSpace(input))
	if !validManualCode(code) {
		return entity.Registration{}, apperror.BadRequest("Kode manual harus berisi 8 karakter kombinasi huruf dan angka")
	}
	return s.Repo.FindByManualCode(ctx, code, scope)
}

func (s Service) Cancel(ctx context.Context, input string) (entity.Registration, error) {
	actor, ok := identity.FromContext(ctx)
	if !ok {
		return entity.Registration{}, apperror.Unauthorized("Login diperlukan untuk membatalkan pendaftaran")
	}
	code := strings.ToUpper(strings.TrimSpace(input))
	if !validManualCode(code) {
		return entity.Registration{}, apperror.BadRequest("Kode manual harus berisi 8 karakter kombinasi huruf dan angka")
	}
	return s.Repo.Cancel(ctx, code, actor)
}

var phoneNumber = regexp.MustCompile(`^\+?[0-9]{8,15}$`)

func validApplicant(p entity.Applicant, now time.Time) bool {
	if p.Nama == "" || len(p.Nama) > 150 || len(p.Alamat) > 1000 {
		return false
	}
	if p.Email == "" && p.JenisKelamin == "" && p.TempatLahir == "" && p.TanggalLahir == "" && p.NomorTelepon == "" {
		return len(p.NIK) == 16 && strings.Trim(p.NIK, "0123456789") == "" && len(p.Telepon) <= 30
	}
	email, emailErr := mail.ParseAddress(p.Email)
	birth, birthErr := time.ParseInLocation("2006-01-02", p.TanggalLahir, now.Location())
	return p.Telepon == "" &&
		len(p.NIK) == 16 && strings.Trim(p.NIK, "0123456789") == "" &&
		emailErr == nil && email.Address == p.Email && len(p.Email) <= 254 &&
		strings.TrimSpace(p.Alamat) != "" && strings.TrimSpace(p.TempatLahir) != "" && len(p.TempatLahir) <= 150 &&
		(p.JenisKelamin == "L" || p.JenisKelamin == "P") &&
		birthErr == nil && birth.Year() > 0 && !birth.After(now) && phoneNumber.MatchString(p.NomorTelepon)
}
