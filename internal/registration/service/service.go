package service

import (
	"context"
	"encoding/json"
	"errors"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/registration/entity"
	"strings"
	"time"
)

var ErrInvalid = errors.New("INVALID_REQUEST")
var ErrNotFound = errors.New("NOT_FOUND")

type Repository interface {
	Catalog(context.Context) ([]entity.Service, error)
	Save(context.Context, entity.Stored) error
	Find(context.Context, string) (entity.Registration, error)
	Cancel(context.Context, string) (entity.Registration, error)
}
type Service struct {
	Repo Repository
	Now  func() time.Time
}

func (s Service) Create(ctx context.Context, r entity.Request) (entity.Created, error) {
	var out entity.Created
	r.Pemohon.Nama = strings.TrimSpace(r.Pemohon.Nama)
	if r.Pemohon.Nama == "" || len(r.Pemohon.Nama) > 150 || len(r.Pemohon.NIK) != 16 || strings.Trim(r.Pemohon.NIK, "0123456789") != "" || len(r.Pemohon.Telepon) > 30 || len(r.Pemohon.Alamat) > 1000 || len(r.Layanan) == 0 || len(r.Layanan) > 50 {
		return out, ErrInvalid
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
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
	out = entity.Created{Registration: entity.Registration{ID: Token(), Pemohon: r.Pemohon, Tanggal: r.Tanggal, Layanan: selected, Status: "booked_demo", CreatedAt: s.Now().UTC().Format(time.RFC3339), Mode: "development_dummy"}, BarcodeToken: token, BarcodeFormat: "CODE_128"}
	payload, err := json.Marshal(out.Registration)
	if err != nil {
		return entity.Created{}, err
	}
	var userID *string
	if actor, ok := identity.FromContext(ctx); ok && actor.Role == identity.Masyarakat {
		value := actor.ID
		userID = &value
	}
	err = s.Repo.Save(ctx, entity.Stored{UserID: userID, ID: out.ID, Hash: Hash(token), Snapshot: payload, Selected: selected, Now: s.Now()})
	return out, err
}
func (s Service) Scan(ctx context.Context, token string) (entity.Registration, error) {
	if len(token) != 48 || strings.Trim(token, "0123456789abcdef") != "" {
		return entity.Registration{}, ErrInvalid
	}
	return s.Repo.Find(ctx, Hash(token))
}

func (s Service) Cancel(ctx context.Context, token string) (entity.Registration, error) {
	if len(token) != 48 || strings.Trim(token, "0123456789abcdef") != "" {
		return entity.Registration{}, ErrInvalid
	}
	return s.Repo.Cancel(ctx, Hash(token))
}
