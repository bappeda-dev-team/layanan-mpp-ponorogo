package entity

type LoketInput struct {
	KodeGerai string `json:"kode_gerai"`
	Nomor     string `json:"nomor_loket"`
}

type Loket struct {
	ID        string `json:"-"`
	KodeIPP   string `json:"-"`
	NamaIPP   string `json:"namaIpp"`
	KodeGerai string `json:"kodeGerai"`
	Nomor     string `json:"nomorLoket"`
}
