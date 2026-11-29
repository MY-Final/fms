package asset

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

const (
	MaxImportBytes = 10 << 20 // 10MB
	MaxImportRows  = 5000
	maxImportErrs  = 100
)

type ImportErrorItem struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type ImportResultVO struct {
	Total    int               `json:"total"`
	Success  int               `json:"success"`
	Skipped  int               `json:"skipped"`
	Failed   int               `json:"failed"`
	Warnings []ImportErrorItem `json:"warnings,omitempty"`
	Errors   []ImportErrorItem `json:"errors"`
}

var importTemplateHeaders = []string{
	"名称", "类型", "资产编码", "分类", "位置", "品牌", "型号", "规格",
	"条码", "SN/IMEI", "单位", "数量", "预警数量", "购买日期", "购买价格",
	"币种", "购买渠道", "当前价值", "保修截止", "到期日期", "状态", "标签", "备注",
}

var importTemplateSample = []string{
	"示例手机", "耐用品", "AST-DEMO-001", "数码设备", "书房", "Apple", "iPhone 16", "256G 黑色",
	"", "SN12345678", "台", "1", "", "2026-10-01", "6999.00",
	"CNY", "京东自营", "6500.00", "2027-10-01", "", "在用", "手机,主力机", "导入示例行，可删除后填写",
}

var headerAliases = map[string]string{
	"名称": "name", "name": "name",
	"类型": "kind", "kind": "kind",
	"资产编码": "assetCode", "assetcode": "assetCode", "asset_code": "assetCode",
	"分类": "category", "category": "category",
	"位置": "location", "location": "location",
	"品牌": "brand", "brand": "brand",
	"型号": "model", "model": "model",
	"规格": "spec", "spec": "spec",
	"条码": "barcode", "barcode": "barcode",
	"sn/imei": "sn", "sn": "sn", "序列号": "sn",
	"单位": "unit", "unit": "unit",
	"数量": "quantity", "quantity": "quantity",
	"预警数量": "warnQuantity", "warnquantity": "warnQuantity", "warn_quantity": "warnQuantity",
	"购买日期": "purchaseDate", "purchasedate": "purchaseDate", "purchase_date": "purchaseDate",
	"购买价格": "purchasePrice", "purchaseprice": "purchasePrice", "purchase_price": "purchasePrice",
	"币种": "currency", "currency": "currency",
	"购买渠道": "purchaseChannel", "purchasechannel": "purchaseChannel", "purchase_channel": "purchaseChannel",
	"当前价值": "currentValue", "currentvalue": "currentValue", "current_value": "currentValue",
	"保修截止": "warrantyEnd", "warrantyend": "warrantyEnd", "warranty_end": "warrantyEnd",
	"到期日期": "expireDate", "expiredate": "expireDate", "expire_date": "expireDate",
	"状态": "status", "status": "status",
	"标签": "tags", "tags": "tags",
	"备注": "remark", "remark": "remark",
}

var kindImportMap = map[string]string{
	"耐用品": "DURABLE", "DURABLE": "DURABLE",
	"消耗品": "CONSUMABLE", "CONSUMABLE": "CONSUMABLE",
}

var statusImportMap = map[string]string{
	"在用": "IN_USE", "IN_USE": "IN_USE",
	"闲置": "IDLE", "IDLE": "IDLE",
	"借出": "LENT", "LENT": "LENT",
	"维修中": "REPAIRING", "REPAIRING": "REPAIRING",
	"已出售": "SOLD", "SOLD": "SOLD",
	"已报废": "SCRAPPED", "SCRAPPED": "SCRAPPED",
	"已丢失": "LOST", "LOST": "LOST",
	"已耗尽": "DEPLETED", "DEPLETED": "DEPLETED",
}

func BuildImportTemplate(format string) (headers []string, rows [][]string) {
	return importTemplateHeaders, [][]string{importTemplateSample}
}

func (s *ItemService) Import(ctx context.Context, fileBytes []byte, filename, mode string,
	session *cauth.Session) (ImportResultVO, error) {
	if session == nil || session.TenantID == nil {
		return ImportResultVO{}, appErrors.New(appErrors.Unauthorized)
	}
	if len(fileBytes) == 0 {
		return ImportResultVO{}, appErrors.NewMsg(appErrors.ParamError, "上传文件不能为空")
	}
	if len(fileBytes) > MaxImportBytes {
		return ImportResultVO{}, appErrors.NewMsg(appErrors.ParamError, "导入文件不能超过 10MB")
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "skip"
	}
	if mode != "skip" && mode != "strict" {
		return ImportResultVO{}, appErrors.NewMsg(appErrors.ParamError, "不支持的导入模式")
	}

	rawRows, err := parseImportRows(fileBytes, filename)
	if err != nil {
		return ImportResultVO{}, err
	}
	if len(rawRows) < 2 {
		return ImportResultVO{}, appErrors.NewMsg(appErrors.ParamError, "文件缺少数据行")
	}
	dataRows := rawRows[1:]
	if len(dataRows) > MaxImportRows {
		return ImportResultVO{}, appErrors.NewMsg(appErrors.ParamError, fmt.Sprintf("单次最多导入 %d 行", MaxImportRows))
	}

	colIndex, err := mapImportHeaders(rawRows[0])
	if err != nil {
		return ImportResultVO{}, err
	}

	catMap, locMap, existingCodes, err := s.loadImportLookups(ctx, *session.TenantID)
	if err != nil {
		return ImportResultVO{}, err
	}

	res := ImportResultVO{
		Total:  len(dataRows),
		Errors: []ImportErrorItem{},
	}
	seenCodes := map[string]int{}
	validItems := make([]model.AssetItem, 0, len(dataRows))

	for idx, row := range dataRows {
		rowNum := idx + 2
		if isEmptyRow(row) {
			res.Skipped++
			continue
		}
		item, warnMsg, errMsg := parseAssetImportRow(row, colIndex, catMap, locMap, existingCodes, seenCodes, rowNum, session.UserID)
		if errMsg != "" {
			res.Failed++
			if len(res.Errors) < maxImportErrs {
				res.Errors = append(res.Errors, ImportErrorItem{Row: rowNum, Message: errMsg})
			}
			continue
		}
		if warnMsg != "" && len(res.Warnings) < maxImportErrs {
			res.Warnings = append(res.Warnings, ImportErrorItem{Row: rowNum, Message: warnMsg})
		}
		if item.AssetCode != nil {
			seenCodes[*item.AssetCode] = rowNum
		}
		validItems = append(validItems, item)
	}

	if mode == "strict" && res.Failed > 0 {
		res.Skipped = res.Total - res.Failed
		return res, nil
	}

	if len(validItems) > 0 {
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for _, item := range validItems {
				it := item
				if err := tx.Create(&it).Error; err != nil {
					return err
				}
				status := it.Status
				if err := s.writeLogTx(ctx, tx, it, "IN", it.Quantity, decimal.Zero, it.Quantity, nil, &status,
					decimalPtrFromNull(it.PurchasePrice), nil, nil, strPtr("批量导入")); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return ImportResultVO{}, err
		}
	}
	res.Success = len(validItems)
	return res, nil
}

func (s *ItemService) loadImportLookups(ctx context.Context, tenantID int64) (map[string]int64, map[string]int64, map[string]bool, error) {
	catMap := map[string]int64{}
	var cats []model.AssetCategory
	if err := s.db.WithContext(ctx).Select("id, name").Where("tenant_id = ?", tenantID).Find(&cats).Error; err != nil {
		return nil, nil, nil, err
	}
	for _, c := range cats {
		catMap[strings.TrimSpace(c.Name)] = c.ID
	}

	locMap := map[string]int64{}
	var locs []model.AssetLocation
	if err := s.db.WithContext(ctx).Select("id, name").Where("tenant_id = ?", tenantID).Find(&locs).Error; err != nil {
		return nil, nil, nil, err
	}
	for _, l := range locs {
		locMap[strings.TrimSpace(l.Name)] = l.ID
	}

	codes := map[string]bool{}
	var items []model.AssetItem
	if err := s.db.WithContext(ctx).Select("asset_code").
		Where("tenant_id = ? AND asset_code IS NOT NULL AND asset_code <> ''", tenantID).
		Find(&items).Error; err != nil {
		return nil, nil, nil, err
	}
	for _, it := range items {
		if it.AssetCode != nil {
			codes[strings.TrimSpace(*it.AssetCode)] = true
		}
	}
	return catMap, locMap, codes, nil
}

func parseImportRows(fileBytes []byte, filename string) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	switch ext {
	case ".csv":
		cleaned := bytes.TrimPrefix(fileBytes, []byte{0xEF, 0xBB, 0xBF})
		r := csv.NewReader(bytes.NewReader(cleaned))
		r.FieldsPerRecord = -1
		var rows [][]string
		for {
			rec, err := r.Read()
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

func mapImportHeaders(headerRow []string) (map[string]int, error) {
	cols := map[string]int{}
	for i, raw := range headerRow {
		cleaned := strings.TrimSpace(strings.TrimPrefix(raw, "\uFEFF"))
		if cleaned == "" {
			continue
		}
		if field, ok := headerAliases[strings.ToLower(cleaned)]; ok {
			cols[field] = i
		} else if field, ok := headerAliases[cleaned]; ok {
			cols[field] = i
		}
	}
	if _, ok := cols["name"]; !ok {
		return nil, appErrors.NewMsg(appErrors.ParamError, "表头缺少必填列：名称")
	}
	if _, ok := cols["kind"]; !ok {
		return nil, appErrors.NewMsg(appErrors.ParamError, "表头缺少必填列：类型")
	}
	return cols, nil
}

func cellOf(row []string, cols map[string]int, field string) string {
	idx, ok := cols[field]
	if !ok || idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func isEmptyRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func parseAssetImportRow(row []string, cols map[string]int, catMap, locMap map[string]int64,
	existingCodes map[string]bool, seenCodes map[string]int, rowNum int, userID int64) (model.AssetItem, string, string) {
	var warnings []string

	name := cellOf(row, cols, "name")
	if name == "" {
		return model.AssetItem{}, "", "名称不能为空"
	}
	if utf8.RuneCountInString(name) > 100 {
		return model.AssetItem{}, "", "名称最多 100 个字符"
	}

	rawKind := cellOf(row, cols, "kind")
	kind, ok := kindImportMap[strings.ToUpper(rawKind)]
	if !ok {
		kind, ok = kindImportMap[rawKind]
	}
	if !ok {
		return model.AssetItem{}, "", "类型不合法（请填 耐用品/消耗品 或 DURABLE/CONSUMABLE）"
	}

	var assetCode *string
	if code := cellOf(row, cols, "assetCode"); code != "" {
		if utf8.RuneCountInString(code) > 64 {
			return model.AssetItem{}, "", "资产编码最多 64 个字符"
		}
		if existingCodes[code] {
			return model.AssetItem{}, "", fmt.Sprintf("资产编码 %s 已存在", code)
		}
		if prevRow, dup := seenCodes[code]; dup {
			return model.AssetItem{}, "", fmt.Sprintf("资产编码 %s 与第 %d 行重复", code, prevRow)
		}
		assetCode = &code
	}

	var categoryID int64
	if catName := cellOf(row, cols, "category"); catName != "" {
		if id, found := catMap[catName]; found {
			categoryID = id
		} else {
			warnings = append(warnings, fmt.Sprintf("分类「%s」未匹配，已留空", catName))
		}
	}

	var locationID int64
	if locName := cellOf(row, cols, "location"); locName != "" {
		if id, found := locMap[locName]; found {
			locationID = id
		} else {
			warnings = append(warnings, fmt.Sprintf("位置「%s」未匹配，已留空", locName))
		}
	}

	quantity := decimal.NewFromInt(1)
	if qStr := cellOf(row, cols, "quantity"); qStr != "" {
		q, err := decimal.NewFromString(qStr)
		if err != nil {
			return model.AssetItem{}, "", "数量格式不正确"
		}
		if q.LessThanOrEqual(decimal.Zero) {
			return model.AssetItem{}, "", "数量必须大于 0"
		}
		if kind == "DURABLE" {
			if q.GreaterThan(decimal.NewFromInt(1)) {
				warnings = append(warnings, "耐用品数量固定为 1，已自动调整")
			}
			quantity = decimal.NewFromInt(1)
		} else {
			quantity = q.Round(3)
		}
	}

	warnQty, err := parseOptionalNonNegDecimal(cellOf(row, cols, "warnQuantity"), 3, "预警数量")
	if err != nil {
		return model.AssetItem{}, "", err.Error()
	}
	purchasePrice, err := parseOptionalNonNegDecimal(cellOf(row, cols, "purchasePrice"), 2, "购买价格")
	if err != nil {
		return model.AssetItem{}, "", err.Error()
	}
	currentValue, err := parseOptionalNonNegDecimal(cellOf(row, cols, "currentValue"), 2, "当前价值")
	if err != nil {
		return model.AssetItem{}, "", err.Error()
	}

	purchaseDate, err := parseImportDate(cellOf(row, cols, "purchaseDate"), "购买日期")
	if err != nil {
		return model.AssetItem{}, "", err.Error()
	}
	warrantyEnd, err := parseImportDate(cellOf(row, cols, "warrantyEnd"), "保修截止")
	if err != nil {
		return model.AssetItem{}, "", err.Error()
	}
	expireDate, err := parseImportDate(cellOf(row, cols, "expireDate"), "到期日期")
	if err != nil {
		return model.AssetItem{}, "", err.Error()
	}

	status := "IN_USE"
	if stRaw := cellOf(row, cols, "status"); stRaw != "" {
		if mapped, ok := statusImportMap[strings.ToUpper(stRaw)]; ok {
			status = mapped
		} else if mapped, ok := statusImportMap[stRaw]; ok {
			status = mapped
		} else {
			return model.AssetItem{}, "", "状态不合法"
		}
	}

	currency := strings.ToUpper(cellOf(row, cols, "currency"))
	if currency == "" {
		currency = "CNY"
	} else if len(currency) != 3 {
		return model.AssetItem{}, "", "币种需为 3 位字母"
	}

	tags := strings.ReplaceAll(cellOf(row, cols, "tags"), "、", ",")
	remark := cellOf(row, cols, "remark")
	if utf8.RuneCountInString(remark) > 500 {
		return model.AssetItem{}, "", "备注最多 500 个字符"
	}

	brand := cellOf(row, cols, "brand")
	modelStr := cellOf(row, cols, "model")
	spec := cellOf(row, cols, "spec")
	unit := cellOf(row, cols, "unit")
	if unit == "" {
		unit = "件"
	}

	item := model.AssetItem{
		AssetCode:       assetCode,
		Kind:            kind,
		Name:            name,
		CategoryID:      categoryID,
		LocationID:      locationID,
		Brand:           trimToNull(brand),
		Model:           trimToNull(modelStr),
		Spec:            trimToNull(spec),
		Barcode:         trimToNull(cellOf(row, cols, "barcode")),
		SN:              trimToNull(cellOf(row, cols, "sn")),
		Unit:            unit,
		Quantity:        quantity,
		WarnQuantity:    warnQty,
		PurchaseDate:    purchaseDate,
		PurchasePrice:   purchasePrice,
		Currency:        currency,
		PurchaseChannel: trimToNull(cellOf(row, cols, "purchaseChannel")),
		CurrentValue:    currentValue,
		WarrantyEnd:     warrantyEnd,
		ExpireDate:      expireDate,
		Status:          status,
		Tags:            trimToNull(tags),
		Remark:          trimToNull(remark),
		OwnerUserID:     &userID,
		Version:         0,
	}
	src := searchSource(name, brand, modelStr, spec)
	item.SearchPinyin = strPtr(FullPinyin(src))
	item.SearchInitials = strPtr(Initials(src))

	return item, strings.Join(warnings, "；"), ""
}

func parseOptionalNonNegDecimal(raw string, scale int32, label string) (decimal.NullDecimal, error) {
	if raw == "" {
		return decimal.NullDecimal{}, nil
	}
	v, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.NullDecimal{}, fmt.Errorf("%s格式不正确", label)
	}
	if v.IsNegative() {
		return decimal.NullDecimal{}, fmt.Errorf("%s不能为负数", label)
	}
	return decimal.NullDecimal{Decimal: v.Round(scale), Valid: true}, nil
}

func parseImportDate(raw, label string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	layouts := []string{"2006-01-02", "2006/1/2", "2006-1-2", "2006/01/02", "01-02-06"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &t, nil
		}
	}
	// 兼容 Excel 序列号日期
	if num, err := strconv.ParseFloat(raw, 64); err == nil && num > 10000 {
		if t, err := excelize.ExcelDateToTime(num, false); err == nil {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
			return &d, nil
		}
	}
	return nil, fmt.Errorf("%s日期格式不正确（期望 yyyy-MM-dd）", label)
}

var _ = export.MaxExportRows
