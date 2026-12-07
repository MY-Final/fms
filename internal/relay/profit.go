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
		out.Consumption = ProfitCaliberVO{
			Available:         false,
			UnavailableReason: ptrStr("请选择完整的起止日期区间，或在「全部区间」查看累计消耗口径"),
			Revenue:           api.Dec(revenue.Round(2)),
			OpCost:            api.Dec(opCost.Round(2)),
		}
		if from != nil && to != nil {
			// 用每日快照还原期初/期末库存：消耗成本 = 期间充值 + 期初库存 − 期末库存。
			snap := NewSnapshotService(s.db)
			startDay := *from
			endDay := to.AddDate(0, 0, -1)
			opening, okOpen, err := snap.InventoryAt(ctx, tenantID, startDay.AddDate(0, 0, -1))
			if err != nil {
				return ProfitVO{}, err
			}
			closing, okClose, err := snap.InventoryAt(ctx, tenantID, endDay)
			if err != nil {
				return ProfitVO{}, err
			}
			if okOpen && okClose {
				consumed := recharge.Add(opening).Sub(closing)
				reason := ""
				if consumed.IsNegative() {
					consumed = decimal.Zero
					reason = "库存快照显示结存增加，已按 0 计算，建议核对充值记录与盘点"
				}
				consumptionProfit := revenue.Sub(opCost).Sub(consumed)
				caliber := ProfitCaliberVO{
					Available:    true,
					Revenue:      api.Dec(revenue.Round(2)),
					OpCost:       api.Dec(opCost.Round(2)),
					ConsumedCost: api.Dec(consumed.Round(2)),
					Profit:       api.Dec(consumptionProfit.Round(2)),
					Margin:       margin(consumptionProfit),
				}
				if reason != "" {
					caliber.UnavailableReason = &reason
				}
				out.Consumption = caliber
			} else {
				out.Consumption.UnavailableReason = ptrStr(
					"该区间缺少期初或期末库存快照。系统每天 00:10 自动生成快照（历史回填不含库存），积累后即可按天/按月计算消耗口径")
			}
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

func ptrStr(value string) *string { return &value }
