package ossimport

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/pkg/apiresponse"
)

const maxUpload = 5 << 20

type Handler struct{ DB *sqlx.DB }

func (h Handler) Register(r *gin.Engine) {
	g := r.Group("/api/v1/admin/oss", httpserver.Only(id.AdminIPP))
	g.POST("/import", h.upload)
	g.GET("", h.list)
	g.GET("/download", h.download)
	g.DELETE("", h.deleteMonth)
	g.PUT("/rows/:id/tanggal-terbit", h.issue)
}

func (h Handler) upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload)
	file, header, err := c.Request.FormFile("file")
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			apiresponse.Write(c, http.StatusRequestEntityTooLarge, "Ukuran upload maksimum 5 MiB", nil)
			return
		}
		apiresponse.Write(c, http.StatusBadRequest, "Kirim file XLSX pada field multipart file", nil)
		return
	}
	defer file.Close()
	period, ok := parseMonth(c.Request.FormValue("bulan"))
	if !ok {
		invalidMonth(c)
		return
	}
	if !strings.EqualFold(filepath.Ext(header.Filename), ".xlsx") {
		apiresponse.Write(c, http.StatusBadRequest, "File harus berekstensi .xlsx", nil)
		return
	}
	rows, err := readWorkbook(file)
	if err != nil {
		apiresponse.Write(c, http.StatusUnprocessableEntity, err.Error(), nil)
		return
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	tx, err := h.DB.BeginTxx(ctx, nil)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO oss_import_months(period) VALUES ($1::date)`, period); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			apiresponse.Write(c, http.StatusConflict, "Data bulan ini sudah ada. Hapus data bulan tersebut sebelum mengimpor ulang.", nil)
			return
		}
		apiresponse.Fail(c, err)
		return
	}
	saved, err := tx.QueryxContext(ctx, `
		INSERT INTO oss_import_rows (period, source_file, sheet_name, row_number, cell_values, requested_on)
		SELECT $1::date, $2, sheet, "rowNumber", "values", NULLIF("requestedOn", '')::date
		FROM jsonb_to_recordset($3::jsonb) AS data(sheet text, "rowNumber" integer, "values" jsonb, "requestedOn" text)
		RETURNING id, sheet_name, row_number, cell_values
	`, period, header.Filename, string(payload))
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	items, err := scanRows(saved)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	var active bool
	if err := tx.GetContext(ctx, &active, `SELECT $1::date = max(period) FROM oss_import_months`, period); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		apiresponse.Fail(c, err)
		return
	}
	apiresponse.Write(c, http.StatusCreated, "Data OSS berhasil diimpor", gin.H{
		"bulan": period[:7], "active": active, "importedRows": len(items), "rows": presentRows(items),
	})
}
