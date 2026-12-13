package ossimport

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"mpp-be-consent/pkg/apiresponse"
)

func parseMonth(value string) (string, bool) {
	date, err := time.Parse("2006-01", value)
	if err != nil || date.Year() == 0 {
		return "", false
	}
	return date.Format("2006-01-02"), true
}

func invalidMonth(c *gin.Context) {
	apiresponse.Write(c, http.StatusBadRequest, "Bulan harus berformat YYYY-MM", nil)
}

func scanRows(rows *sqlx.Rows) ([]row, error) {
	defer rows.Close()
	items := []row{}
	for rows.Next() {
		var item row
		var values []byte
		if err := rows.Scan(&item.ID, &item.Sheet, &item.RowNumber, &values); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(values, &item.Values); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h Handler) list(c *gin.Context) {
	var period string
	if month, present := c.GetQuery("bulan"); present {
		var ok bool
		period, ok = parseMonth(month)
		if !ok {
			invalidMonth(c)
			return
		}
	}
	rows, err := h.DB.QueryxContext(c.Request.Context(), `
		WITH latest AS (SELECT max(period) AS period FROM oss_import_months)
		SELECT r.id, r.sheet_name, r.row_number, r.cell_values,
		       to_char(r.period, 'YYYY-MM'), r.period = latest.period
		FROM oss_import_rows r CROSS JOIN latest
		WHERE r.period = COALESCE(NULLIF($1, '')::date, latest.period)
		ORDER BY r.id
	`, period)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	defer rows.Close()
	items := []row{}
	var month *string
	var active bool
	for rows.Next() {
		var item row
		var values []byte
		if err := rows.Scan(&item.ID, &item.Sheet, &item.RowNumber, &values, &month, &active); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		if err := json.Unmarshal(values, &item.Values); err != nil {
			apiresponse.Fail(c, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	if month == nil && period != "" {
		apiresponse.Write(c, http.StatusNotFound, "Data OSS untuk bulan tersebut tidak ditemukan", nil)
		return
	}
	apiresponse.Write(c, http.StatusOK, "Data OSS berhasil dibaca", gin.H{"bulan": month, "active": active, "rows": presentRows(items)})
}

func (h Handler) deleteMonth(c *gin.Context) {
	period, ok := parseMonth(c.Query("bulan"))
	if !ok {
		invalidMonth(c)
		return
	}
	var deleted time.Time
	err := h.DB.GetContext(c.Request.Context(), &deleted, `DELETE FROM oss_import_months WHERE period = $1::date RETURNING period`, period)
	if errors.Is(err, sql.ErrNoRows) {
		apiresponse.Write(c, http.StatusNotFound, "Data OSS untuk bulan tersebut tidak ditemukan", nil)
		return
	}
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	apiresponse.Write(c, http.StatusOK, "Data OSS bulan tersebut berhasil dihapus", nil)
}

func (h Handler) issue(c *gin.Context) {
	rowID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || rowID < 1 {
		apiresponse.Write(c, http.StatusBadRequest, "ID baris tidak valid", nil)
		return
	}
	var input struct {
		TanggalTerbit string `json:"tanggalTerbit"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		apiresponse.Write(c, http.StatusBadRequest, "Kirim tanggalTerbit dalam JSON", nil)
		return
	}
	issued, ok := parseDate(strings.TrimSpace(input.TanggalTerbit))
	if !ok {
		apiresponse.Write(c, http.StatusBadRequest, "Tanggal terbit harus berupa tanggal yang valid, misalnya 25-12-2026", nil)
		return
	}

	ctx := c.Request.Context()
	tx, err := h.DB.BeginTxx(ctx, nil)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	defer tx.Rollback()
	var item row
	var values []byte
	var requested sql.NullTime
	err = tx.QueryRowxContext(ctx, `
		SELECT id, sheet_name, row_number, cell_values, requested_on
		FROM oss_import_rows WHERE id = $1 AND period IS NOT NULL FOR UPDATE
	`, rowID).Scan(&item.ID, &item.Sheet, &item.RowNumber, &values, &requested)
	if errors.Is(err, sql.ErrNoRows) {
		apiresponse.Write(c, http.StatusNotFound, "Baris OSS tidak ditemukan", nil)
		return
	}
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	if err := json.Unmarshal(values, &item.Values); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	limit, validDuration := parseDuration(item.Values[durationKey])
	if !requested.Valid || !validDuration {
		apiresponse.Write(c, http.StatusUnprocessableEntity, "Tanggal Permohonan atau Jangka Waktu pada baris Excel kosong atau tidak valid", nil)
		return
	}
	start := requested.Time
	if issued.Before(start) {
		apiresponse.Write(c, http.StatusUnprocessableEntity, "Tanggal terbit tidak boleh sebelum tanggal permohonan", nil)
		return
	}
	var holidays int
	if err := tx.GetContext(ctx, &holidays, `
		SELECT count(*)
		FROM (
			SELECT tanggal FROM oss_national_holidays
			UNION
			SELECT tanggal FROM hari_libur WHERE kode_ipp IS NULL AND deleted_at IS NULL
		) AS holidays
		WHERE tanggal > $1::date AND tanggal <= $2::date
		  AND EXTRACT(ISODOW FROM tanggal) BETWEEN 1 AND 5
	`, start.Format("2006-01-02"), issued.Format("2006-01-02")); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	elapsed := weekdaysBetween(start, issued) - holidays
	sla := "Sesuai SOP"
	if elapsed > limit {
		sla = fmt.Sprintf("Tidak Sesuai SOP (Terlambat %d hari)", elapsed-limit)
	}
	item.Values[issuedKey] = issued.Format("02-01-2006")
	item.Values[slaKey] = sla
	updated, err := json.Marshal(item.Values)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	if _, err := tx.ExecContext(ctx, `UPDATE oss_import_rows SET cell_values = $2::jsonb WHERE id = $1`, rowID, string(updated)); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	apiresponse.Write(c, http.StatusOK, "Tanggal terbit dan SLA berhasil disimpan", gin.H{"row": presentRow(item), "hariKerja": elapsed})
}
