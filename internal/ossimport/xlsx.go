package ossimport

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

const maxRows = 10000

const (
	requestedKey = "Tanggal Permohonan"
	issuedKey    = "Tanggal Terbit"
	slaKey       = "SLA sesuai SOP"
	durationKey  = "Jangka Waktu"
)

type row struct {
	ID          int64             `json:"id,omitempty" db:"id"`
	RequestedOn string            `json:"requestedOn,omitempty"`
	Sheet       string            `json:"sheet"`
	RowNumber   int               `json:"rowNumber"`
	Values      map[string]string `json:"values"`
}

func readWorkbook(input io.Reader) ([]row, error) {
	book, err := excelize.OpenReader(input, excelize.Options{
		UnzipSizeLimit: 32 << 20, UnzipXMLSizeLimit: 8 << 20,
	})
	if err != nil {
		return nil, fmt.Errorf("file XLSX tidak dapat dibuka")
	}
	defer book.Close()

	props, err := book.GetWorkbookProps()
	if err != nil {
		return nil, fmt.Errorf("pengaturan tanggal XLSX tidak dapat dibaca")
	}
	date1904 := props.Date1904 != nil && *props.Date1904
	var result []row
	for _, sheet := range book.GetSheetList() {
		rows, err := book.Rows(sheet)
		if err != nil {
			return nil, fmt.Errorf("sheet %q tidak dapat dibaca", sheet)
		}
		result, err = readSheet(book, rows, sheet, date1904, result)
		closeErr := rows.Close()
		if err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, fmt.Errorf("sheet %q tidak dapat dibaca", sheet)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("file XLSX tidak memiliki baris data")
	}
	return result, nil
}

func readSheet(book *excelize.File, rows *excelize.Rows, sheet string, date1904 bool, result []row) ([]row, error) {
	var headers []string
	for number := 1; rows.Next(); number++ {
		cells, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("sheet %q baris %d tidak dapat dibaca", sheet, number)
		}
		if number == 1 {
			headers = cells
			seen := make(map[string]bool, len(headers))
			for _, title := range headers {
				if strings.TrimSpace(title) == "" || seen[title] {
					return nil, fmt.Errorf("sheet %q memiliki judul kolom kosong atau duplikat pada baris 1", sheet)
				}
				seen[title] = true
			}
			continue
		}
		hasValue := false
		for i, cell := range cells {
			if strings.TrimSpace(cell) == "" {
				continue
			}
			if i >= len(headers) {
				return nil, fmt.Errorf("sheet %q baris %d memiliki data pada kolom tanpa judul", sheet, number)
			}
			hasValue = true
		}
		if !hasValue {
			continue
		}
		if len(result) == maxRows {
			return nil, fmt.Errorf("maksimum %d baris data per file", maxRows)
		}
		values := make(map[string]string, len(headers))
		for i, title := range headers {
			values[title] = ""
			if i < len(cells) {
				values[title] = cells[i]
			}
		}
		var requestedOn string
		for i, title := range headers {
			if title != requestedKey || strings.TrimSpace(values[title]) == "" {
				continue
			}
			axis, err := excelize.CoordinatesToCellName(i+1, number)
			if err != nil {
				return nil, fmt.Errorf("koordinat tanggal permohonan tidak valid pada sheet %q baris %d", sheet, number)
			}
			raw, err := book.GetCellValue(sheet, axis, excelize.Options{RawCellValue: true})
			if err != nil {
				return nil, fmt.Errorf("tanggal permohonan tidak dapat dibaca pada sheet %q baris %d", sheet, number)
			}
			requestedOn = excelRequestDate(raw, date1904)
		}
		values[issuedKey] = ""
		values[slaKey] = ""
		result = append(result, row{Sheet: sheet, RowNumber: number, Values: values, RequestedOn: requestedOn})
	}
	if rows.Error() != nil {
		return nil, fmt.Errorf("sheet %q tidak dapat dibaca", sheet)
	}
	return result, nil
}

func excelRequestDate(raw string, date1904 bool) string {
	raw = strings.TrimSpace(raw)
	if date, ok := parseDate(raw); ok {
		return date.Format("2006-01-02")
	}
	serial, err := strconv.ParseFloat(raw, 64)
	if err != nil || !(serial >= 0 && serial < 2957000) {
		return ""
	}
	date, err := excelize.ExcelDateToTime(serial, date1904)
	if err != nil || date.Year() > 9999 {
		return ""
	}
	return date.Format("2006-01-02")
}
