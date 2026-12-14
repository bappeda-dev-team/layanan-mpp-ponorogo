package antrean

import (
	"bytes"
	"context"
	"database/sql"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"time"

	identity "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
)

//go:embed print/ticket.html print/logo-ponorogo.png
var printAssets embed.FS

var ticketTemplate = template.Must(template.ParseFS(printAssets, "print/ticket.html"))

var ticketLogo = func() template.URL {
	logo, err := printAssets.ReadFile("print/logo-ponorogo.png")
	if err != nil {
		panic(err)
	}
	// The data URL comes exclusively from the embedded PNG.
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(logo))
}()

type printTicket struct {
	Nomor string    `db:"nomor_antrean"`
	Gerai string    `db:"ipp"`
	Waktu time.Time `db:"waktu"`
}

func (s Store) printableTicket(ctx context.Context, actor identity.Principal, ticketID int64) (printTicket, error) {
	var t printTicket
	err := s.DB.GetContext(ctx, &t, `
		SELECT a.nomor_antrean, i.ipp, event.waktu
		FROM antrean a
		JOIN instansi_perangkat_daerah i ON i.kode_ipp = a.kode_ipp
		JOIN LATERAL (
			SELECT waktu FROM riwayat_antrean
			WHERE antrean_id = a.id AND status = 'check_in'
			ORDER BY id LIMIT 1
		) event ON true
		WHERE a.id = $1 AND ($2 = 'super_admin' OR a.kode_ipp = $3)
	`, ticketID, actor.Role, actor.KodeIPP)
	if errors.Is(err, sql.ErrNoRows) {
		return t, apperror.NotFound("Antrean tidak ditemukan")
	}
	return t, err
}

func (t printTicket) render(jakarta *time.Location) ([]byte, error) {
	waktu := t.Waktu.In(jakarta)
	hari := [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	bulan := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	data := struct {
		printTicket
		Logo       template.URL
		WaktuISO   string
		WaktuCetak string
	}{
		printTicket: t,
		Logo:        ticketLogo,
		WaktuISO:    waktu.Format(time.RFC3339),
		WaktuCetak: fmt.Sprintf("%s %d %s %d %s WIB", hari[waktu.Weekday()], waktu.Day(),
			bulan[waktu.Month()-1], waktu.Year(), waktu.Format("15:04:05")),
	}
	var out bytes.Buffer
	if err := ticketTemplate.Execute(&out, data); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
