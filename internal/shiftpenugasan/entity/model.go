package entity

type ShiftDaysInput struct {
	Hari string `json:"hari"`
}

type ShiftDays struct {
	ID string `json:"id"`
	ShiftDaysInput
}

type ShiftInput struct {
	ShiftHariID string `json:"-"`
	Nama        string `json:"nama"`
	Mulai       string `json:"jam_mulai"`
	Selesai     string `json:"jam_selesai"`
}

type AssignmentInput struct {
	PegawaiID   string   `json:"pegawai_id"`
	LoketID     string   `json:"loket_id"`
	ShiftID     string   `json:"shift_id"`
	ShiftHariID string   `json:"shift_hari_id,omitempty"`
	Hari        []string `json:"hari,omitempty"`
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
}

var Days = [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
