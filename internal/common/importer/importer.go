// Package importer 提供批量导入的公共能力：文件解析、表头映射、单元格读取、
// 数值/日期解析、统一的结果结构与模板输出。
package importer

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
)

const (
	MaxBytes  = 10 << 20 // 10MB
	MaxRows   = 5000
	MaxErrors = 100
)

// ErrorItem 是行级错误/警告。
type ErrorItem struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

// Result 是所有模块导入统一的返回结构。
type Result struct {
	Total    int         `json:"total"`
	Success  int         `json:"success"`
	Skipped  int         `json:"skipped"`
	Failed   int         `json:"failed"`
	Warnings []ErrorItem `json:"warnings,omitempty"`
	Errors   []ErrorItem `json:"errors"`
}

func NewResult(total int) *Result {
	return &Result{Total: total, Errors: []ErrorItem{}}
}

// AddError 记录行级错误，超出上限后只累加计数。
func (r *Result) AddError(row int, message string) {
	r.Failed++
	if len(r.Errors) < MaxErrors {
		r.Errors = append(r.Errors, ErrorItem{Row: row, Message: message})
	}
}

// AddWarning 记录行级警告。
func (r *Result) AddWarning(row int, message string) {
	if message == "" || len(r.Warnings) >= MaxErrors {
		return
	}
	r.Warnings = append(r.Warnings, ErrorItem{Row: row, Message: message})
}

// ParseRows 解析 CSV/XLSX 为二维字符串表（首行为表头）。
func ParseRows(fileBytes []byte, filename string) ([][]string, error) {
	if len(fileBytes) == 0 {
		return nil, appErrors.NewMsg(appErrors.ParamError, "上传文件不能为空")
	}
	if len(fileBytes) > MaxBytes {
		return nil, appErrors.NewMsg(appErrors.ParamError, "导入文件不能超过 10MB")
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	switch ext {
	case ".csv":
		cleaned := bytes.TrimPrefix(fileBytes, []byte{0xEF, 0xBB, 0xBF})
		reader := csv.NewReader(bytes.NewReader(cleaned))
		reader.FieldsPerRecord = -1
		var rows [][]string
		for {
			rec, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, appErrors.NewMsg(appErrors.ParamError, "CSV 解析失败: "+err.Error())
			}
			rows = append(rows, rec)
		}
		return rows, nil
	case ".xlsx":
		f, err := excelize.OpenReader(bytes.NewReader(fileBytes))
		if err != nil {
			return nil, appErrors.NewMsg(appErrors.ParamError, "XLSX 解析失败: "+err.Error())
		}
		defer func() { _ = f.Close() }()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, appErrors.NewMsg(appErrors.ParamError, "Excel 文件没有工作表")
		}
		rows, err := f.GetRows(sheets[0])
		if err != nil {
			return nil, appErrors.NewMsg(appErrors.ParamError, "读取工作表失败: "+err.Error())
		}
		return rows, nil
	default:
		return nil, appErrors.NewMsg(appErrors.ParamError, "仅支持 .csv 或 .xlsx 文件")
	}
}

// DataRows 校验行数上限并返回表头之后的数据行。
func DataRows(rows [][]string) ([][]string, error) {
	if len(rows) < 2 {
		return nil, appErrors.NewMsg(appErrors.ParamError, "文件缺少数据行")
	}
	data := rows[1:]
	if len(data) > MaxRows {
		return nil, appErrors.NewMsg(appErrors.ParamError, fmt.Sprintf("单次最多导入 %d 行", MaxRows))
	}
	return data, nil
}

// MapHeaders 按别名把表头映射成字段下标；required 为「字段 -> 中文列名」。
func MapHeaders(headerRow []string, aliases map[string]string, required map[string]string) (map[string]int, error) {
	cols := map[string]int{}
	for i, raw := range headerRow {
		cleaned := strings.TrimSpace(strings.TrimPrefix(raw, "\uFEFF"))
		if cleaned == "" {
			continue
		}
		if field, ok := aliases[strings.ToLower(cleaned)]; ok {
			cols[field] = i
		} else if field, ok := aliases[cleaned]; ok {
			cols[field] = i
		}
	}
	for field, label := range required {
		if _, ok := cols[field]; !ok {
			return nil, appErrors.NewMsg(appErrors.ParamError, "表头缺少必填列："+label)
		}
	}
	return cols, nil
}

// Cell 读取指定字段的单元格文本。
func Cell(row []string, cols map[string]int, field string) string {
	idx, ok := cols[field]
	if !ok || idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

// IsEmptyRow 判断整行是否为空。
func IsEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// Str 把非空字符串转成指针。
func Str(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// ParseDecimal 解析可空非负小数，scale 为保留小数位。
func ParseDecimal(raw string, scale int32, label string) (decimal.NullDecimal, error) {
	if strings.TrimSpace(raw) == "" {
		return decimal.NullDecimal{}, nil
	}
	value, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.NullDecimal{}, fmt.Errorf("%s格式不正确", label)
	}
	if value.IsNegative() {
		return decimal.NullDecimal{}, fmt.Errorf("%s不能为负数", label)
	}
	return decimal.NullDecimal{Decimal: value.Round(scale), Valid: true}, nil
}

// ParseDate 解析可空日期，兼容 Excel 序列号。
func ParseDate(raw, label string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	layouts := []string{"2006-01-02", "2006/1/2", "2006-1-2", "2006/01/02", "01-02-06"}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			day := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.Local)
			return &day, nil
		}
	}
	if num, err := strconv.ParseFloat(raw, 64); err == nil && num > 10000 {
		if parsed, err := excelize.ExcelDateToTime(num, false); err == nil {
			day := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.Local)
			return &day, nil
		}
	}
	return nil, fmt.Errorf("%s日期格式不正确（期望 yyyy-MM-dd）", label)
}

// ParseBool 解析 是/否、true/false，空值返回 nil（沿用默认）。
func ParseBool(raw string) (*bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return nil, nil
	case "是", "y", "yes", "true", "1", "开启", "自动":
		v := true
		return &v, nil
	case "否", "n", "no", "false", "0", "关闭", "手动":
		v := false
		return &v, nil
	default:
		return nil, fmt.Errorf("请填写 是/否")
	}
}

// ParseInt 解析可空整数。
func ParseInt(raw, label string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fmt.Errorf("%s需为整数", label)
	}
	return &value, nil
}

// ParseEnum 按「中文或英文」映射枚举值。
func ParseEnum(raw, label string, mapping map[string]string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", true
	}
	if value, ok := mapping[strings.ToUpper(trimmed)]; ok {
		return value, true
	}
	if value, ok := mapping[trimmed]; ok {
		return value, true
	}
	return "", false
}

// MaxRunes 校验字符串长度。
func MaxRunes(value string, limit int, label string) error {
	if utf8.RuneCountInString(value) > limit {
		return fmt.Errorf("%s最多 %d 个字符", label, limit)
	}
	return nil
}

// WriteTemplate 输出导入模板（XLSX/CSV）。// ReadUpload 读取导入用的上传文件（multipart 字段名 file）。
func ReadUpload(c *gin.Context) ([]byte, string, bool) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		web.FailParam(c, "请选择要导入的 CSV 或 XLSX 文件")
		return nil, "", false
	}
	if fileHeader.Size > MaxBytes {
		web.FailParam(c, "导入文件不能超过 10MB")
		return nil, "", false
	}
	f, err := fileHeader.Open()
	if err != nil {
		api.Fail(c, err)
		return nil, "", false
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		api.Fail(c, err)
		return nil, "", false
	}
	return data, fileHeader.Filename, true
}

func WriteTemplate(c *gin.Context, format, prefix, sheet string, headers []string, sample []string) {
	rows := [][]string{}
	if len(sample) > 0 {
		rows = append(rows, sample)
	}
	if err := export.WriteResponse(c, format, prefix, sheet, headers, rows); err != nil {
		api.Fail(c, err)
	}
}
