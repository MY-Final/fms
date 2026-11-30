package shopping

import (
	"context"
	"time"

	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/api"
	"fms-go/internal/common/scope"
	"fms-go/internal/common/timeline"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
)

// Timeline 汇总购物清单的购买与入库时间，方便回顾「哪天买了什么」。
func (s *Service) Timeline(ctx context.Context, start, end time.Time,
	session *cauth.Session) ([]timeline.Event, error) {
	q := s.db.WithContext(ctx).Model(&model.ShoppingItem{})
	if session != nil && session.TenantID != nil &&
		scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("create_by = ?", session.UserID)
	}
	var rows []model.ShoppingItem
	if err := q.
		Where("(purchased_at >= ? AND purchased_at < ?) OR (stocked_at >= ? AND stocked_at < ?)",
			start, end, start, end).
		Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows)*2)
	for _, row := range rows {
		if row.PurchasedAt != nil && inRange(*row.PurchasedAt, start, end) {
			link := "/shopping"
			event := timeline.NewEvent(*row.PurchasedAt, "SHOPPING", "SHOPPING_PURCHASED",
				"已购买："+row.Name, row.ID, link)
			event = timeline.At(event, *row.PurchasedAt)
			out = append(out, timeline.Text(event, quantityLabel(row.Quantity, row.Unit)))
		}
		if row.StockedAt != nil && inRange(*row.StockedAt, start, end) {
			link := "/shopping"
			event := timeline.NewEvent(*row.StockedAt, "SHOPPING", "SHOPPING_STOCKED",
				"已入库："+row.Name, row.ID, link)
			event = timeline.At(event, *row.StockedAt)
			out = append(out, timeline.Text(event, row.Remark))
		}
	}
	return out, nil
}

func quantityLabel(quantity decimal.Decimal, unit string) *string {
	label := quantity.String()
	if unit != "" {
		label = label + " " + unit
	}
	return api.StrPtr(label)
}

func inRange(value, start, end time.Time) bool {
	return !value.Before(start) && value.Before(end)
}
