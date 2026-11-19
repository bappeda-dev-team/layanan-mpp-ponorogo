package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	le "mpp-be-consent/internal/loket/entity"
	pe "mpp-be-consent/internal/pegawai/entity"
	se "mpp-be-consent/internal/shiftpenugasan/entity"
	"mpp-be-consent/migrations"
	"mpp-be-consent/pkg/apperror"
)

func TestWeeklyAssignmentLoginAndAttendance(t *testing.T) {
	s := setup(t)
	work := newWorkforceServices(s.db)
	ctx := actorCtx(s.admin)
	op, err := work.CreateEmployee(ctx, pe.OperatorInput{Nama: "Weekly operator", Email: "weekly@mpp.local", Password: "123"})
	if err != nil {
		t.Fatal(err)
	}
	loket, err := work.CreateLoket(ctx, le.LoketInput{KodeGerai: "G01", Nomor: "W1"})
	if err != nil {
		t.Fatal(err)
	}
	shift, err := work.CreateShift(ctx, se.ShiftInput{Nama: "Weekly night", Mulai: "20:00", Selesai: "04:00"})
	if err != nil {
		t.Fatal(err)
	}
	for _, days := range [][]string{nil, {}, {"Senin", "Senin"}, {"Monday"}, {"senin"}} {
		_, err = work.Assign(ctx, se.AssignmentInput{PegawaiID: op.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: days})
		var invalid *apperror.Error
		if !errors.As(err, &invalid) || invalid.Status != 400 {
			t.Fatalf("invalid days %v: %v", days, err)
		}
	}
	rule, err := work.Assign(ctx, se.AssignmentInput{PegawaiID: op.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: []string{"Senin", "Rabu"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		at      string
		allowed bool
	}{
		{"2026-11-16T19:59:59+07:00", false},
		{"2026-11-16T20:00:00+07:00", true},
		{"2026-11-17T02:00:00+07:00", true},
		{"2026-11-17T04:00:00+07:00", false},
		{"2026-11-17T21:00:00+07:00", false},
		{"2026-11-18T21:00:00+07:00", true},
		{"2026-11-23T21:00:00+07:00", true},
	} {
		s.now, err = time.Parse(time.RFC3339, tc.at)
		if err != nil {
			t.Fatal(err)
		}
		result, err := s.serviceLogin(context.Background(), op.Email, "123", "weekly-client")
		if tc.allowed {
			if err != nil {
				t.Fatalf("%s: %v", tc.at, err)
			}
			if result.Operator == nil {
				t.Fatal("missing occurrence details")
			}
		} else {
			var known *apperror.Error
			if !errors.As(err, &known) || known.Status != 403 {
				t.Fatalf("%s: want 403 got %v", tc.at, err)
			}
		}
	}
	var count int
	if err = s.db.Get(&count, "SELECT count(*) FROM absensi"); err != nil || count != 3 {
		t.Fatalf("attendance must be per occurrence: %d %v", count, err)
	}
	// An overlapping day rolls back the complete request, including its non-overlapping day.
	_, err = work.Assign(ctx, se.AssignmentInput{PegawaiID: op.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: []string{"Jumat", "Senin"}})
	var known *apperror.Error
	if !errors.As(err, &known) || known.Status != 409 {
		t.Fatalf("want weekly overlap conflict: %v", err)
	}
	if err = s.db.Get(&count, "SELECT count(*) FROM penugasan_mingguan"); err != nil || count != 1 {
		t.Fatal("partial schedule inserted", count, err)
	}
	// Convert a legacy dated assignment, retaining its original occurrence and attendance.
	if _, err = s.db.Exec("INSERT INTO penugasan_operator(id,kode_ipp,pegawai_id,loket_id,shift_id,tanggal,mulai_at,selesai_at) VALUES('legacy-weekly','2.12.01',$1,$2,$3,'2026-11-20','2026-11-20T20:00:00+07','2026-11-21T04:00:00+07')", op.ID, loket.ID, shift.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("INSERT INTO absensi(id,penugasan_id,jam_masuk) VALUES('legacy-attendance','legacy-weekly','2026-11-20T20:01:00+07')"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = migrations.Apply(ctx, s.db, "020_weekly_assignments.sql"); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.db.Get(&count, "SELECT count(*) FROM penugasan_mingguan WHERE id='legacy-weekly' AND hari=ARRAY[5]"); err != nil || count != 1 {
		t.Fatal("legacy conversion failed", count, err)
	}
	if err = s.db.Get(&count, "SELECT count(*) FROM absensi WHERE id='legacy-attendance'"); err != nil || count != 1 {
		t.Fatal("legacy attendance lost", err)
	}
	s.now, _ = time.Parse(time.RFC3339, "2026-11-27T21:00:00+07:00")
	if _, err = s.serviceLogin(context.Background(), op.Email, "123", "weekly-client"); err != nil {
		t.Fatal("converted assignment did not repeat", err)
	}
	if _, err = s.db.Exec("UPDATE penugasan_mingguan SET aktif=false WHERE id=$1", rule.ID); err != nil {
		t.Fatal(err)
	}
	s.now, _ = time.Parse(time.RFC3339, "2026-11-30T21:00:00+07:00")
	if _, err = s.serviceLogin(context.Background(), op.Email, "123", "weekly-client"); err == nil {
		t.Fatal("disabled weekly rule permitted login")
	}
}
