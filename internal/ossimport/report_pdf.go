package ossimport

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	pdfMargin     = 7.0
	pdfBodyBottom = 198.0
	pdfLineHeight = 3.2
	pdfCellPad    = 0.8
)

func reportPDF(month string, items []row) (*bytes.Buffer, error) {
	// Widths follow responseColumns and fill the 316 mm inside the page margins.
	widths := [len(responseColumns)]float64{20, 28, 21, 16, 17, 13, 12, 16, 25, 26, 19, 16, 17, 12, 17, 16, 25}
	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "L", UnitStr: "mm", Size: fpdf.SizeType{Wd: 210, Ht: 330},
	})
	pdf.SetMargins(pdfMargin, pdfMargin, pdfMargin)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetCellMargin(pdfCellPad)
	pdf.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	pdf.AddUTF8FontFromBytes("Go", "B", gobold.TTF)
	if err := pdf.Error(); err != nil {
		return nil, err
	}

	pdf.SetFooterFunc(func() {
		pdf.SetXY(pdfMargin, 200)
		pdf.SetFont("Go", "", 7)
		pdf.SetTextColor(71, 85, 105)
		pdf.CellFormat(316, 4, fmt.Sprintf("Halaman %d", pdf.PageNo()), "", 0, "R", false, 0, "")
	})
	pdf.SetFont("Go", "B", 7)
	headers := make([][]string, len(widths))
	headerLines := 1
	for i, column := range responseColumns {
		headers[i] = pdf.SplitText(column, widths[i])
		headerLines = max(headerLines, len(headers[i]))
	}
	addPage := func() {
		pdf.AddPage()
		pdf.SetTextColor(19, 40, 66)
		pdf.SetFont("Go", "B", 14)
		pdf.CellFormat(316, 7, "Laporan SOP OSS", "", 1, "L", false, 0, "")
		pdf.SetFont("Go", "", 8)
		pdf.CellFormat(316, 5, "Periode "+month, "", 1, "L", false, 0, "")
		pdf.Ln(2)
		pdf.SetDrawColor(181, 196, 213)
		pdf.SetLineWidth(0.15)
		pdf.SetFillColor(29, 59, 94)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Go", "B", 7)
		drawPDFRow(pdf, widths[:], headers, 0, headerLines)
		pdf.SetTextColor(24, 37, 55)
		pdf.SetFont("Go", "", 7)
	}
	addPage()
	pageCapacity := pdfLinesAvailable(pdf)

	for index, item := range items {
		cells := make([][]string, len(widths))
		rowLines := 1
		for i, column := range responseColumns {
			value := strings.ReplaceAll(item.Values[column], "\r\n", "\n")
			value = strings.ReplaceAll(value, "\r", "\n")
			value = strings.ReplaceAll(value, "\t", " ")
			cells[i] = pdf.SplitText(value, widths[i])
			rowLines = max(rowLines, len(cells[i]))
		}
		// Keep ordinary rows together. Split a row only when it exceeds a full page.
		if min(rowLines, pageCapacity) > pdfLinesAvailable(pdf) {
			addPage()
		}
		for start := 0; start < rowLines; {
			lines := min(rowLines-start, pdfLinesAvailable(pdf))
			if index%2 == 0 {
				pdf.SetFillColor(255, 255, 255)
			} else {
				pdf.SetFillColor(240, 245, 251)
			}
			drawPDFRow(pdf, widths[:], cells, start, lines)
			start += lines
			if start < rowLines {
				addPage()
			}
		}
	}
	var file bytes.Buffer
	if err := pdf.Output(&file); err != nil {
		return nil, err
	}
	return &file, nil
}

func pdfLinesAvailable(pdf *fpdf.Fpdf) int {
	return int((pdfBodyBottom - pdf.GetY() - 2*pdfCellPad) / pdfLineHeight)
}

func drawPDFRow(pdf *fpdf.Fpdf, widths []float64, cells [][]string, start, count int) {
	x, y := pdfMargin, pdf.GetY()
	height := float64(count)*pdfLineHeight + 2*pdfCellPad
	for column, width := range widths {
		pdf.Rect(x, y, width, height, "DF")
		for line := start; line < min(start+count, len(cells[column])); line++ {
			pdf.SetXY(x, y+pdfCellPad+float64(line-start)*pdfLineHeight)
			pdf.CellFormat(width, pdfLineHeight, cells[column][line], "", 0, "L", false, 0, "")
		}
		x += width
	}
	pdf.SetXY(pdfMargin, y+height)
}
