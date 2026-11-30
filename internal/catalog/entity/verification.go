package entity

import "time"

// VerificationSummary is the summary shown in the Super Admin review list.
type VerificationSummary struct {
	KodeIPP        string     `json:"kodeIpp"`
	NamaIPP        string     `json:"namaIpp"`
	JenisLayanan   string     `json:"jenisLayanan"`
	KuotaHarian    int        `json:"kuotaHarian"`
	Revision       int64      `json:"revision"`
	JenisLayananID string     `json:"jenisLayananId"`
	SubmittedAt    *time.Time `json:"submittedAt"`
	Status         string     `json:"statusVerifikasi"`
}
