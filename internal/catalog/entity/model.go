package entity

type Schedule struct {
	Hari     string `json:"hari"`
	JamBuka  string `json:"jam_buka"`
	JamTutup string `json:"jam_tutup"`
}
type Standard struct {
	Persyaratan          string `json:"persyaratan"`
	Tatacara             string `json:"tatacara"`
	WaktuPenyelesaian    string `json:"waktu_penyelesaian"`
	Biaya                string `json:"biaya"`
	ProdukLayanan        string `json:"produk_layanan"`
	PengelolaanPengaduan string `json:"pengelolaan_pengaduan"`
	DasarHukum           string `json:"dasar_hukum"`
	SaranaPrasarana      string `json:"sarana_prasarana"`
	KompetensiPelaksana  string `json:"kompetensi_pelaksana"`
	PengawasanInternal   string `json:"pengawasan_internal"`
	JumlahPelaksana      string `json:"jumlah_pelaksana"`
	JaminanPelayanan     string `json:"jaminan_pelayanan"`
	JaminanKeamanan      string `json:"jaminan_keamanan_keselamatan"`
	EvaluasiKinerja      string `json:"evaluasi_kinerja"`
	Sumber               string `json:"sumber,omitempty"`
}

// DayOrder returns ISO weekday order for canonical Indonesian day names.
func DayOrder(day string) int {
	for i, v := range []string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"} {
		if v == day {
			return i + 1
		}
	}
	return 0
}
