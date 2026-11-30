package relay

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"

	"github.com/shopspring/decimal"
)

// CustomerQueryDTO 客户台账筛选条件。
type CustomerQueryDTO struct {
	Keyword         string `json:"keyword"`
	SiteName        string `json:"siteName"`
	OnlyWithPending bool   `json:"onlyWithPending"`
}

// CustomerVO 是按客户聚合的消费与签到概览。
type CustomerVO struct {
	CustomerName    string      `json:"customerName"`
	SiteNames       []string    `json:"siteNames"`
	RevenueCount    int64       `json:"revenueCount"`
	TotalAmount     api.Decimal `json:"totalAmount"`
	AvgAmount       api.Decimal `json:"avgAmount"`
	PendingAmount   api.Decimal `json:"pendingAmount"`
	PendingCount    int64       `json:"pendingCount"`
	CheckinTimes    int64       `json:"checkinTimes"`
	CheckinQuota    api.Decimal `json:"checkinQuota"`
	CheckinCurrency *string     `json:"checkinCurrency"`
	FirstOrderAt    *api.Time   `json:"firstOrderAt"`
	LastOrderAt     *api.Time   `json:"lastOrderAt"`
	SilentDays      int         `json:"silentDays"`
}

// CustomerPageVO 是一页客户 + 当前筛选条件下的整体统计。
type CustomerPageVO struct {
	Customers []CustomerVO `json:"customers"`
	Total     int64        `json:"total"`
	Current   int          `json:"current"`
	Size      int          `json:"size"`

	CustomerCount int64       `json:"customerCount"`
	ActiveCount   int64       `json:"activeCount"`
	SilentCount   int64       `json:"silentCount"`
	TotalRevenue  api.Decimal `json:"totalRevenue"`
	TotalPending  api.Decimal `json:"totalPending"`
}

// customerSilentDays 超过这个天数没下单就算沉默客户。
const customerSilentDays = 30

// Customers 按 customer_name 聚合站点收入与签到奖励。
func (s *RevenueService) Customers(ctx context.Context, page api.PageQuery,
	query CustomerQueryDTO, session *cauth.Session) (CustomerPageVO, error) {
	if session == nil || session.TenantID == nil {
		return CustomerPageVO{}, appErrors.New(appErrors.Unauthorized)
	}
	tenantID := *session.TenantID
	// 聚合需要 GROUP BY，这里用原生条件显式带 tenant_id，不依赖查询回调。
	db := s.db.WithContext(tenant.WithIgnore(ctx))
	base := db.Table("site_revenue").
		Where("tenant_id = ? AND deleted = 0 AND customer_name IS NOT NULL AND customer_name <> ''", tenantID)
	if site := strings.TrimSpace(query.SiteName); site != "" {
		base = base.Where("site_name = ?", site)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		base = base.Where("customer_name LIKE ?", "%"+keyword+"%")
	}
	if query.OnlyWithPending {
		base = base.Where("status = ?", "PENDING")
	}

	var total int64
	countQuery := db.Table("site_revenue").
		Where("tenant_id = ? AND deleted = 0 AND customer_name IS NOT NULL AND customer_name <> ''", tenantID)
	if site := strings.TrimSpace(query.SiteName); site != "" {
		countQuery = countQuery.Where("site_name = ?", site)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		countQuery = countQuery.Where("customer_name LIKE ?", "%"+keyword+"%")
	}
	if query.OnlyWithPending {
		countQuery = countQuery.Where("status = ?", "PENDING")
	}
	if err := countQuery.Distinct("customer_name").Count(&total).Error; err != nil {
		return CustomerPageVO{}, err
	}

	type aggRow struct {
		CustomerName  string
		Sites         string
		RevenueCount  int64
		TotalAmount   string
		PendingAmount string
		PendingCount  int64
		FirstAt       *time.Time
		LastAt        *time.Time
	}
	var rows []aggRow
	if total > 0 {
		if err := base.
			Select(`customer_name,
				GROUP_CONCAT(DISTINCT site_name ORDER BY site_name SEPARATOR ',') AS sites,
				COUNT(*) AS revenue_count,
				CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total_amount,
				CAST(COALESCE(SUM(CASE WHEN status = 'PENDING' THEN amount ELSE 0 END), 0) AS CHAR) AS pending_amount,
				COALESCE(SUM(CASE WHEN status = 'PENDING' THEN 1 ELSE 0 END), 0) AS pending_count,
				MIN(received_time) AS first_at,
				MAX(received_time) AS last_at`).
			Group("customer_name").
			Order("SUM(amount) DESC, customer_name ASC").
			Offset(int(page.Offset())).Limit(int(page.Size)).
			Scan(&rows).Error; err != nil {
			return CustomerPageVO{}, err
		}
	}

	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.CustomerName)
	}
	checkins, err := s.customerCheckins(ctx, tenantID, names)
	if err != nil {
		return CustomerPageVO{}, err
	}

	now := time.Now()
	out := make([]CustomerVO, 0, len(rows))
	for _, row := range rows {
		totalAmount := parseMoney(row.TotalAmount)
		pendingAmount := parseMoney(row.PendingAmount)
		avg := decimal.Zero
		if row.RevenueCount > 0 {
			avg = totalAmount.Div(decimal.NewFromInt(row.RevenueCount)).Round(2)
		}
		vo := CustomerVO{
			CustomerName:  row.CustomerName,
			SiteNames:     splitSites(row.Sites),
			RevenueCount:  row.RevenueCount,
			TotalAmount:   api.Dec(totalAmount),
			AvgAmount:     api.Dec(avg),
			PendingAmount: api.Dec(pendingAmount),
			PendingCount:  row.PendingCount,
			FirstOrderAt:  toAPITime(row.FirstAt),
			LastOrderAt:   toAPITime(row.LastAt),
		}
		if row.LastAt != nil {
			vo.SilentDays = int(dayDiff(*row.LastAt, now))
		}
		if stat, ok := checkins[row.CustomerName]; ok {
			vo.CheckinTimes = stat.Times
			vo.CheckinQuota = api.Dec(stat.Quota)
			if stat.Currency != "" {
				currency := stat.Currency
				vo.CheckinCurrency = &currency
			}
		}
		out = append(out, vo)
	}

	summary, err := s.customerSummary(ctx, tenantID)
	if err != nil {
		return CustomerPageVO{}, err
	}
	return CustomerPageVO{
		Customers:     out,
		Total:         total,
		Current:       int(page.Current),
		Size:          int(page.Size),
		CustomerCount: summary.count,
		ActiveCount:   summary.active,
		SilentCount:   summary.silent,
		TotalRevenue:  api.Dec(summary.revenue),
		TotalPending:  api.Dec(summary.pending),
	}, nil
}

type checkinStat struct {
	Times    int64
	Quota    decimal.Decimal
	Currency string
}

func (s *RevenueService) customerCheckins(ctx context.Context, tenantID int64,
	names []string) (map[string]checkinStat, error) {
	out := make(map[string]checkinStat, len(names))
	if len(names) == 0 {
		return out, nil
	}
	type row struct {
		CustomerName string
		Times        int64
		Quota        string
		Currency     string
	}
	var rows []row
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Table("site_checkin_reward").
		Select(`customer_name, COUNT(*) AS times,
			CAST(COALESCE(SUM(quota_amount), 0) AS CHAR) AS quota,
			MAX(quota_currency) AS currency`).
		Where("tenant_id = ? AND deleted = 0 AND customer_name IN ?", tenantID, names).
		Group("customer_name").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.CustomerName] = checkinStat{
			Times: row.Times, Quota: parseMoney(row.Quota), Currency: row.Currency,
		}
	}
	return out, nil
}

type customerSummary struct {
	count   int64
	active  int64
	silent  int64
	revenue decimal.Decimal
	pending decimal.Decimal
}

func (s *RevenueService) customerSummary(ctx context.Context, tenantID int64) (customerSummary, error) {
	type row struct {
		Count   int64
		Active  int64
		Revenue string
		Pending string
	}
	var result row
	cutoff := time.Now().AddDate(0, 0, -customerSilentDays)
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Table("site_revenue").
		Select(`COUNT(DISTINCT customer_name) AS count,
			COUNT(DISTINCT CASE WHEN received_time >= ? THEN customer_name END) AS active,
			CAST(COALESCE(SUM(amount), 0) AS CHAR) AS revenue,
			CAST(COALESCE(SUM(CASE WHEN status = 'PENDING' THEN amount ELSE 0 END), 0) AS CHAR) AS pending`, cutoff).
		Where("tenant_id = ? AND deleted = 0 AND customer_name IS NOT NULL AND customer_name <> ''", tenantID).
		Scan(&result).Error
	if err != nil {
		return customerSummary{}, err
	}
	return customerSummary{
		count:   result.Count,
		active:  result.Active,
		silent:  result.Count - result.Active,
		revenue: parseMoney(result.Revenue),
		pending: parseMoney(result.Pending),
	}, nil
}

func parseMoney(raw string) decimal.Decimal {
	value, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return decimal.Zero
	}
	return value
}

func splitSites(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}

func toAPITime(value *time.Time) *api.Time {
	if value == nil {
		return nil
	}
	converted := api.Time{Time: *value}
	return &converted
}

func dayDiff(from, to time.Time) int64 {
	start := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, from.Location())
	end := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, to.Location())
	return int64(end.Sub(start).Hours() / 24)
}
