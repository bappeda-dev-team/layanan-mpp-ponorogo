package service

import (
	"context"
	"mpp-be-consent/internal/registration/entity"
	"testing"
	"time"
)

type memory struct{ saved []entity.Stored }

func (m *memory) Catalog(context.Context) ([]entity.Service, error) {
	return []entity.Service{{ID: "ktp", JenisID: "kependudukan", IPPID: "dukcapil"}, {ID: "kk", JenisID: "kependudukan", IPPID: "dukcapil"}, {ID: "pajak", JenisID: "pajak", IPPID: "samsat"}}, nil
}
func (m *memory) Save(_ context.Context, s entity.Stored) error {
	m.saved = append(m.saved, s)
	return nil
}
func (m *memory) Find(context.Context, string) (entity.Registration, error) {
	return entity.Registration{}, ErrNotFound
}
func TestCreateValidationAndSnapshot(t *testing.T) {
	m := &memory{}
	s := Service{Repo: m, Now: func() time.Time { return time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC) }}
	r := entity.Request{Pemohon: entity.Applicant{Nama: "Pemohon Dummy", NIK: "0000000000000001"}, Tanggal: "2026-11-14", Layanan: []string{"ktp", "kk", "pajak"}}
	out, err := s.Create(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Layanan) != 3 || out.Nomor != nil || Hash(out.BarcodeToken) != m.saved[0].Hash {
		t.Fatal("invalid barcode snapshot")
	}
	for _, ids := range [][]string{{"ktp", "ktp"}, {"unknown"}, {}} {
		r.Layanan = ids
		if _, err = s.Create(context.Background(), r); err != ErrInvalid {
			t.Fatal("expected validation error")
		}
	}
	if len(m.saved) != 1 {
		t.Fatal("invalid input was persisted")
	}
}

func (m *memory) Cancel(context.Context, string) (entity.Registration, error) {
	return entity.Registration{}, ErrNotFound
}
