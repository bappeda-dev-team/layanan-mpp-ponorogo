package ossimport

import (
	"bytes"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"mpp-be-consent/pkg/apiresponse"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func (h Handler) download(c *gin.Context) {
	period, ok := parseMonth(c.Query("bulan"))
	if !ok {
		invalidMonth(c)
		return
	}
	format := c.DefaultQuery("format", "xlsx")
	if format != "xlsx" && format != "pdf" {
		apiresponse.Write(c, http.StatusBadRequest, "Format harus xlsx atau pdf", nil)
		return
	}
	items, _, err := h.monthRows(c.Request.Context(), period)
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	if len(items) == 0 {
		monthNotFound(c)
		return
	}

	var file *bytes.Buffer
	contentType := xlsxContentType
	if format == "pdf" {
		contentType = "application/pdf"
		file, err = reportPDF(period[:7], items)
	} else {
		file, err = reportWorkbook(items)
	}
	if err != nil {
		apiresponse.Fail(c, err)
		return
	}
	filename := fmt.Sprintf("sop-oss-%s.%s", period[:7], format)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, contentType, file.Bytes())
}

func reportWorkbook(items []row) (*bytes.Buffer, error) {
	const sheet = "SOP OSS"
	book := excelize.NewFile()
	defer book.Close()

	if err := book.SetSheetName(book.GetSheetName(0), sheet); err != nil {
		return nil, err
	}
	headers := make([]any, len(responseColumns))
	for i, name := range responseColumns {
		headers[i] = name
	}
	if err := book.SetSheetRow(sheet, "A1", &headers); err != nil {
		return nil, err
	}
	for i, item := range items {
		values := make([]any, len(responseColumns))
		for j, name := range responseColumns {
			values[j] = item.Values[name]
		}
		if err := book.SetSheetRow(sheet, fmt.Sprintf("A%d", i+2), &values); err != nil {
			return nil, err
		}
	}

	lastCell, err := excelize.CoordinatesToCellName(len(responseColumns), len(items)+1)
	if err != nil {
		return nil, err
	}
	enabled := true
	if err := book.AddTable(sheet, &excelize.Table{
		Range: "A1:" + lastCell, Name: "SOPOSS", StyleName: "TableStyleMedium2", ShowRowStripes: &enabled,
	}); err != nil {
		return nil, err
	}
	lastColumn, err := excelize.ColumnNumberToName(len(responseColumns))
	if err != nil {
		return nil, err
	}
	if err := book.SetColWidth(sheet, "A", lastColumn, 19); err != nil {
		return nil, err
	}
	style, err := book.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"},
	})
	if err != nil {
		return nil, err
	}
	if err := book.SetCellStyle(sheet, "A1", lastCell, style); err != nil {
		return nil, err
	}

	paperA3, orientation := 8, "landscape"
	pagesWide, pagesTall := 1, 0
	if err := book.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &enabled}); err != nil {
		return nil, err
	}
	if err := book.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size: &paperA3, Orientation: &orientation, FitToWidth: &pagesWide, FitToHeight: &pagesTall,
	}); err != nil {
		return nil, err
	}
	if err := book.SetDefinedName(&excelize.DefinedName{
		Name: "_xlnm.Print_Titles", RefersTo: "'SOP OSS'!$1:$1", Scope: sheet,
	}); err != nil {
		return nil, err
	}
	return book.WriteToBuffer()
}
