package relay

import (
	"context"
	"net/url"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
)

// Search 中转充值：匹配平台、账号标签、流水号与备注。
func (s *Service) Search(ctx context.Context, keyword string, limit int,
	_ *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID             int64
		Platform       string
		AccountLabel   *string
		TransactionNo  *string
		Amount         decimal.Decimal
		SettlementType string
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&model.RelayRecharge{}).
		Select("id, platform, account_label, transaction_no, amount, settlement_type").
		Where("(platform LIKE ? ESCAPE '!' OR account_label LIKE ? ESCAPE '!' OR transaction_no LIKE ? ESCAPE '!' OR remark LIKE ? ESCAPE '!')",
			like, like, like, like).
		Order("paid_time DESC, id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := []string{r.Platform}
		if r.AccountLabel != nil && strings.TrimSpace(*r.AccountLabel) != "" {
			parts = append(parts, strings.TrimSpace(*r.AccountLabel))
		}
		if r.TransactionNo != nil && strings.TrimSpace(*r.TransactionNo) != "" {
			parts = append(parts, strings.TrimSpace(*r.TransactionNo))
		}
		parts = append(parts, "¥"+r.Amount.Round(2).String())
		out = append(out, search.Item{
			Module: "relay", ModuleLabel: "中转充值", ID: api.ID(r.ID),
			Title: "中转充值：" + r.Platform, Subtitle: strings.Join(parts, " · "),
			URL: "/relay/recharges?q=" + url.QueryEscape(r.Platform),
		})
	}
	return out, nil
}

// Search 站点收入：匹配站点、客户、交易号与备注。
func (s *RevenueService) Search(ctx context.Context, keyword string, limit int,
	_ *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID           int64
		SiteName     string
		Source       string
		CustomerName *string
		TradeNo      *string
		Amount       decimal.Decimal
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&model.SiteRevenue{}).
		Select("id, site_name, source, customer_name, trade_no, amount").
		Where("(site_name LIKE ? ESCAPE '!' OR customer_name LIKE ? ESCAPE '!' OR trade_no LIKE ? ESCAPE '!' OR remark LIKE ? ESCAPE '!')",
			like, like, like, like).
		Order("received_time DESC, id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := []string{r.SiteName, revenueSourceLabel(r.Source)}
		if r.CustomerName != nil && strings.TrimSpace(*r.CustomerName) != "" {
			parts = append(parts, strings.TrimSpace(*r.CustomerName))
		}
		if r.TradeNo != nil && strings.TrimSpace(*r.TradeNo) != "" {
			parts = append(parts, strings.TrimSpace(*r.TradeNo))
		}
		parts = append(parts, "¥"+r.Amount.Round(2).String())
		out = append(out, search.Item{
			Module: "revenue", ModuleLabel: "站点收入", ID: api.ID(r.ID),
			Title: "收入：" + r.SiteName, Subtitle: strings.Join(parts, " · "),
			URL: "/relay/revenues?q=" + url.QueryEscape(r.SiteName),
		})
	}
	return out, nil
}

// Search 签到奖励：匹配站点、客户与备注。
func (s *CheckinService) Search(ctx context.Context, keyword string, limit int,
	_ *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID            int64
		SiteName      string
		CustomerName  *string
		CheckinDate   time.Time
		CheckinCount  int
		QuotaAmount   decimal.Decimal
		QuotaCurrency string
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&model.SiteCheckinReward{}).
		Select("id, site_name, customer_name, checkin_date, checkin_count, quota_amount, quota_currency").
		Where("(site_name LIKE ? ESCAPE '!' OR customer_name LIKE ? ESCAPE '!' OR remark LIKE ? ESCAPE '!')",
			like, like, like).
		Order("checkin_date DESC, id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := []string{r.SiteName, r.CheckinDate.Format(api.DateLayout)}
		if r.CustomerName != nil && strings.TrimSpace(*r.CustomerName) != "" {
			parts = append(parts, strings.TrimSpace(*r.CustomerName))
		}
		parts = append(parts, r.QuotaAmount.Round(2).String()+" "+r.QuotaCurrency)
		out = append(out, search.Item{
			Module: "checkin", ModuleLabel: "签到奖励", ID: api.ID(r.ID),
			Title: "签到：" + r.SiteName, Subtitle: strings.Join(parts, " · "),
			URL: "/relay/checkins?q=" + url.QueryEscape(r.SiteName),
		})
	}
	return out, nil
}

// Search 运营成本：匹配名称、服务商与备注。
func (s *CostService) Search(ctx context.Context, keyword string, limit int,
	_ *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID       int64
		Name     string
		CostType string
		Provider *string
		CnyAmount decimal.Decimal
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&model.SiteOperatingCost{}).
		Select("id, name, cost_type, provider, cny_amount").
		Where("(name LIKE ? ESCAPE '!' OR provider LIKE ? ESCAPE '!' OR remark LIKE ? ESCAPE '!')",
			like, like, like).
		Order("paid_date DESC, id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := []string{r.Name, r.CostType}
		if r.Provider != nil && strings.TrimSpace(*r.Provider) != "" {
			parts = append(parts, strings.TrimSpace(*r.Provider))
		}
		parts = append(parts, "¥"+r.CnyAmount.Round(2).String())
		out = append(out, search.Item{
			Module: "cost", ModuleLabel: "运营成本", ID: api.ID(r.ID),
			Title: "运营成本：" + r.Name, Subtitle: strings.Join(parts, " · "),
			URL: "/relay/costs?q=" + url.QueryEscape(r.Name),
		})
	}
	return out, nil
}

func revenueSourceLabel(source string) string {
	switch source {
	case "topup":
		return "充值"
	case "subscription":
		return "套餐订阅"
	case "redemption":
		return "兑换"
	case "manual":
		return "手动入账"
	default:
		return source
	}
}
