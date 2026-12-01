package entity

import "time"

type ServiceType struct {
	NamaIPP          string     `json:"-"`
	ID               string     `json:"id"`
	KodeIPP          string     `json:"kode_ipp"`
	KodeGerai        string     `json:"kode_gerai"`
	Nama             string     `json:"jenis_layanan"`
	Kuota            int        `json:"kuota"`
	Status           string     `json:"status"`
	StatusVerifikasi string     `json:"-"`
	Catatan          *string    `json:"catatan"`
	Jadwal           []Schedule `json:"jadwal"`
}

// TypeInput replaces all editable fields; ID and status are server-owned.
type TypeInput struct {
	KodeIPP   string      `json:"kode_ipp"`
	KodeGerai string      `json:"kode_gerai"`
	Nama      string      `json:"jenis_layanan"`
	Kuota     *int        `json:"kuota"`
	Catatan   *string     `json:"catatan"`
	Jadwal    *[]Schedule `json:"jadwal"`
}

// ScheduleStatus uses opening-inclusive and closing-exclusive Jakarta wall time.
func ScheduleStatus(items []Schedule, now time.Time) string {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now = now.In(loc)
	day := int(now.Weekday())
	if day == 0 {
		day = 7
	}
	clock := now.Hour()*60 + now.Minute()
	for _, v := range items {
		if DayOrder(v.Hari) != day {
			continue
		}
		open, e1 := time.Parse("15:04", v.JamBuka)
		close, e2 := time.Parse("15:04", v.JamTutup)
		if e1 == nil && e2 == nil && clock >= open.Hour()*60+open.Minute() && clock < close.Hour()*60+close.Minute() {
			return "aktif"
		}
	}
	return "nonaktif"
}
