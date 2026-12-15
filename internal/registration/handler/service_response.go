package handler

import (
	"encoding/json"

	"mpp-be-consent/internal/registration/entity"
)

type serviceByTypeResponse struct {
	ID             string          `json:"id"`
	KodeIPP        string          `json:"kodeIpp"`
	IPP            string          `json:"ipp"`
	Singkatan      *string         `json:"singkatan"`
	LogoImg        *string         `json:"logoImg"`
	KodeGerai      string          `json:"kodeGerai"`
	StatusJenis    string          `json:"statusJenis"`
	Layanan        string          `json:"layanan"`
	Deskripsi      string          `json:"deskripsi"`
	EstimasiDurasi *string         `json:"estimasiDurasi"`
	IsAktif        bool            `json:"isAktif"`
	Persyaratan    json.RawMessage `json:"persyaratan"`
	Jadwal         json.RawMessage `json:"jadwal"`
	Standar        json.RawMessage `json:"standarPelayanan"`
}

func serviceByType(s entity.Service) serviceByTypeResponse {
	return serviceByTypeResponse{
		ID:      s.ID,
		KodeIPP: s.KodeIPP, IPP: s.IPP, Singkatan: s.Singkatan, LogoImg: s.Logo,
		KodeGerai: s.KodeGerai, StatusJenis: s.StatusJenis, Layanan: s.Nama,
		Deskripsi: s.Deskripsi, EstimasiDurasi: s.EstimasiDurasi, IsAktif: s.IsAktif,
		Persyaratan: s.Persyaratan, Jadwal: s.Jadwal, Standar: s.Standar,
	}
}
