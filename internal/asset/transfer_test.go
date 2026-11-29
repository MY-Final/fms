package asset

import (
	"bytes"
	"testing"

	"fms-go/internal/common/export"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCSVAndXLSXRoundTrip(t *testing.T) {
	headers, sampleRows := BuildImportTemplate("xlsx")

	var csvBuf bytes.Buffer
	require.NoError(t, export.WriteCSV(&csvBuf, headers, sampleRows))
	// UTF-8 BOM
	assert.True(t, bytes.HasPrefix(csvBuf.Bytes(), []byte{0xEF, 0xBB, 0xBF}))

	csvParsed, err := parseImportRows(csvBuf.Bytes(), "template.csv")
	require.NoError(t, err)
	require.Len(t, csvParsed, 2)
	assert.Equal(t, "示例手机", csvParsed[1][0])

	var xlsxBuf bytes.Buffer
	require.NoError(t, export.WriteXLSX(&xlsxBuf, "资产导入模板", headers, sampleRows))

	xlsxParsed, err := parseImportRows(xlsxBuf.Bytes(), "template.xlsx")
	require.NoError(t, err)
	require.Len(t, xlsxParsed, 2)
	assert.Equal(t, "示例手机", xlsxParsed[1][0])
}

func TestParseAssetImportRowValidation(t *testing.T) {
	cols, err := mapImportHeaders(importTemplateHeaders)
	require.NoError(t, err)

	catMap := map[string]int64{"数码设备": 11}
	locMap := map[string]int64{"书房": 22}
	existingCodes := map[string]bool{"AST-EXIST": true}
	seenCodes := map[string]int{}

	// 1. 合法行 + 分类位置匹配 + 耐用品数量 > 1 warning
	row := make([]string, len(importTemplateHeaders))
	row[cols["name"]] = "MacBook Pro"
	row[cols["kind"]] = "耐用品"
	row[cols["assetCode"]] = "AST-NEW-001"
	row[cols["category"]] = "数码设备"
	row[cols["location"]] = "书房"
	row[cols["quantity"]] = "3"
	row[cols["purchaseDate"]] = "2026-10-01"
	row[cols["purchasePrice"]] = "12999.00"
	row[cols["status"]] = "在用"

	item, warnMsg, errMsg := parseAssetImportRow(row, cols, catMap, locMap, existingCodes, seenCodes, 2, 100)
	assert.Empty(t, errMsg)
	assert.Contains(t, warnMsg, "耐用品数量固定为 1")
	assert.Equal(t, int64(11), item.CategoryID)
	assert.Equal(t, int64(22), item.LocationID)
	assert.Equal(t, "1", item.Quantity.String())
	assert.NotNil(t, item.SearchPinyin)
	assert.NotNil(t, item.OwnerUserID)

	// 2. 缺名称
	badRow := make([]string, len(importTemplateHeaders))
	badRow[cols["kind"]] = "消耗品"
	_, _, errMsg = parseAssetImportRow(badRow, cols, catMap, locMap, existingCodes, seenCodes, 3, 100)
	assert.Contains(t, errMsg, "名称不能为空")

	// 3. 负数量
	negRow := make([]string, len(importTemplateHeaders))
	negRow[cols["name"]] = "打印纸"
	negRow[cols["kind"]] = "消耗品"
	negRow[cols["quantity"]] = "-2"
	_, _, errMsg = parseAssetImportRow(negRow, cols, catMap, locMap, existingCodes, seenCodes, 4, 100)
	assert.Contains(t, errMsg, "必须大于 0")

	// 4. 非法日期
	dateRow := make([]string, len(importTemplateHeaders))
	dateRow[cols["name"]] = "鼠标"
	dateRow[cols["kind"]] = "耐用品"
	dateRow[cols["purchaseDate"]] = "not-a-date"
	_, _, errMsg = parseAssetImportRow(dateRow, cols, catMap, locMap, existingCodes, seenCodes, 5, 100)
	assert.Contains(t, errMsg, "日期格式不正确")

	// 5. 重复资产编码
	dupRow := make([]string, len(importTemplateHeaders))
	dupRow[cols["name"]] = "耳机"
	dupRow[cols["kind"]] = "耐用品"
	dupRow[cols["assetCode"]] = "AST-EXIST"
	_, _, errMsg = parseAssetImportRow(dupRow, cols, catMap, locMap, existingCodes, seenCodes, 6, 100)
	assert.Contains(t, errMsg, "已存在")
}
