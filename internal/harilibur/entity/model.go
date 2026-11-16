package entity

type Input struct {
	Tanggal    string  `json:"tanggal"`
	KodeIPP    *string `json:"kode_ipp"`
	Keterangan string  `json:"keterangan"`
}
type HariLibur struct {
	ID         string  `json:"id"`
	Tanggal    string  `json:"tanggal"`
	KodeIPP    *string `json:"kodeIpp"`
	Keterangan string  `json:"keterangan"`
}
