package entity

import (
	catalog "mpp-be-consent/internal/catalog/entity"
	"time"
)

type Layanan struct {
	ID     string  `json:"id"`
	Nama   string  `json:"layanan"`
	Durasi *string `json:"estimasiDurasi"`
}
type Jenis struct {
	ID      string             `json:"id"`
	Nama    string             `json:"jenisLayanan"`
	Kuota   int                `json:"kuota"`
	Jadwal  []catalog.Schedule `json:"jadwal"`
	Layanan []Layanan          `json:"layanan"`
}
type Kalender struct {
	KodeIPP string  `json:"kodeIpp"`
	IPP     string  `json:"ipp"`
	Jenis   []Jenis `json:"jenisLayanan"`
}
type Libur struct {
	KodeIPP    *string `json:"kodeIpp"`
	Keterangan string  `json:"keterangan"`
}
type KetersediaanJenis struct {
	Jenis
	Terpakai  int    `json:"kuotaTerpakai"`
	Sisa      int    `json:"sisaKuota"`
	Available bool   `json:"available"`
	Alasan    string `json:"alasan"`
}
type Ketersediaan struct {
	KodeIPP   string              `json:"kodeIpp"`
	IPP       string              `json:"ipp"`
	Tanggal   string              `json:"tanggal"`
	Hari      string              `json:"hari"`
	Available bool                `json:"available"`
	HariLibur []Libur             `json:"hariLibur"`
	Jenis     []KetersediaanJenis `json:"jenisLayanan"`
}

func Hari(t time.Time) string {
	return [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}[t.Weekday()]
}

// Evaluate is shared by date checks and the transactional registration guard.
func Evaluate(j Jenis, date, now time.Time, libur bool, used int) KetersediaanJenis {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	date = date.In(loc)
	now = now.In(loc)
	visitDay, today := date.Format("2006-01-02"), now.Format("2006-01-02")
	clock := now.Format("15:04")
	out := KetersediaanJenis{Jenis: j, Terpakai: used, Sisa: max(0, j.Kuota-used)}
	switch {
	case visitDay < today:
		out.Alasan = "TANGGAL_SUDAH_LEWAT"
	case libur:
		out.Alasan = "HARI_LIBUR"
	case len(j.Layanan) == 0:
		out.Alasan = "LAYANAN_TIDAK_TERSEDIA"
	default:
		for _, s := range j.Jadwal {
			if s.Hari != Hari(date) {
				continue
			}
			if visitDay == today {
				switch {
				case clock < s.JamBuka:
					out.Alasan = "JAM_LAYANAN_BELUM_BUKA"
					return out
				case clock >= s.JamTutup:
					out.Alasan = "JAM_LAYANAN_SUDAH_TUTUP"
					return out
				}
			}
			if out.Sisa == 0 {
				out.Alasan = "KUOTA_HABIS"
				return out
			}
			out.Available = true
			out.Alasan = "TERSEDIA"
			return out
		}
		out.Alasan = "TIDAK_ADA_JADWAL"
	}
	return out
}
