package asset

import (
	"context"
	"time"

	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/timeline"
	"fms-go/internal/model"
)

// inactiveAssetStatuses 已售出/报废/耗尽/丢失的资产不再产生到期事件。
var inactiveAssetStatuses = []string{"SOLD", "SCRAPPED", "DEPLETED", "LOST"}

// Timeline 汇总资产购入、保修到期与过期三类日历事件。
func (s *ItemService) Timeline(ctx context.Context, start, end time.Time,
	session *cauth.Session) ([]timeline.Event, error) {
	var rows []model.AssetItem
	if err := s.scoped(ctx, session).
		Where("((purchase_date >= ? AND purchase_date < ?)"+
			" OR (warranty_end >= ? AND warranty_end < ?)"+
			" OR (expire_date >= ? AND expire_date < ?))",
			start, end, start, end, start, end).
		Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows)*2)
	for _, row := range rows {
		if row.PurchaseDate != nil && within(*row.PurchaseDate, start, end) {
			link := "/assets?date=" + timeline.Key(*row.PurchaseDate)
			event := timeline.NewEvent(*row.PurchaseDate, "ASSET", "ASSET_PURCHASE",
				"购入："+row.Name, row.ID, link)
			out = append(out, timeline.Money(event, row.PurchasePrice.Decimal, row.Currency))
		}
		if containsStatus(row.Status, inactiveAssetStatuses) {
			continue
		}
		if row.WarrantyEnd != nil && within(*row.WarrantyEnd, start, end) {
			event := timeline.NewEvent(*row.WarrantyEnd, "ASSET", "ASSET_WARRANTY",
				"保修到期："+row.Name, row.ID, "/assets")
			out = append(out, timeline.Text(event, row.Brand))
		}
		if row.ExpireDate != nil && within(*row.ExpireDate, start, end) {
			event := timeline.NewEvent(*row.ExpireDate, "ASSET", "ASSET_EXPIRE",
				"权益到期："+row.Name, row.ID, "/assets")
			out = append(out, timeline.Text(event, row.Brand))
		}
	}
	return out, nil
}

func within(value, start, end time.Time) bool {
	return !value.Before(start) && value.Before(end)
}

func containsStatus(status string, blocked []string) bool {
	for _, item := range blocked {
		if status == item {
			return true
		}
	}
	return false
}
