package subscription

import (
	"context"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/timeline"
	"fms-go/internal/model"
)

// Timeline 汇总会员/订阅到期与续费缴费两类日历事件。
func (s *ItemService) Timeline(ctx context.Context, start, end time.Time,
	session *cauth.Session) ([]timeline.Event, error) {
	var rows []model.SubscriptionItem
	if err := s.scoped(ctx, session).
		Where("end_date >= ? AND end_date < ?", start, end).
		Order("end_date ASC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows))
	for _, row := range rows {
		if row.EndDate == nil {
			continue
		}
		link := "/subscriptions"
		event := timeline.NewEvent(*row.EndDate, "SUBSCRIPTION", "SUBSCRIPTION_EXPIRE",
			"会员到期："+row.Name, row.ID, link)
		event = timeline.Money(event, row.Fee, row.Currency)
		out = append(out, timeline.Text(event, api.StrPtr(row.Vendor)))
	}
	return out, nil
}

// Timeline 汇总订阅续费缴费事件。
func (s *PaymentService) Timeline(ctx context.Context, start, end time.Time,
	session *cauth.Session) ([]timeline.Event, error) {
	q := s.db.WithContext(ctx).Model(&model.SubscriptionPayment{}).
		Where("paid_date >= ? AND paid_date < ?", start, end)
	if s.items.selfOnly(ctx, session) {
		q = q.Where("create_by = ?", session.UserID)
	}
	var rows []model.SubscriptionPayment
	if err := q.Order("paid_date DESC").Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	names := s.itemNames(ctx, rows)
	out := make([]timeline.Event, 0, len(rows))
	for _, row := range rows {
		title := "续费缴费"
		if name := names[row.SubscriptionID]; name != "" {
			title = "续费缴费：" + name
		}
		link := "/subscriptions?date=" + timeline.Key(row.PaidDate)
		event := timeline.NewEvent(row.PaidDate, "SUBSCRIPTION", "SUBSCRIPTION_PAYMENT",
			title, row.ID, link)
		event = timeline.Money(event, row.AmountCNY, row.Currency)
		out = append(out, timeline.Text(event, row.PaymentChannel))
	}
	return out, nil
}

func (s *PaymentService) itemNames(ctx context.Context, rows []model.SubscriptionPayment) map[int64]string {
	ids := make([]int64, 0, len(rows))
	seen := make(map[int64]bool, len(rows))
	for _, row := range rows {
		if !seen[row.SubscriptionID] {
			seen[row.SubscriptionID] = true
			ids = append(ids, row.SubscriptionID)
		}
	}
	names := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return names
	}
	var items []model.SubscriptionItem
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&items).Error; err != nil {
		return names
	}
	for _, item := range items {
		names[item.ID] = item.Name
	}
	return names
}
