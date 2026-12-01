package relay

import (
	"context"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"

	"github.com/shopspring/decimal"
)

// CampaignVO 是一次营销活动的收入汇总。
type CampaignVO struct {
	Campaign  string      `json:"campaign"`
	Orders    int64       `json:"orders"`
	Amount    api.Decimal `json:"amount"`
	Customers int64       `json:"customers"`
	AvgAmount api.Decimal `json:"avgAmount"`
	FirstAt   *api.Time   `json:"firstAt"`
	LastAt    *api.Time   `json:"lastAt"`
}

// CampaignListVO 活动效果列表 + 合计。
type CampaignListVO struct {
	Items       []CampaignVO `json:"items"`
	TotalAmount api.Decimal  `json:"totalAmount"`
	TotalOrders int64        `json:"totalOrders"`
}

// Campaigns 按活动批次统计收入效果，只统计已收款订单。
func (s *RevenueService) Campaigns(ctx context.Context, session *cauth.Session) (CampaignListVO, error) {
	if session == nil || session.TenantID == nil {
		return CampaignListVO{}, appErrors.New(appErrors.Unauthorized)
	}
	type row struct {
		Campaign  string
		Orders    int64
		Amount    string
		Customers int64
		FirstAt   *time.Time
		LastAt    *time.Time
	}
	var rows []row
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Table("site_revenue").
		Select(`campaign,
			COUNT(*) AS orders,
			CAST(COALESCE(SUM(amount), 0) AS CHAR) AS amount,
			COUNT(DISTINCT customer_name) AS customers,
			MIN(received_time) AS first_at,
			MAX(received_time) AS last_at`).
		Where("tenant_id = ? AND deleted = 0 AND status = ? AND campaign IS NOT NULL AND campaign <> ''",
			*session.TenantID, "PAID").
		Group("campaign").
		Order("SUM(amount) DESC, campaign ASC").
		Scan(&rows).Error
	if err != nil {
		return CampaignListVO{}, err
	}

	out := CampaignListVO{Items: make([]CampaignVO, 0, len(rows))}
	total := decimal.Zero
	for _, r := range rows {
		amount := parseMoney(r.Amount)
		total = total.Add(amount)
		avg := decimal.Zero
		if r.Orders > 0 {
			avg = amount.Div(decimal.NewFromInt(r.Orders)).Round(2)
		}
		out.Items = append(out.Items, CampaignVO{
			Campaign:  r.Campaign,
			Orders:    r.Orders,
			Amount:    api.Dec(amount.Round(2)),
			Customers: r.Customers,
			AvgAmount: api.Dec(avg),
			FirstAt:   toAPITime(r.FirstAt),
			LastAt:    toAPITime(r.LastAt),
		})
		out.TotalOrders += r.Orders
	}
	out.TotalAmount = api.Dec(total.Round(2))
	return out, nil
}
