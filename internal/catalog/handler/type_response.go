package handler

import "mpp-be-consent/internal/catalog/entity"

// TypeResponse defines public fields independently from database and input models.
type TypeResponse struct {
	ID           string            `json:"id"`
	JenisLayanan string            `json:"jenisLayanan"`
	KodeGerai    string            `json:"kodeGerai"`
	NamaIPP      string            `json:"namaIpp"`
	Kuota        int               `json:"kuota"`
	Jadwal       []entity.Schedule `json:"jadwal"`
	Status       string            `json:"status"`
}

func typeResponse(v entity.ServiceType) TypeResponse {
	return TypeResponse{ID: v.ID, JenisLayanan: v.Nama, KodeGerai: v.KodeGerai, NamaIPP: v.NamaIPP, Kuota: v.Kuota, Jadwal: v.Jadwal, Status: v.Status}
}
func typeResponses(items []entity.ServiceType) []TypeResponse {
	out := make([]TypeResponse, 0, len(items))
	for _, v := range items {
		out = append(out, typeResponse(v))
	}
	return out
}
