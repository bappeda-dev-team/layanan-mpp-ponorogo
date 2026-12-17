package ossimport

import (
	"bytes"
	"strings"
	"testing"
)

func TestReportPDF(t *testing.T) {
	report, err := reportPDF("2026-09", []row{
		{Values: map[string]string{"Nama Perusahaan": "PT Pelayanan Nusantara"}},
		{Values: map[string]string{"Nama Dokumen": strings.Repeat("Uraian izin usaha lengkap. ", 150)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(report.Bytes(), []byte("%PDF-")) ||
		!bytes.Contains(report.Bytes(), []byte("/MediaBox [0 0 935.43 595.28]")) {
		t.Fatal("report must be a 330 × 210 mm landscape PDF")
	}
	if bytes.Count(report.Bytes(), []byte("/Type /Page\n")) < 2 {
		t.Fatal("long report row must continue across pages")
	}
}
