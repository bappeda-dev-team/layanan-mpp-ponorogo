package entity

import (
	"time"
)

type ShiftInput struct {
	Nama    string `json:"nama"`
	Mulai   string `json:"jam_mulai"`
	Selesai string `json:"jam_selesai"`
}

type AssignmentInput struct {
	PegawaiID string `json:"pegawai_id"`
	LoketID   string `json:"loket_id"`
	ShiftID   string `json:"shift_id"`
	Tanggal   string `json:"tanggal"`
}

type Shift struct {
	NamaIPP string `json:"-"`
	ID      string `json:"id"`
	KodeIPP string `json:"kode_ipp"`
	ShiftInput
}

type Assignment struct {
	NamaIPP     string `json:"-"`
	NamaPegawai string `json:"-"`
	NomorLoket  string `json:"-"`
	NamaShift   string `json:"-"`
	ID          string `json:"id"`
	KodeIPP     string `json:"kode_ipp"`
	AssignmentInput
	Mulai   time.Time `json:"mulai_at"`
	Selesai time.Time `json:"selesai_at"`
}
