package shopping

import (
	"context"
	"strings"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/importer"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var shoppingImportHeaders = []string{"名称", "分类", "数量", "单位", "状态", "备注"}

var shoppingImportSample = []string{
	"示例物品", "", "1", "件", "待买", "导入示例行，可删除后填写",
}

var shoppingImportAliases = map[string]string{
	"名称": "name", "name": "name",
	"分类": "category", "category": "category",
	"数量": "quantity", "quantity": "quantity",
	"单位": "unit", "unit": "unit",
	"状态": "status", "status": "status",
	"备注": "remark", "remark": "remark",
}

var shoppingStatusImport = map[string]string{
	"TODO": "TODO", "待买": "TODO", "未买": "TODO",
	"DONE": "DONE", "已买": "DONE", "已购买": "DONE",
}

// BuildImportTemplate 返回购物清单导入模板的表头与示例行。
func BuildImportTemplate() ([]string, []string) {
	return shoppingImportHeaders, shoppingImportSample
}

// Import 批量导入购物清单，分类按名称匹配现有资产分类。
func (s *Service) Import(ctx context.Context, fileBytes []byte, filename, mode string,
	session *cauth.Session) (importer.Result, error) {
	if session == nil || session.TenantID == nil {
		return importer.Result{}, appErrors.New(appErrors.Unauthorized)
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "skip"
	}
	if mode != "skip" && mode != "strict" {
		return importer.Result{}, appErrors.NewMsg(appErrors.ParamError, "不支持的导入模式")
	}

	raw, err := importer.ParseRows(fileBytes, filename)
	if err != nil {
		return importer.Result{}, err
	}
	dataRows, err := importer.DataRows(raw)
	if err != nil {
		return importer.Result{}, err
	}
	cols, err := importer.MapHeaders(raw[0], shoppingImportAliases, map[string]string{"name": "名称"})
	if err != nil {
		return importer.Result{}, err
	}

	catMap, err := s.importCategories(ctx, *session.TenantID)
	if err != nil {
		return importer.Result{}, err
	}

	res := importer.NewResult(len(dataRows))
	valid := make([]model.ShoppingItem, 0, len(dataRows))
	for idx, row := range dataRows {
		rowNum := idx + 2
		if importer.IsEmptyRow(row) {
			res.Skipped++
			continue
		}
		item, warn, errMsg := buildShoppingImportRow(row, cols, catMap)
		if errMsg != "" {
			res.AddError(rowNum, errMsg)
			continue
		}
		res.AddWarning(rowNum, warn)
		valid = append(valid, item)
	}
	if mode == "strict" && res.Failed > 0 {
		res.Skipped = res.Total - res.Failed
		return *res, nil
	}
	if len(valid) > 0 {
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for i := range valid {
				if err := tx.Create(&valid[i]).Error; err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return importer.Result{}, err
		}
	}
	res.Success = len(valid)
	return *res, nil
}

func (s *Service) importCategories(ctx context.Context, tenantID int64) (map[string]int64, error) {
	var cats []model.AssetCategory
	if err := s.db.WithContext(ctx).Select("id, name").
		Where("tenant_id = ?", tenantID).Find(&cats).Error; err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(cats))
	for _, category := range cats {
		out[strings.TrimSpace(category.Name)] = category.ID
	}
	return out, nil
}

func buildShoppingImportRow(row []string, cols map[string]int, catMap map[string]int64) (model.ShoppingItem, string, string) {
	name := importer.Cell(row, cols, "name")
	if name == "" {
		return model.ShoppingItem{}, "", "名称不能为空"
	}
	if err := importer.MaxRunes(name, 100, "名称"); err != nil {
		return model.ShoppingItem{}, "", err.Error()
	}

	var warning string
	var categoryID int64
	if categoryName := importer.Cell(row, cols, "category"); categoryName != "" {
		if id, ok := catMap[categoryName]; ok {
			categoryID = id
		} else {
			warning = "分类「" + categoryName + "」未匹配，已留空"
		}
	}

	quantity := decimal.NewFromInt(1)
	if raw := importer.Cell(row, cols, "quantity"); raw != "" {
		parsed, err := decimal.NewFromString(raw)
		if err != nil {
			return model.ShoppingItem{}, "", "数量格式不正确"
		}
		if parsed.LessThanOrEqual(decimal.Zero) {
			return model.ShoppingItem{}, "", "数量必须大于 0"
		}
		quantity = parsed.Round(3)
	}

	status, ok := importer.ParseEnum(importer.Cell(row, cols, "status"), "状态", shoppingStatusImport)
	if !ok {
		return model.ShoppingItem{}, "", "状态不合法（待买/已买）"
	}
	if status == "" {
		status = "TODO"
	}

	unit := importer.Cell(row, cols, "unit")
	if unit == "" {
		unit = "件"
	}
	remark := importer.Cell(row, cols, "remark")
	if err := importer.MaxRunes(remark, 500, "备注"); err != nil {
		return model.ShoppingItem{}, "", err.Error()
	}

	return model.ShoppingItem{
		Name:       name,
		CategoryID: categoryID,
		Quantity:   quantity,
		Unit:       unit,
		Status:     status,
		Source:     "MANUAL",
		StockedIn:  0,
		Remark:     importer.Str(remark),
	}, warning, ""
}
