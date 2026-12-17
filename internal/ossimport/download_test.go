package ossimport

import (
	"reflect"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestReportWorkbook(t *testing.T) {
	file, err := reportWorkbook([]row{
		{Values: map[string]string{"NIB": "000123", slaKey: "Sesuai SOP"}},
		{Values: map[string]string{"Nama Perusahaan": "=1+1", slaKey: "Tidak Sesuai SOP"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	book, err := excelize.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	const sheet = "SOP OSS"
	rows, err := book.GetRows(sheet)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || !reflect.DeepEqual(rows[0], responseColumns[:]) {
		t.Fatalf("unexpected report rows: %v", rows)
	}
	if rows[1][2] != "000123" || rows[2][1] != "=1+1" || rows[2][len(responseColumns)-1] != "Tidak Sesuai SOP" {
		t.Fatalf("unexpected report values: %v", rows[1:])
	}
	layout, err := book.GetPageLayout(sheet)
	if err != nil {
		t.Fatal(err)
	}
	if layout.Orientation == nil || *layout.Orientation != "landscape" ||
		layout.FitToWidth == nil || *layout.FitToWidth != 1 ||
		layout.FitToHeight == nil || *layout.FitToHeight != 0 {
		t.Fatalf("unexpected page layout: %+v", layout)
	}
	tables, err := book.GetTables(sheet)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0].Range != "A1:Q3" {
		t.Fatalf("unexpected report tables: %+v", tables)
	}
}
