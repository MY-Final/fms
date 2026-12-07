package relay

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/id"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SnapshotService 负责每日经营快照、库存消耗估算与余额预警。
//
// 快照的意义：库存盘点只保存「最新一次」的值，无法回看历史，导致按月计算
// 「消耗口径毛利」时缺少期初库存。按天把收入/充值/库存落库后，任意区间都可以用
// 期初库存 + 期间充值 − 期末库存 得到真实消耗成本。
type SnapshotService struct{ db *gorm.DB }

func NewSnapshotService(db *gorm.DB) *SnapshotService { return &SnapshotService{db: db} }

// BurnStat 是库存消耗速度与可支撑天数。
type BurnStat struct {
	DailyCny   decimal.Decimal `json:"dailyCny"`
	DaysLeft   float64         `json:"daysLeft"`
	WindowDays int             `json:"windowDays"`
	// Estimated 为 true 表示没有足够的库存快照，按充值节奏估算，准确度偏低。
	Estimated bool `json:"estimated"`
}

// SnapshotTenantDay 生成（或刷新）某租户某天的快照，可重复执行。
// withInventory=false 时不写库存（用于历史回填，避免把当前库存塞进过去的日期）。
func (s *SnapshotService) SnapshotTenantDay(ctx context.Context, tenantID int64, day time.Time, withInventory bool) error {
	ctx = tenant.WithIgnore(ctx)
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 0, 1)
	db := s.db.WithContext(ctx)

	var revenue struct {
		Total     string
		Orders    int64
		Customers int64
	}
	if err := db.Table("site_revenue").
		Select("CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total, COUNT(*) AS orders, COUNT(DISTINCT customer_name) AS customers").
		Where("tenant_id = ? AND deleted = 0 AND status = 'PAID' AND amount > 0 AND received_time >= ? AND received_time < ?",
			tenantID, start, end).
		Scan(&revenue).Error; err != nil {
		return err
	}

	var grant struct {
		Total string
	}
	if err := db.Table("site_revenue").
		Select("CAST(COALESCE(SUM(quota_amount), 0) AS CHAR) AS total").
		Where("tenant_id = ? AND deleted = 0 AND amount <= 0 AND quota_amount > 0 AND source <> 'subscription' AND received_time >= ? AND received_time < ?",
			tenantID, start, end).
		Scan(&grant).Error; err != nil {
		return err
	}

	var newCustomers int64
	if err := db.Raw(`SELECT COUNT(*) FROM (
			SELECT customer_name, MIN(received_time) AS first_at
			FROM site_revenue
			WHERE tenant_id = ? AND deleted = 0 AND status = 'PAID' AND amount > 0
			  AND customer_name IS NOT NULL AND customer_name <> ''
			GROUP BY customer_name
		) t WHERE t.first_at >= ? AND t.first_at < ?`, tenantID, start, end).
		Scan(&newCustomers).Error; err != nil {
		return err
	}

	var recharge struct {
		Total string
	}
	if err := db.Table("relay_recharge").
		Select("CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total").
		Where("tenant_id = ? AND deleted = 0 AND status = 'PAID' AND paid_time >= ? AND paid_time < ?",
			tenantID, start, end).
		Scan(&recharge).Error; err != nil {
		return err
	}

	var opex struct {
		Total string
	}
	if err := db.Table("site_operating_cost").
		Select("CAST(COALESCE(SUM(cny_amount), 0) AS CHAR) AS total").
		Where("tenant_id = ? AND deleted = 0 AND paid_date >= ? AND paid_date < ?", tenantID, start, end).
		Scan(&opex).Error; err != nil {
		return err
	}

	revenueCny := parseMoney(revenue.Total).Round(2)
	grantCny := parseMoney(grant.Total).Round(2)
	rechargeCny := parseMoney(recharge.Total).Round(2)
	opexCny := parseMoney(opex.Total).Round(2)

	values := map[string]any{
		"revenue_cny":        revenueCny,
		"grant_cny":          grantCny,
		"recharge_cny":       rechargeCny,
		"opex_cny":           opexCny,
		"order_count":        revenue.Orders,
		"customer_count":     revenue.Customers,
		"new_customer_count": newCustomers,
	}
	var inventoryCny decimal.NullDecimal
	if withInventory {
		var inventory struct {
			Total string
		}
		if err := db.Table("relay_platform_inventory").
			Select("CAST(COALESCE(SUM(remaining_cny), 0) AS CHAR) AS total").
			Where("tenant_id = ? AND deleted = 0", tenantID).
			Scan(&inventory).Error; err != nil {
			return err
		}
		inventoryCny = decimal.NullDecimal{Decimal: parseMoney(inventory.Total).Round(2), Valid: true}
		values["inventory_cny"] = inventoryCny
	}

	var existing model.RelayDailySnapshot
	if err := db.Where("tenant_id = ? AND snapshot_date = ?", tenantID, start).
		Limit(1).Find(&existing).Error; err != nil {
		return err
	}
	if existing.ID != 0 {
		return db.Model(&model.RelayDailySnapshot{}).Where("id = ?", existing.ID).Updates(values).Error
	}
	row := model.RelayDailySnapshot{
		Base:             model.Base{ID: id.Next()},
		TenantID:         tenantID,
		SnapshotDate:     start,
		RevenueCny:       revenueCny,
		GrantCny:         grantCny,
		RechargeCny:      rechargeCny,
		OpexCny:          opexCny,
		InventoryCny:     inventoryCny,
		OrderCount:       int(revenue.Orders),
		CustomerCount:    int(revenue.Customers),
		NewCustomerCount: int(newCustomers),
	}
	return db.Create(&row).Error
}

func (s *SnapshotService) dayRange(day time.Time) (time.Time, time.Time) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	return start, start.AddDate(0, 0, 1)
}

// tenantIDsForDay 返回当天有业务（或有库存）的租户。
func (s *SnapshotService) tenantIDsForDay(ctx context.Context, day time.Time) ([]int64, error) {
	start, end := s.dayRange(day)
	var tenantIDs []int64
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(`SELECT DISTINCT tenant_id FROM (
			SELECT tenant_id FROM site_revenue WHERE deleted = 0 AND received_time >= ? AND received_time < ?
			UNION SELECT tenant_id FROM relay_recharge WHERE deleted = 0 AND paid_time >= ? AND paid_time < ?
			UNION SELECT tenant_id FROM site_operating_cost WHERE deleted = 0 AND paid_date >= ? AND paid_date < ?
			UNION SELECT tenant_id FROM relay_platform_inventory WHERE deleted = 0
		) t`, start, end, start, end, start, end).Scan(&tenantIDs).Error
	return tenantIDs, err
}

// RunDate 为指定日期生成快照，返回处理的租户数。
func (s *SnapshotService) RunDate(ctx context.Context, day time.Time, withInventory bool) (int, error) {
	tenantIDs, err := s.tenantIDsForDay(ctx, day)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, tenantID := range tenantIDs {
		if err := s.SnapshotTenantDay(ctx, tenantID, day, withInventory); err != nil {
			slog.Warn("生成经营快照失败", "tenantId", tenantID, "date", day.Format("2006-01-02"), "error", err.Error())
			continue
		}
		done++
	}
	return done, nil
}

// Backfill 补齐最近 days 天缺失的快照（不写库存），用于首次上线或停机后补数。
func (s *SnapshotService) Backfill(ctx context.Context, days int) (int, error) {
	ctx = tenant.WithIgnore(ctx)
	now := time.Now()
	done := 0
	for i := days; i >= 1; i-- {
		day := now.AddDate(0, 0, -i)
		start, _ := s.dayRange(day)
		tenantIDs, err := s.tenantIDsForDay(ctx, day)
		if err != nil {
			return done, err
		}
		for _, tenantID := range tenantIDs {
			var count int64
			if err := s.db.WithContext(ctx).Model(&model.RelayDailySnapshot{}).
				Where("tenant_id = ? AND snapshot_date = ?", tenantID, start).
				Count(&count).Error; err != nil {
				continue
			}
			if count > 0 {
				continue
			}
			if err := s.SnapshotTenantDay(ctx, tenantID, day, false); err != nil {
				continue
			}
			done++
		}
	}
	return done, nil
}

// InventoryAt 返回某天结束时（该日或之前最近一次带库存的快照）的库存结存。
func (s *SnapshotService) InventoryAt(ctx context.Context, tenantID int64, day time.Time) (decimal.Decimal, bool, error) {
	ctx = tenant.WithIgnore(ctx)
	end, _ := s.dayRange(day)
	var rows []model.RelayDailySnapshot
	if err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND snapshot_date <= ? AND inventory_cny IS NOT NULL", tenantID, end).
		Order("snapshot_date DESC").Limit(1).Find(&rows).Error; err != nil {
		return decimal.Zero, false, err
	}
	if len(rows) == 0 || !rows[0].InventoryCny.Valid {
		return decimal.Zero, false, nil
	}
	return rows[0].InventoryCny.Decimal, true, nil
}

// Burn 估算最近 windowDays 天的日均消耗与库存可支撑天数。
// 有期初/期末快照时按真实消耗计算，否则退化为「充值节奏」估算。
func (s *SnapshotService) Burn(ctx context.Context, tenantID int64, windowDays int, ending time.Time) (BurnStat, error) {
	ctx = tenant.WithIgnore(ctx)
	if windowDays <= 0 {
		windowDays = 30
	}
	end, _ := s.dayRange(ending)
	start := end.AddDate(0, 0, -windowDays+1)

	var recharge struct{ Total string }
	if err := s.db.WithContext(ctx).Table("relay_recharge").
		Select("CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total").
		Where("tenant_id = ? AND deleted = 0 AND status = 'PAID' AND paid_time >= ? AND paid_time < ?",
			tenantID, start, end.AddDate(0, 0, 1)).
		Scan(&recharge).Error; err != nil {
		return BurnStat{}, err
	}
	var inventory struct{ Total string }
	if err := s.db.WithContext(ctx).Table("relay_platform_inventory").
		Select("CAST(COALESCE(SUM(remaining_cny), 0) AS CHAR) AS total").
		Where("tenant_id = ? AND deleted = 0", tenantID).
		Scan(&inventory).Error; err != nil {
		return BurnStat{}, err
	}
	rechargeSum := parseMoney(recharge.Total)
	remaining := parseMoney(inventory.Total)

	stat := BurnStat{WindowDays: windowDays, Estimated: true}
	invStart, okStart, err := s.InventoryAt(ctx, tenantID, start.AddDate(0, 0, -1))
	if err != nil {
		return BurnStat{}, err
	}
	invEnd, okEnd, err := s.InventoryAt(ctx, tenantID, end)
	if err != nil {
		return BurnStat{}, err
	}
	consumed := rechargeSum
	if okStart && okEnd {
		// 消耗 = 期间充值 + 期初库存 − 期末库存
		consumed = rechargeSum.Add(invStart).Sub(invEnd)
		stat.Estimated = false
	}
	if consumed.IsNegative() {
		consumed = decimal.Zero
	}
	daily := consumed.Div(decimal.NewFromInt(int64(windowDays))).Round(2)
	stat.DailyCny = daily
	if daily.GreaterThan(decimal.Zero) {
		days, _ := remaining.Div(daily).Float64()
		if days > 0 && days < 3650 {
			stat.DaysLeft = float64(int(days*10)) / 10
		}
	}
	return stat, nil
}

// CheckInventoryAlerts 检查各租户的上游余额：低于阈值或可支撑天数不足时推送通知。
func (s *SnapshotService) CheckInventoryAlerts(ctx context.Context, notifier notify.Notifier) {
	if notifier == nil {
		return
	}
	ctx = tenant.WithIgnore(ctx)
	var tenantIDs []int64
	if err := s.db.WithContext(ctx).Raw(
		"SELECT DISTINCT tenant_id FROM relay_platform_inventory WHERE deleted = 0").Scan(&tenantIDs).Error; err != nil {
		slog.Warn("查询库存租户失败", "error", err.Error())
		return
	}
	lines := make([]string, 0)
	for _, tenantID := range tenantIDs {
		lines = append(lines, s.inventoryAlertLines(ctx, tenantID)...)
	}
	if len(lines) == 0 {
		return
	}
	notifier.NotifyEvent(ctx, notify.EventInventoryLow, "FMS · 上游余额预警", strings.Join(lines, "\n"))
}

// inventoryAlertLines 返回单个租户需要提醒的行（无风险时为空）。
func (s *SnapshotService) inventoryAlertLines(ctx context.Context, tenantID int64) []string {
	type row struct {
		Platform  string
		Remaining string
		Threshold string
	}
	var rows []row
	if err := s.db.WithContext(ctx).Table("relay_platform_inventory").
		Select("platform, CAST(remaining_cny AS CHAR) AS remaining, CAST(low_threshold_cny AS CHAR) AS threshold").
		Where("tenant_id = ? AND deleted = 0", tenantID).
		Scan(&rows).Error; err != nil {
		slog.Warn("查询库存明细失败", "tenantId", tenantID, "error", err.Error())
		return nil
	}
	if len(rows) == 0 {
		return nil
	}

	total := decimal.Zero
	low := make([]string, 0)
	for _, r := range rows {
		remaining := parseMoney(r.Remaining)
		threshold := parseMoney(r.Threshold)
		total = total.Add(remaining)
		if threshold.GreaterThan(decimal.Zero) && remaining.LessThan(threshold) {
			low = append(low, fmt.Sprintf("%s 剩 ¥%s（阈值 ¥%s）",
				r.Platform, remaining.StringFixed(2), threshold.StringFixed(2)))
		}
	}

	burn, err := s.Burn(ctx, tenantID, 30, time.Now())
	if err != nil {
		slog.Warn("估算库存消耗失败", "tenantId", tenantID, "error", err.Error())
	}
	alert := len(low) > 0
	head := ""
	if burn.DailyCny.GreaterThan(decimal.Zero) {
		mark := "约"
		if burn.Estimated {
			mark = "约(按充值节奏估算)"
		}
		head = fmt.Sprintf("上游余额合计 ¥%s，近 %d 天日耗 ¥%s，%s可支撑 %.1f 天",
			total.StringFixed(2), burn.WindowDays, burn.DailyCny.StringFixed(2), mark, burn.DaysLeft)
		if burn.DaysLeft <= 7 {
			alert = true
		}
	} else {
		head = fmt.Sprintf("上游余额合计 ¥%s，暂无消耗数据", total.StringFixed(2))
	}
	if !alert {
		return nil
	}
	lines := []string{head}
	if len(low) > 0 {
		sort.Strings(low)
		lines = append(lines, "低于阈值："+strings.Join(low, "；"))
	}
	return []string{strings.Join(lines, "\n")}
}
