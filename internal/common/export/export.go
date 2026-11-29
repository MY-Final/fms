package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

const MaxExportRows = 50000

func Filename(prefix, ext string) string {
	safePrefix := strings.TrimSpace(prefix)
	if safePrefix == "" {
		safePrefix = "export"
	}
	return fmt.Sprintf("%s-%s.%s", safePrefix, time.Now().Format("20060102-150405"), ext)
}

func SetAttachmentHeaders(c *gin.Context, contentType, filename string) {
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	c.Header("Cache-Control", "no-store")
}

// WriteCSV 写出带 UTF-8 BOM 的 CSV，保证 Excel 打开中文不乱码。
func WriteCSV(w io.Writer, headers []string, rows [][]string) error {
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	if err := cw.Write(headers); err != nil {
		return err
	}
	for _, row := range rows {
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteXLSX 写出单 sheet Excel 文件流。
func WriteXLSX(w io.Writer, sheet string, headers []string, rows [][]string) error {
	if strings.TrimSpace(sheet) == "" {
		sheet = "Sheet1"
	}
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	defaultSheet := f.GetSheetName(0)
	if defaultSheet != sheet {
		_ = f.SetSheetName(defaultSheet, sheet)
	}

	if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}
	for i, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+2)
		if err != nil {
			return err
		}
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}

	// 表头加粗
	if len(headers) > 0 {
		endCol, err := excelize.ColumnNumberToName(len(headers))
		if err == nil {
			if styleID, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}}); err == nil {
				_ = f.SetCellStyle(sheet, "A1", endCol+"1", styleID)
			}
		}
	}
	return f.Write(w)
}

// WriteResponse 统一按 format=csv|xlsx 写出 Gin 下载响应。
func WriteResponse(c *gin.Context, format, prefix, sheet string, headers []string, rows [][]string) error {
	ext := strings.ToLower(strings.TrimSpace(format))
	if ext != "csv" && ext != "xlsx" {
		ext = "xlsx"
	}
	filename := Filename(prefix, ext)
	if ext == "csv" {
		SetAttachmentHeaders(c, "text/csv; charset=utf-8", filename)
		return WriteCSV(c.Writer, headers, rows)
	}
	SetAttachmentHeaders(c, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", filename)
	return WriteXLSX(c.Writer, sheet, headers, rows)
}
