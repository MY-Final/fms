package relay

import (
	"context"
	"time"

	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/timeline"
	"fms-go/internal/model"
)

// Timeline 汇总中转充值与结算两类日历事件。
func (s *Service) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var rows []model.RelayRecharge
	if err := s.db.WithContext(ctx).
		Where("(paid_time >= ? AND paid_time < ?) OR (settled_time >= ? AND settled_time < ?)",
			start, end, start, end).
		Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows)*2)
	for _, row := range rows {
		platform := row.Platform
		link := "/relay/recharges?date=" + timeline.Key(row.PaidTime)
		if !row.PaidTime.Before(start) && row.PaidTime.Before(end) {
			event := timeline.NewEvent(row.PaidTime, "RELAY", "RELAY_RECHARGE",
				"中转充值："+platform, row.ID, link)
			event = timeline.At(event, row.PaidTime)
			event = timeline.Money(event, row.Amount, "CNY")
			out = append(out, timeline.Text(event, row.AccountLabel))
		}
		if row.SettledTime != nil && !row.SettledTime.Before(start) && row.SettledTime.Before(end) {
			settled := *row.SettledTime
			event := timeline.NewEvent(settled, "RELAY", "RELAY_SETTLE",
				"充值结算："+platform, row.ID, link)
			event = timeline.At(event, settled)
			event = timeline.Money(event, row.CreditAmount.Decimal, row.CreditCurrency)
			out = append(out, timeline.Text(event, row.SettlementMonth))
		}
	}
	return out, nil
}

// Timeline 汇总站点收入到账事件。
func (s *RevenueService) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var rows []model.SiteRevenue
	if err := s.db.WithContext(ctx).
		Where("received_time >= ? AND received_time < ?", start, end).
		Order("received_time DESC").Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows))
	for _, row := range rows {
		link := "/relay/revenues?date=" + timeline.Key(row.ReceivedTime)
		event := timeline.NewEvent(row.ReceivedTime, "SITE", "SITE_REVENUE",
			"收入到账："+row.SiteName, row.ID, link)
		event = timeline.At(event, row.ReceivedTime)
		event = timeline.Money(event, row.Amount, "CNY")
		out = append(out, timeline.Text(event, row.CustomerName))
	}
	return out, nil
}

// Timeline 汇总站点签到奖励事件。
func (s *CheckinService) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var rows []model.SiteCheckinReward
	if err := s.db.WithContext(ctx).
		Where("checkin_date >= ? AND checkin_date < ?", start, end).
		Order("checkin_date DESC").Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows))
	for _, row := range rows {
		link := "/relay/checkins?date=" + timeline.Key(row.CheckinDate)
		event := timeline.NewEvent(row.CheckinDate, "SITE", "SITE_CHECKIN",
			"签到奖励："+row.SiteName, row.ID, link)
		event = timeline.Money(event, row.QuotaAmount, row.QuotaCurrency)
		out = append(out, timeline.Text(event, row.CustomerName))
	}
	return out, nil
}

// Timeline 汇总运营成本缴费与到期两类日历事件。
func (s *CostService) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var rows []model.SiteOperatingCost
	if err := s.db.WithContext(ctx).
		Where("(paid_date >= ? AND paid_date < ?) OR (expire_date >= ? AND expire_date < ?)",
			start, end, start, end).
		Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(rows)*2)
	for _, row := range rows {
		if !row.PaidDate.Before(start) && row.PaidDate.Before(end) {
			link := "/relay/costs?date=" + timeline.Key(row.PaidDate)
			event := timeline.NewEvent(row.PaidDate, "SITE", "SITE_COST_PAYMENT",
				"运营成本缴费："+row.Name, row.ID, link)
			event = timeline.At(event, row.PaidDate)
			event = timeline.Money(event, row.CnyAmount, "CNY")
			out = append(out, timeline.Text(event, row.Provider))
		}
		if row.ExpireDate != nil && !row.ExpireDate.Before(start) && row.ExpireDate.Before(end) {
			expire := *row.ExpireDate
			link := "/relay/costs?date=" + timeline.Key(expire)
			event := timeline.NewEvent(expire, "SITE", "SITE_COST_EXPIRE",
				"运营成本到期："+row.Name, row.ID, link)
			event = timeline.Money(event, row.CnyAmount, "CNY")
			out = append(out, timeline.Text(event, row.Provider))
		}
	}
	return out, nil
}
