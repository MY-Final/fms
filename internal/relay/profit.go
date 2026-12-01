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

// ProfitQueryDTO 利润口径查询区间；不传则统计全部。
type ProfitQueryDTO struct {
	FromDate *api.Date
	ToDate   *api.Date
}

// ProfitCaliberVO 一种口径下的利润。
type ProfitCaliberVO struct {
	Available bool `json:"available"`
	// UnavailableReason 说明为什么这种口径在当前区间算不出来。
	UnavailableReason *string     `json:"unavailableReason"`
	Revenue           api.Decimal `json:"revenue"`
	Recharge          api.Decimal `json:"recharge"`
	OpCost            api.Decimal `json:"opCost"`
	ConsumedCost      api.Decimal `json:"consumedCost"`
	Profit            api.Decimal `json:"profit"`
	Margin            api.Decimal `json:"margin"`
}

// ProfitVO 现金口径与消耗口径的对比结果。
type ProfitVO struct {
	Cash        ProfitCaliberVO `json:"cash"`
	Consumption ProfitCaliberVO `json:"consumption"`
	Inventory   struct {
		RemainingCny api.Decimal `json:"remainingCny"`
	} `json:"inventory"`
	Coverage struct {
		RevenueCount  int64 `json:"revenueCount"`
		RechargeCount int64 `json:"rechargeCount"`
	} `json:"coverage"`
}

// Profit 计算两种利润口径。
//
// 现金口径：收入 −（充值现金 + 运营成本），反映这段时间的现金流。
// 消耗口径：收入 − 运营成本 − 已消耗额度成本，其中
// 已消耗额度成本 = 累计充值 − 当前库存结存（假设期初库存为 0）。
// 消耗口径依赖库存盘点，只对「全部区间」有意义：任意区间需要期初库存快照，
// 而系统目前只保存最新盘点值，因此区间查询会返回不可用并说明原因。
func (s *RevenueService) Profit(ctx context.Context, query ProfitQueryDTO,
	session *cauth.Session) (ProfitVO, error) {
	if session == nil || session.TenantID == nil {
		return ProfitVO{}, appErrors.New(appErrors.Unauthorized)
	}
	tenantID := *session.TenantID
	ctx = tenant.WithIgnore(ctx)

	var from, to *time.Time
	if query.FromDate != nil {
		value := query.FromDate.Time
		from = &value
	}
	if query.ToDate != nil {
		value := query.ToDate.Time.AddDate(0, 0, 1)
		to = &value
	}

	// 收入（只统计已收款）与运营成本
	type sumRow struct {
		Total string
		Count int64
	}
	var revenueRow, opCostRow sumRow

	revenueQuery := s.db.WithContext(ctx).Table("site_revenue").
		Select("CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total, COUNT(*) AS count").
		Where("tenant_id = ? AND deleted = 0 AND status = ?", tenantID, "PAID")
	if from != nil {
		revenueQuery = revenueQuery.Where("received_time >= ?", *from)
	}
	if to != nil {
		revenueQuery = revenueQuery.Where("received_time < ?", *to)
	}
	if err := revenueQuery.Scan(&revenueRow).Error; err != nil {
		return ProfitVO{}, err
	}

	opCostQuery := s.db.WithContext(ctx).Table("site_operating_cost").
		Select("CAST(COALESCE(SUM(cny_amount), 0) AS CHAR) AS total, COUNT(*) AS count").
		Where("tenant_id = ? AND deleted = 0", tenantID)
	if from != nil {
		opCostQuery = opCostQuery.Where("paid_date >= ?", *from)
	}
	if to != nil {
		opCostQuery = opCostQuery.Where("paid_date < ?", *to)
	}
	if err := opCostQuery.Scan(&opCostRow).Error; err != nil {
		return ProfitVO{}, err
	}

	// 充值现金支出
	var rechargeRow sumRow
	rechargeQuery := s.db.WithContext(ctx).Table("relay_recharge").
		Select("CAST(COALESCE(SUM(amount), 0) AS CHAR) AS total, COUNT(*) AS count").
		Where("tenant_id = ? AND deleted = 0 AND status = ?", tenantID, "PAID")
	if from != nil {
		rechargeQuery = rechargeQuery.Where("paid_time >= ?", *from)
	}
	if to != nil {
		rechargeQuery = rechargeQuery.Where("paid_time < ?", *to)
	}
	if err := rechargeQuery.Scan(&rechargeRow).Error; err != nil {
		return ProfitVO{}, err
	}

	// 库存结存（当前盘点值）
	type inventoryRow struct {
		Cny string
	}
	var inventory inventoryRow
	if err := s.db.WithContext(ctx).Table("relay_platform_inventory").
		Select("CAST(COALESCE(SUM(remaining_cny), 0) AS CHAR) AS cny").
		Where("tenant_id = ? AND deleted = 0", tenantID).
		Scan(&inventory).Error; err != nil {
		return ProfitVO{}, err
	}

	revenue := parseMoney(revenueRow.Total)
	opCost := parseMoney(opCostRow.Total)
	recharge := parseMoney(rechargeRow.Total)
	inventoryCny := parseMoney(inventory.Cny).Round(2)

	margin := func(profit decimal.Decimal) api.Decimal {
		if revenue.IsZero() {
			return api.Dec(decimal.Zero)
		}
		return api.Dec(profit.Div(revenue).Mul(decimal.NewFromInt(100)).Round(1))
	}

	cashProfit := revenue.Sub(recharge).Sub(opCost)
	out := ProfitVO{
		Cash: ProfitCaliberVO{
			Available: true,
			Revenue:   api.Dec(revenue.Round(2)),
			Recharge:  api.Dec(recharge.Round(2)),
			OpCost:    api.Dec(opCost.Round(2)),
			Profit:    api.Dec(cashProfit.Round(2)),
			Margin:    margin(cashProfit),
		},
	}
	out.Inventory.RemainingCny = api.Dec(inventoryCny)
	out.Coverage.RevenueCount = revenueRow.Count
	out.Coverage.RechargeCount = rechargeRow.Count

	if from != nil || to != nil {
		reason := "消耗口径需要期初库存快照，目前只保存最新盘点值，请查看「全部区间」"
		out.Consumption = ProfitCaliberVO{
			Available:         false,
			UnavailableReason: &reason,
			Revenue:           api.Dec(revenue.Round(2)),
			OpCost:            api.Dec(opCost.Round(2)),
		}
		return out, nil
	}

	consumed := recharge.Sub(inventoryCny)
	reason := ""
	if consumed.IsNegative() {
		// 库存大于累计充值：说明存在未登记的进货或历史数据缺失，按 0 处理并提示。
		consumed = decimal.Zero
		reason = "库存结存大于累计充值，已按 0 计算，建议核对充值记录与盘点"
	}
	consumptionProfit := revenue.Sub(opCost).Sub(consumed)
	out.Consumption = ProfitCaliberVO{
		Available:    true,
		Revenue:      api.Dec(revenue.Round(2)),
		OpCost:       api.Dec(opCost.Round(2)),
		ConsumedCost: api.Dec(consumed.Round(2)),
		Profit:       api.Dec(consumptionProfit.Round(2)),
		Margin:       margin(consumptionProfit),
	}
	if reason != "" {
		out.Consumption.UnavailableReason = &reason
	}
	return out, nil
}
