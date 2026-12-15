package entity

import "encoding/json"

type CreateServiceInput struct {
	JenisID     string          `json:"jenis_id"`
	Nama        string          `json:"layanan"`
	Deskripsi   string          `json:"deskripsi"`
	Estimasi    *string         `json:"estimasi_durasi"`
	Persyaratan json.RawMessage `json:"persyaratan"`
	Standar     json.RawMessage `json:"standar_pelayanan"`
}

type ServiceInput struct {
	JenisID     string          `json:"jenis_id"`
	Nama        string          `json:"layanan"`
	Deskripsi   string          `json:"deskripsi"`
	Estimasi    *string         `json:"estimasi_durasi"`
	Persyaratan json.RawMessage `json:"persyaratan"`
	Standar     json.RawMessage `json:"standar_pelayanan"`
	Aktif       *bool           `json:"is_aktif"`
}
type IPP struct {
	Singkatan *string `json:"singkatan"`
	KodeGerai *string `json:"kode_gerai"`
	ID        string  `json:"id"`
	Kode      string  `json:"kode_ipp"`
	Nama      string  `json:"ipp"`
	Logo      *string `json:"logo_img"`
}

type CreateIPPInput struct {
	Singkatan *string `json:"singkatan"`
	Kode      string  `json:"kode_ipp"`
	Nama      string  `json:"ipp"`
	KodeGerai *string `json:"kode_gerai"`
	Logo      *string `json:"logo_img"`
}
