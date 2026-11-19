package entity

import (
	catalog "mpp-be-consent/internal/catalog/entity"
	"testing"
	"time"
)

func TestEvaluate(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	date := time.Date(2026, 11, 16, 0, 0, 0, 0, loc)
	j := Jenis{Kuota: 2, Layanan: []Layanan{{ID: "x"}}, Jadwal: []catalog.Schedule{{Hari: "Senin", JamBuka: "08:00", JamTutup: "15:00"}}}
	for _, tc := range []struct {
		name  string
		now   time.Time
		libur bool
		used  int
		want  string
	}{
		{"before open", date.Add(8*time.Hour - time.Second), false, 0, "JAM_LAYANAN_BELUM_BUKA"},
		{"opening boundary", date.Add(8 * time.Hour).UTC(), false, 0, "TERSEDIA"},
		{"before closing", date.Add(15*time.Hour - time.Second), false, 0, "TERSEDIA"},
		{"closing boundary", date.Add(15 * time.Hour), false, 0, "JAM_LAYANAN_SUDAH_TUTUP"},
		{"future date", date.AddDate(0, 0, -1), false, 0, "TERSEDIA"},
		{"holiday", date, true, 0, "HARI_LIBUR"},
		{"full", date.Add(8 * time.Hour), false, 2, "KUOTA_HABIS"},
		{"over quota", date.Add(8 * time.Hour), false, 3, "KUOTA_HABIS"},
		{"past", date.AddDate(0, 0, 1), false, 0, "TANGGAL_SUDAH_LEWAT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := Evaluate(j, date, tc.now, tc.libur, tc.used)
			if out.Alasan != tc.want || out.Available != (tc.want == "TERSEDIA") || out.Sisa < 0 {
				t.Fatal(out)
			}
		})
	}
	out := Evaluate(j, date.AddDate(0, 0, 1), date, false, 0)
	if out.Alasan != "TIDAK_ADA_JADWAL" {
		t.Fatal(out)
	}
	j.Layanan = nil
	if Evaluate(j, date, date, false, 0).Alasan != "LAYANAN_TIDAK_TERSEDIA" {
		t.Fatal("inactive service availability")
	}
}
