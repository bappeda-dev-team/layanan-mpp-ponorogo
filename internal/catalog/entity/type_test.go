package entity

import (
	"testing"
	"time"
)

func TestScheduleStatusJakarta(t *testing.T) {
	schedule := []Schedule{{Hari: "Senin", JamBuka: "08:00", JamTutup: "15:00"}}
	for _, tt := range []struct{ at, want string }{{"2026-11-16T00:59:59Z", "nonaktif"}, {"2026-11-16T01:00:00Z", "aktif"}, {"2026-11-16T07:59:59Z", "aktif"}, {"2026-11-16T08:00:00Z", "nonaktif"}, {"2026-11-17T01:00:00Z", "nonaktif"}} {
		now, _ := time.Parse(time.RFC3339, tt.at)
		if got := ScheduleStatus(schedule, now); got != tt.want {
			t.Fatalf("%s got %s want %s", tt.at, got, tt.want)
		}
	}
	if ScheduleStatus(nil, time.Now()) != "nonaktif" {
		t.Fatal("empty schedule must be nonaktif")
	}
}
