package bill

import (
	"context"
	"time"

	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/timeline"
	"fms-go/internal/model"
)

// Timeline 汇总周期账单应还日与已还款两类日历事件。
func (s *Service) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var items []model.BillItem
	if err := s.db.WithContext(ctx).
		Where("status = ? AND next_due_date >= ? AND next_due_date < ?", "ACTIVE", start, end).
		Order("next_due_date ASC").Limit(300).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(items))
	for _, row := range items {
		link := "/bills?date=" + timeline.Key(row.NextDueDate)
		event := timeline.NewEvent(row.NextDueDate, "BILL", "BILL_DUE",
			"账单应还："+row.Name, row.ID, link)
		event = timeline.Money(event, row.Amount.Decimal, "")
		out = append(out, timeline.Text(event, row.PaymentChannel))
	}

	var payments []model.BillPayment
	if err := s.db.WithContext(ctx).
		Where("paid_date >= ? AND paid_date < ?", start, end).
		Order("paid_date DESC").Order("id DESC").Limit(300).Find(&payments).Error; err != nil {
		return nil, err
	}
	for _, row := range payments {
		link := "/bills?date=" + timeline.Key(row.PaidDate)
		event := timeline.NewEvent(row.PaidDate, "BILL", "BILL_PAYMENT",
			"已还款："+row.BillName, row.ID, link)
		event = timeline.Money(event, row.Amount, "")
		out = append(out, timeline.Text(event, row.PaymentChannel))
	}
	return out, nil
}
