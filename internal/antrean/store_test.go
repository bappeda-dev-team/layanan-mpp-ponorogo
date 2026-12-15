package antrean

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/testsupport"
)

func TestAntreanLoket(t *testing.T) {
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	now := time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC)
	const day = "2026-12-07"
	ctx := context.Background()
	store := Store{DB: db}
	router := gin.New()
	store.Register(router, func() time.Time { return now })

	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	super := testsupport.Actor(t, db, identity.SuperAdmin, "")
	exec("UPDATE instansi_perangkat_daerah SET kode_gerai='DK' WHERE kode_ipp='2.12.01'")
	exec("INSERT INTO shift(id,kode_ipp,nama,jam_mulai,jam_selesai) VALUES('shift','2.12.01','Pagi','08:00','15:00')")
	operators := make([]identity.Principal, 0, 2)
	for _, loket := range []string{"1", "2"} {
		operator := testsupport.Actor(t, db, identity.Operator, "2.12.01")
		exec("INSERT INTO loket(id,kode_ipp,kode_gerai,nomor_loket) VALUES($1,'2.12.01','DK',$1)", loket)
		exec("INSERT INTO penugasan_mingguan(id,kode_ipp,pegawai_id,loket_id,shift_id,hari) VALUES($1,'2.12.01',$2,$1,'shift',ARRAY[1])", loket, operator.ID)
		exec(`INSERT INTO penugasan_operator(id,kode_ipp,pegawai_id,loket_id,shift_id,tanggal,mulai_at,selesai_at,mingguan_id)
            VALUES($1,'2.12.01',$2,$1,'shift',$3,$4,$5,$1)`, loket, operator.ID, day, now.Add(-time.Hour), now.Add(time.Hour))
		assignment := loket
		operator.PenugasanID = &assignment
		operators = append(operators, operator)
	}
	create := func(id, day string) {
		exec(`INSERT INTO pendaftaran(id,token_hash,snapshot,tanggal_kunjungan,created_at)
            VALUES($1,$1,'{"layanan":[{"kode_ipp":"2.12.01"}]}',$2,$3)`, id, day, now.Add(-time.Hour))
	}
	issue := func(id, day string, expected string) Ticket {
		t.Helper()
		rows, err := store.checkIn(ctx, super, id, "", day, now)
		if err != nil || len(rows) != 1 || rows[0].Nomor != expected {
			t.Fatalf("check-in %s: %+v %v", id, rows, err)
		}
		return rows[0]
	}
	create("first", day)
	create("second", day)
	first := issue("first", day, "DK-001")
	receiptRequest := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/antrean/%d/cetak", first.ID), nil)
	receipt := httptest.NewRecorder()
	router.ServeHTTP(receipt, receiptRequest)
	if receipt.Code != 401 {
		t.Fatalf("print without staff session: %d", receipt.Code)
	}
	receipt = httptest.NewRecorder()
	requestContext := identity.WithPrincipal(receiptRequest.Context(), operators[0])
	router.ServeHTTP(receipt, receiptRequest.WithContext(requestContext))
	if receipt.Code != 200 || !strings.HasPrefix(receipt.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("print receipt: %d %s", receipt.Code, receipt.Body.String())
	}
	for _, text := range []string{"DK-001", "Senin 7 Desember 2026 09:00:00 WIB", "data:image/png;base64,", "Mal Pelayanan Publik (MPP) Kabupaten Ponorogo"} {
		if !strings.Contains(receipt.Body.String(), text) {
			t.Errorf("receipt is missing %q", text)
		}
	}
	if again := issue("first", day, "DK-001"); again.ID != first.ID {
		t.Fatal("duplicate check-in issued another ticket")
	}
	second := issue("second", day, "DK-002")
	type result struct {
		ticket Ticket
		err    error
	}
	calls := make(chan result, 2)
	for _, operator := range operators {
		go func(operator identity.Principal) {
			ticket, err := store.change(ctx, operator, day, now, 0, "next")
			calls <- result{ticket, err}
		}(operator)
	}
	seen := map[int64]bool{}
	for range operators {
		called := <-calls
		if called.err != nil || called.ticket.LoketID == nil {
			t.Fatalf("call: %+v", called)
		}
		seen[called.ticket.ID] = true
	}
	if !seen[first.ID] || !seen[second.ID] {
		t.Fatalf("expected both tickets: %v", seen)
	}
	display, err := store.monitor(ctx, "DK", day)
	if err != nil || len(display) != 2 || display[0].PanggilanID == nil || display[1].PanggilanID == nil {
		t.Fatalf("monitor: %+v %v", display, err)
	}
	current := *display[0].AntreanID
	for _, action := range []string{"await", "recall", "start", "complete"} {
		if _, err = store.change(ctx, operators[0], day, now, current, action); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
	}
	events, err := store.history(ctx, super, current)
	if err != nil || len(events) != 6 || events[0].Status != "check_in" || events[3].Status != "called" || events[5].Status != "completed" || !events[0].WaktuDaftar.Before(events[0].Waktu) {
		t.Fatalf("history: %+v %v", events, err)
	}
	create("off-date", "2026-12-08")
	if _, err := store.checkIn(ctx, super, "off-date", "", day, now); err == nil {
		t.Fatal("default check-in accepted a different visit date")
	}
	testingStore := Store{DB: db, AllowOffDateCheckIn: true}
	tickets, err := testingStore.checkIn(ctx, super, "off-date", "", day, now)
	if err != nil || len(tickets) != 1 || tickets[0].Nomor != "DK-003" {
		t.Fatalf("off-date testing check-in: %+v, %v", tickets, err)
	}
	create("canceled", "2026-12-08")
	exec("UPDATE pendaftaran SET status='canceled' WHERE id='canceled'")
	if _, err := testingStore.checkIn(ctx, super, "canceled", "", day, now); err == nil {
		t.Fatal("testing check-in accepted a canceled registration")
	}

	create("tomorrow", "2026-12-08")
	issue("tomorrow", "2026-12-08", "DK-001")
}
