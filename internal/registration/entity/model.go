package entity

import (
	"encoding/json"
	"time"
)

type Applicant struct {
	Nama         string `json:"nama"`
	Alamat       string `json:"alamat"`
	Email        string `json:"email,omitempty"`
	NIK          string `json:"nik,omitempty"`
	JenisKelamin string `json:"jenis_kelamin,omitempty"`
	TempatLahir  string `json:"tempat_lahir,omitempty"`
	TanggalLahir string `json:"tanggal_lahir,omitempty"`
	NomorTelepon string `json:"nomor_telepon,omitempty"`
	Telepon      string `json:"telepon,omitempty"`
}
type Request struct {
	Pemohon Applicant `json:"pemohon"`
	Tanggal string    `json:"tanggal_kunjungan"`
	Layanan []string  `json:"layanan_ids"`
}
type Service struct {
	Singkatan      *string `json:"-" db:"singkatan"`
	Revision       int64   `json:"-" db:"revision"`
	KodeIPP        string  `json:"kode_ipp" db:"kode_ipp"`
	Logo           *string `json:"logo_img" db:"logo_img"`
	KodeGerai      string  `json:"kode_gerai" db:"kode_gerai"`
	StatusJenis    string  `json:"status_jenis" db:"status_jenis"`
	Catatan        *string `json:"catatan" db:"catatan"`
	Deskripsi      string  `json:"deskripsi" db:"deskripsi"`
	EstimasiDurasi *int    `json:"estimasi_durasi" db:"estimasi_durasi"`
	IsAktif        bool    `json:"is_aktif" db:"is_aktif"`

	Jadwal      json.RawMessage `json:"jadwal" db:"jadwal"`
	Standar     json.RawMessage `json:"standar_pelayanan" db:"standar_pelayanan"`
	ID          string          `json:"id" db:"id"`
	Nama        string          `json:"layanan" db:"nama"`
	JenisID     string          `json:"jenis_id" db:"jenis_id"`
	Jenis       string          `json:"jenis_layanan" db:"jenis"`
	IPPID       string          `json:"-" db:"ipp_id"`
	IPP         string          `json:"ipp" db:"ipp"`
	Persyaratan json.RawMessage `json:"persyaratan" db:"persyaratan"`
}
type Registration struct {
	ManualCode string    `json:"manual_code,omitempty"`
	ID         string    `json:"id"`
	Pemohon    Applicant `json:"pemohon"`
	Tanggal    string    `json:"tanggal_kunjungan"`
	Layanan    []Service `json:"layanan"`
	Status     string    `json:"status"`
	Nomor      *string   `json:"nomor_antrean"`
	CreatedAt  string    `json:"created_at"`
}
type Created struct {
	Registration
	BarcodeToken  string `json:"barcode_token"`
	BarcodeFormat string `json:"barcode_format"`
}
type Stored struct {
	UserID   *string
	Selected []Service
	Now      time.Time
	ID       string
	Hash     string
	Snapshot json.RawMessage
}
