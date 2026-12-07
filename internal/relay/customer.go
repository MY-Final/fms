package relay

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CustomerQueryDTO 客户台账筛选条件。
type CustomerQueryDTO struct {
	Keyword         string `json:"keyword"`
	SiteName        string `json:"siteName"`
	OnlyWithPending bool   `json:"onlyWithPending"`
	Tag             string `json:"tag"`
}

// CustomerVO 是按客户（归并别名后）聚合的消费与签到概览。
type CustomerVO struct {
	CustomerName    string      `json:"customerName"`
	Aliases         []string    `json:"aliases"`
	Tags            []string    `json:"tags"`
	ProfileID       *api.ID     `json:"profileId"`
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
	Tags          []string    `json:"tags"`

	// 运营视角：近 30 天新客、静默 60 天以上、近 30 天下单客户与复购率。
	NewCustomers30d int64   `json:"newCustomers30d"`
	Silent60d       int64   `json:"silent60d"`
	RecentCustomers int64   `json:"recentCustomers"`
	RepeatRate      float64 `json:"repeatRate"`
}

// customerSilentDays 超过这个天数没下单就算沉默客户。
const customerSilentDays = 30

// customerBucket 聚合过程中的可变累计值。
type customerBucket struct {
	name     string
	profile  *customerProfile
	sites    map[string]struct{}
	count    int64
	total    decimal.Decimal
	pending  decimal.Decimal
	pendCnt  int64
	firstAt  *time.Time
	lastAt   *time.Time
	checkins int64
	quota    decimal.Decimal
	currency *string
}

// Customers 按客户聚合站点收入与签到奖励。
// 客户档案里的别名会先归并到主名，再统一聚合，同一个人的不同写法不会被拆开。
func (s *RevenueService) Customers(ctx context.Context, page api.PageQuery,
	query CustomerQueryDTO, session *cauth.Session) (CustomerPageVO, error) {
	if session == nil || session.TenantID == nil {
		return CustomerPageVO{}, appErrors.New(appErrors.Unauthorized)
	}
	tenantID := *session.TenantID
	db := s.db.WithContext(tenant.WithIgnore(ctx))

	profiles, err := s.listProfiles(ctx, tenantID)
	if err != nil {
		return CustomerPageVO{}, err
	}
	aliasToName := make(map[string]string)
	profileByName := make(map[string]*customerProfile, len(profiles))
	tagSet := make(map[string]struct{})
	for i := range profiles {
		profile := &profiles[i]
		profileByName[profile.Name] = profile
		for _, alias := range profile.Aliases {
			aliasToName[alias] = profile.Name
		}
		for _, tag := range profile.Tags {
			tagSet[tag] = struct{}{}
		}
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
	err = db.Table("site_revenue").
		Select(`customer_name,
			GROUP_CONCAT(DISTINCT site_name ORDER BY site_name SEPARATOR ',') AS sites,
			COUNT(*) AS revenue_count,
			CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total_amount,
			CAST(COALESCE(SUM(CASE WHEN status = 'PENDING' THEN amount ELSE 0 END), 0) AS CHAR) AS pending_amount,
			COALESCE(SUM(CASE WHEN status = 'PENDING' THEN 1 ELSE 0 END), 0) AS pending_count,
			MIN(received_time) AS first_at,
			MAX(received_time) AS last_at`).
		Where("tenant_id = ? AND deleted = 0 AND customer_name IS NOT NULL AND customer_name <> ''", tenantID).
		Group("customer_name").
		Scan(&rows).Error
	if err != nil {
		return CustomerPageVO{}, err
	}

	rawNames := make([]string, 0, len(rows))
	buckets := make(map[string]*customerBucket)
	for _, row := range rows {
		rawNames = append(rawNames, row.CustomerName)
		display := resolveDisplayName(row.CustomerName, aliasToName)
		bucket, ok := buckets[display]
		if !ok {
			bucket = &customerBucket{name: display, profile: profileByName[display], sites: map[string]struct{}{}}
			buckets[display] = bucket
		}
		bucket.count += row.RevenueCount
		bucket.total = bucket.total.Add(parseMoney(row.TotalAmount))
		bucket.pending = bucket.pending.Add(parseMoney(row.PendingAmount))
		bucket.pendCnt += row.PendingCount
		if row.FirstAt != nil && (bucket.firstAt == nil || row.FirstAt.Before(*bucket.firstAt)) {
			value := *row.FirstAt
			bucket.firstAt = &value
		}
		if row.LastAt != nil && (bucket.lastAt == nil || row.LastAt.After(*bucket.lastAt)) {
			value := *row.LastAt
			bucket.lastAt = &value
		}
		for _, site := range splitSites(row.Sites) {
			bucket.sites[site] = struct{}{}
		}
	}

	checkins, err := s.customerCheckins(ctx, tenantID, rawNames)
	if err != nil {
		return CustomerPageVO{}, err
	}
	for _, row := range rows {
		stat, ok := checkins[row.CustomerName]
		if !ok {
			continue
		}
		bucket := buckets[resolveDisplayName(row.CustomerName, aliasToName)]
		if bucket == nil {
			continue
		}
		bucket.checkins += stat.Times
		bucket.quota = bucket.quota.Add(stat.Quota)
		if bucket.currency == nil && stat.Currency != "" {
			currency := stat.Currency
			bucket.currency = &currency
		}
	}

	now := time.Now()
	all := make([]CustomerVO, 0, len(buckets))
	for _, bucket := range buckets {
		vo := CustomerVO{
			CustomerName:    bucket.name,
			Aliases:         []string{},
			Tags:            []string{},
			SiteNames:       []string{},
			RevenueCount:    bucket.count,
			TotalAmount:     api.Dec(bucket.total),
			PendingAmount:   api.Dec(bucket.pending),
			PendingCount:    bucket.pendCnt,
			CheckinTimes:    bucket.checkins,
			CheckinQuota:    api.Dec(bucket.quota),
			CheckinCurrency: bucket.currency,
			FirstOrderAt:    toAPITime(bucket.firstAt),
			LastOrderAt:     toAPITime(bucket.lastAt),
		}
		if bucket.count > 0 {
			vo.AvgAmount = api.Dec(bucket.total.Div(decimal.NewFromInt(bucket.count)).Round(2))
		}
		if bucket.profile != nil {
			profileID := api.ID(bucket.profile.ID)
			vo.ProfileID = &profileID
			vo.Aliases = bucket.profile.Aliases
			vo.Tags = bucket.profile.Tags
		}
		if bucket.lastAt != nil {
			vo.SilentDays = int(dayDiff(*bucket.lastAt, now))
		}
		for site := range bucket.sites {
			vo.SiteNames = append(vo.SiteNames, site)
		}
		sort.Strings(vo.SiteNames)
		all = append(all, vo)
	}

	filtered := make([]CustomerVO, 0, len(all))
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	site := strings.TrimSpace(query.SiteName)
	tag := strings.TrimSpace(query.Tag)
	for _, customer := range all {
		if keyword != "" && !customerMatchesKeyword(customer, keyword) {
			continue
		}
		if site != "" && !containsString(customer.SiteNames, site) {
			continue
		}
		if tag != "" && !containsString(customer.Tags, tag) {
			continue
		}
		if query.OnlyWithPending && customer.PendingCount == 0 {
			continue
		}
		filtered = append(filtered, customer)
	}

	sort.SliceStable(filtered, func(i, j int) bool {
		left := parseMoney(filtered[i].TotalAmount.String())
		right := parseMoney(filtered[j].TotalAmount.String())
		if !left.Equal(right) {
			return left.GreaterThan(right)
		}
		return filtered[i].CustomerName < filtered[j].CustomerName
	})

	summary := summarizeCustomers(filtered)
	newCustomers30d, silent60d, recentCustomers, repeatCustomers := customerOpsMetrics(
		db, tenantID, filtered, aliasToName, now)
	repeatRate := 0.0
	if recentCustomers > 0 {
		repeatRate = math.Round(float64(repeatCustomers)/float64(recentCustomers)*1000) / 10
	}
	start := int(page.Offset())
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + int(page.Size)
	if end > len(filtered) {
		end = len(filtered)
	}

	tags := make([]string, 0, len(tagSet))
	for item := range tagSet {
		tags = append(tags, item)
	}
	sort.Strings(tags)

	return CustomerPageVO{
		Customers:     filtered[start:end],
		Total:         int64(len(filtered)),
		Current:       int(page.Current),
		Size:          int(page.Size),
		CustomerCount: summary.count,
		ActiveCount:   summary.active,
		SilentCount:   summary.silent,
		TotalRevenue:  api.Dec(summary.revenue),
		TotalPending:  api.Dec(summary.pending),
		Tags:          tags,

		NewCustomers30d: newCustomers30d,
		Silent60d:       silent60d,
		RecentCustomers: recentCustomers,
		RepeatRate:      repeatRate,
	}, nil
}

type customerSummary struct {
	count   int64
	active  int64
	silent  int64
	revenue decimal.Decimal
	pending decimal.Decimal
}

func summarizeCustomers(customers []CustomerVO) customerSummary {
	out := customerSummary{count: int64(len(customers)), revenue: decimal.Zero, pending: decimal.Zero}
	for _, customer := range customers {
		if customer.SilentDays <= customerSilentDays {
			out.active++
		} else {
			out.silent++
		}
		out.revenue = out.revenue.Add(parseMoney(customer.TotalAmount.String()))
		out.pending = out.pending.Add(parseMoney(customer.PendingAmount.String()))
	}
	return out
}

// customerOpsMetrics 统计近 30 天新客、静默 60 天、近 30 天下单客户与复购人数。
func customerOpsMetrics(db *gorm.DB, tenantID int64, customers []CustomerVO,
	aliasToName map[string]string, now time.Time) (int64, int64, int64, int64) {
	since30 := now.AddDate(0, 0, -30)
	type recentRow struct {
		CustomerName string
		Cnt          int64
	}
	var rows []recentRow
	if err := db.Table("site_revenue").
		Select("customer_name, COUNT(*) AS cnt").
		Where("tenant_id = ? AND deleted = 0 AND status = 'PAID' AND amount > 0 AND received_time >= ? AND customer_name IS NOT NULL AND customer_name <> ''",
			tenantID, since30).
		Group("customer_name").Scan(&rows).Error; err != nil {
		return 0, 0, 0, 0
	}
	recentByName := make(map[string]int64, len(rows))
	for _, r := range rows {
		recentByName[resolveDisplayName(r.CustomerName, aliasToName)] += r.Cnt
	}
	var new30, silent60, recent, repeat int64
	for _, customer := range customers {
		if customer.FirstOrderAt != nil && !customer.FirstOrderAt.Time.Before(since30) {
			new30++
		}
		if customer.SilentDays > 60 {
			silent60++
		}
		if count := recentByName[customer.CustomerName]; count > 0 {
			recent++
			if count >= 2 {
				repeat++
			}
		}
	}
	return new30, silent60, recent, repeat
}

func resolveDisplayName(raw string, aliasToName map[string]string) string {
	if display, ok := aliasToName[raw]; ok {
		return display
	}
	return raw
}

func customerMatchesKeyword(customer CustomerVO, keyword string) bool {
	if strings.Contains(strings.ToLower(customer.CustomerName), keyword) {
		return true
	}
	for _, alias := range customer.Aliases {
		if strings.Contains(strings.ToLower(alias), keyword) {
			return true
		}
	}
	return false
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func splitSites(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	return strings.Split(value, ",")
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
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Table("site_checkin_detail").
		Select(`username AS customer_name, COUNT(*) AS times,
			CAST(COALESCE(SUM(quota_amount), 0) AS CHAR) AS quota,
			MAX(quota_currency) AS currency`).
		Where("tenant_id = ? AND deleted = 0 AND username IN ?", tenantID, names).
		Group("username").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.CustomerName] = checkinStat{
			Times: r.Times, Quota: parseMoney(r.Quota).Round(4), Currency: r.Currency,
		}
	}

	var manualRows []row
	err = s.db.WithContext(tenant.WithIgnore(ctx)).Table("site_checkin_reward").
		Select(`customer_name, COALESCE(SUM(checkin_count), 0) AS times,
			CAST(COALESCE(SUM(quota_amount), 0) AS CHAR) AS quota,
			MAX(quota_currency) AS currency`).
		Where("tenant_id = ? AND deleted = 0 AND customer_name IN ?", tenantID, names).
		Group("customer_name").Scan(&manualRows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range manualRows {
		prev := out[r.CustomerName]
		currency := prev.Currency
		if currency == "" {
			currency = r.Currency
		}
		out[r.CustomerName] = checkinStat{
			Times:    prev.Times + r.Times,
			Quota:    prev.Quota.Add(parseMoney(r.Quota)).Round(4),
			Currency: currency,
		}
	}
	return out, nil
}

func parseMoney(raw string) decimal.Decimal {
	value, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return decimal.Zero
	}
	return value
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
