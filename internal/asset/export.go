package asset

import (
	"context"
	"strings"
	"time"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
)

var assetExportHeaders = []string{
	"资产编码", "名称", "类型", "分类", "位置", "品牌", "型号", "规格",
	"条码", "SN", "单位", "数量", "预警数量", "购买日期", "购买价格",
	"币种", "购买渠道", "当前价值", "保修截止", "到期日期", "状态", "标签", "备注",
}

func (s *ItemService) Export(ctx context.Context, query AssetItemQueryDTO, session *cauth.Session) ([]string, [][]string, error) {
	q := s.scoped(ctx, session)
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(name LIKE ? OR brand LIKE ? OR model LIKE ? OR spec LIKE ? OR asset_code LIKE ? OR sn LIKE ? OR barcode LIKE ? OR tags LIKE ? OR search_pinyin LIKE ? OR search_initials LIKE ?)",
			like, like, like, like, like, like, like, like, like, like)
	}
	if query.CategoryID != nil && *query.CategoryID > 0 {
		q = q.Where("category_id = ?", int64(*query.CategoryID))
	}
	if query.LocationID != nil && *query.LocationID > 0 {
		q = q.Where("location_id = ?", int64(*query.LocationID))
	}
	if kwKind := strings.ToUpper(strings.TrimSpace(query.Kind)); kwKind != "" {
		q = q.Where("kind = ?", kwKind)
	}
	if st := strings.ToUpper(strings.TrimSpace(query.Status)); st != "" {
		q = q.Where("status = ?", st)
	}
	if query.FromDate != nil {
		q = q.Where("purchase_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("purchase_date <= ?", query.ToDate.Time)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError, "导出记录超过 50000 行，请缩小筛选范围")
	}

	var items []model.AssetItem
	if err := q.Order("update_time DESC, id DESC").Limit(export.MaxExportRows).Find(&items).Error; err != nil {
		return nil, nil, err
	}

	catNames := map[int64]string{}
	locNames := map[int64]string{}
	if session != nil && session.TenantID != nil {
		var cats []model.AssetCategory
		if err := s.db.WithContext(ctx).Select("id, name").Where("tenant_id = ?", *session.TenantID).Find(&cats).Error; err == nil {
			for _, c := range cats {
				catNames[c.ID] = c.Name
			}
		}
		var locs []model.AssetLocation
		if err := s.db.WithContext(ctx).Select("id, name").Where("tenant_id = ?", *session.TenantID).Find(&locs).Error; err == nil {
			for _, l := range locs {
				locNames[l.ID] = l.Name
			}
		}
	}

	rows := make([][]string, 0, len(items))
	for _, it := range items {
		kindLabel := it.Kind
		if it.Kind == "DURABLE" {
			kindLabel = "耐用品"
		} else if it.Kind == "CONSUMABLE" {
			kindLabel = "消耗品"
		}
		stLabel := it.Status
		if lbl, ok := assetStatusText[it.Status]; ok {
			stLabel = lbl
		}
		rows = append(rows, []string{
			strVal(it.AssetCode),
			it.Name,
			kindLabel,
			catNames[it.CategoryID],
			locNames[it.LocationID],
			strVal(it.Brand),
			strVal(it.Model),
			strVal(it.Spec),
			strVal(it.Barcode),
			strVal(it.SN),
			it.Unit,
			it.Quantity.String(),
			nullDecStr(it.WarnQuantity),
			dateVal(it.PurchaseDate),
			nullDecStr(it.PurchasePrice),
			it.Currency,
			strVal(it.PurchaseChannel),
			nullDecStr(it.CurrentValue),
			dateVal(it.WarrantyEnd),
			dateVal(it.ExpireDate),
			stLabel,
			strVal(it.Tags),
			strVal(it.Remark),
		})
	}
	return assetExportHeaders, rows, nil
}

func strVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func dateVal(p *time.Time) string {
	if p == nil {
		return ""
	}
	return p.Format("2006-01-02")
}

func nullDecStr(d decimal.NullDecimal) string {
	if !d.Valid {
		return ""
	}
	return d.Decimal.String()
}
