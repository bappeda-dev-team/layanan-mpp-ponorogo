package service

import (
	"context"
	"encoding/json"
	identity "mpp-be-consent/internal/auth/entity"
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
func (*memory) FindByManualCode(context.Context, string, string) (entity.Registration, error) {
	return entity.Registration{}, nil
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

func (m *memory) Cancel(context.Context, string, identity.Principal) (entity.Registration, error) {
	return entity.Registration{}, ErrNotFound
}

func TestCreateWithCompleteApplicant(t *testing.T) {
	m := &memory{}
	s := Service{Repo: m, Now: func() time.Time { return time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC) }}
	applicant := entity.Applicant{
		Nama: "Pemohon Dummy", Alamat: "Alamat dummy", Email: "pemohon@example.com",
		NIK: "0000000000000001", JenisKelamin: "L", TempatLahir: "Madiun",
		TanggalLahir: "1998-04-07", NomorTelepon: "081234567890",
	}
	request := entity.Request{Pemohon: applicant, Tanggal: "2026-11-14", Layanan: []string{"ktp", "kk"}}
	out, err := s.Create(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	var stored entity.Registration
	if err := json.Unmarshal(m.saved[0].Snapshot, &stored); err != nil {
		t.Fatal(err)
	}
	if !validManualCode(out.ManualCode) || out.ManualCode != stored.ManualCode {
		t.Fatal("manual code must be valid and preserved in the snapshot")
	}
	if out.Status != "booked" || stored.Status != "booked" {
		t.Fatal("new registration must be booked")
	}
	if out.Pemohon != applicant || stored.Pemohon != applicant {
		t.Fatal("complete applicant was not preserved")
	}
	for _, nik := range []string{"", "123", "000000000000000a"} {
		request.Pemohon.NIK = nik
		if _, err := s.Create(context.Background(), request); err != ErrInvalid {
			t.Fatalf("expected validation error for NIK %q, got %v", nik, err)
		}
	}
}
