package relay

import (
	"context"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
)

type InventoryUpsertDTO struct {
	Platform        string           `json:"platform"`
	CreditCurrency  string           `json:"creditCurrency"`
	RemainingCredit *decimal.Decimal `json:"remainingCredit"`
	RemainingCny    *decimal.Decimal `json:"remainingCny"`
	LowThresholdCny *decimal.Decimal `json:"lowThresholdCny"`
	Remark          string           `json:"remark"`
}

type InventoryItemVO struct {
	Platform        string       `json:"platform"`
	CreditCurrency  string       `json:"creditCurrency"`
	PurchasedCny    api.Decimal  `json:"purchasedCny"`
	PurchasedCredit api.Decimal  `json:"purchasedCredit"`
	AvgUnitCost     *api.Decimal `json:"avgUnitCost"`
	RemainingCredit api.Decimal  `json:"remainingCredit"`
	RemainingCny    api.Decimal  `json:"remainingCny"`
	ConsumedCny     api.Decimal  `json:"consumedCny"`
	ConsumedRate    float64      `json:"consumedRate"`
	LowThresholdCny api.Decimal  `json:"lowThresholdCny"`
	IsLowStock      bool         `json:"isLowStock"`
	Configured      bool         `json:"configured"`
	RechargeCount   int64        `json:"rechargeCount"`
	LastPaidTime    *api.Time    `json:"lastPaidTime"`
	LastCheckedAt   *api.Time    `json:"lastCheckedAt"`
	Remark          *string      `json:"remark"`
}

type InventorySummaryVO struct {
	TotalPurchasedCny api.Decimal `json:"totalPurchasedCny"`
	TotalRemainingCny api.Decimal `json:"totalRemainingCny"`
	TotalConsumedCny  api.Decimal `json:"totalConsumedCny"`
	ConsumedRate      float64     `json:"consumedRate"`
	PlatformCount     int         `json:"platformCount"`
	ConfiguredCount   int         `json:"configuredCount"`
	LowStockCount     int         `json:"lowStockCount"`
	// 近期消耗速度与可支撑天数，用于判断什么时候需要补货。
	DailyBurnCny   api.Decimal `json:"dailyBurnCny"`
	DaysLeft       float64     `json:"daysLeft"`
	BurnWindowDays int         `json:"burnWindowDays"`
	BurnEstimated  bool        `json:"burnEstimated"`
}

type InventoryOverviewVO struct {
	Summary InventorySummaryVO `json:"summary"`
	Items   []InventoryItemVO  `json:"items"`
}

func (s *Service) InventoryOverview(ctx context.Context) (InventoryOverviewVO, error) {
	type rechargeAgg struct {
		Platform        string          `gorm:"column:platform"`
		CreditCurrency  string          `gorm:"column:credit_currency"`
		PurchasedCny    decimal.Decimal `gorm:"column:purchased_cny"`
		PurchasedCredit decimal.Decimal `gorm:"column:purchased_credit"`
		RechargeCount   int64           `gorm:"column:recharge_count"`
		LastPaidTime    *time.Time      `gorm:"column:last_paid_time"`
	}
	var aggs []rechargeAgg
	if err := s.db.WithContext(ctx).Model(&model.RelayRecharge{}).
		Select("platform, MAX(credit_currency) AS credit_currency, COALESCE(SUM(amount), 0) AS purchased_cny, COALESCE(SUM(COALESCE(credit_amount, 0)), 0) AS purchased_credit, COUNT(*) AS recharge_count, MAX(paid_time) AS last_paid_time").
		Where("status = ?", "PAID").
		Group("platform").
		Find(&aggs).Error; err != nil {
		return InventoryOverviewVO{}, err
	}

	var invRows []model.RelayPlatformInventory
	if err := s.db.WithContext(ctx).Find(&invRows).Error; err != nil {
		return InventoryOverviewVO{}, err
	}

	aggMap := make(map[string]rechargeAgg, len(aggs))
	platformSet := make(map[string]bool)
	for _, a := range aggs {
		p := strings.TrimSpace(a.Platform)
		if p == "" {
			continue
		}
		aggMap[p] = a
		platformSet[p] = true
	}
	invMap := make(map[string]model.RelayPlatformInventory, len(invRows))
	for _, r := range invRows {
		p := strings.TrimSpace(r.Platform)
		if p == "" {
			continue
		}
		invMap[p] = r
		platformSet[p] = true
	}

	items := make([]InventoryItemVO, 0, len(platformSet))
	totalPurchased := decimal.Zero
	totalRemaining := decimal.Zero
	configuredCount := 0
	lowStockCount := 0

	for p := range platformSet {
		agg, hasAgg := aggMap[p]
		inv, hasInv := invMap[p]

		currency := "USD"
		if hasInv && strings.TrimSpace(inv.CreditCurrency) != "" {
			currency = strings.TrimSpace(inv.CreditCurrency)
		} else if hasAgg && strings.TrimSpace(agg.CreditCurrency) != "" {
			currency = strings.TrimSpace(agg.CreditCurrency)
		}

		purchasedCny := decimal.Zero
		purchasedCredit := decimal.Zero
		var rechargeCount int64
		var lastPaid *api.Time
		if hasAgg {
			purchasedCny = agg.PurchasedCny.Round(2)
			purchasedCredit = agg.PurchasedCredit.Round(4)
			rechargeCount = agg.RechargeCount
			if agg.LastPaidTime != nil {
				t := api.Time{Time: *agg.LastPaidTime}
				lastPaid = &t
			}
		}

		var avgUnitCost *api.Decimal
		if purchasedCredit.GreaterThan(decimal.Zero) {
			u := api.Decimal{Decimal: purchasedCny.Div(purchasedCredit).Round(4)}
			avgUnitCost = &u
		}

		remainingCredit := decimal.Zero
		remainingCny := decimal.Zero
		lowThreshold := decimal.Zero
		var lastChecked *api.Time
		var remark *string
		if hasInv {
			remainingCredit = inv.RemainingCredit.Round(4)
			remainingCny = inv.RemainingCny.Round(2)
			lowThreshold = inv.LowThresholdCny.Round(2)
			if inv.LastCheckedAt != nil {
				t := api.Time{Time: *inv.LastCheckedAt}
				lastChecked = &t
			}
			remark = inv.Remark
			configuredCount++
		}

		consumedCny := purchasedCny.Sub(remainingCny).Round(2)
		consumedRate := 0.0
		if purchasedCny.GreaterThan(decimal.Zero) {
			rate, _ := consumedCny.Div(purchasedCny).Mul(decimal.NewFromInt(100)).Float64()
			if rate < 0 {
				rate = 0
			} else if rate > 100 {
				rate = 100
			}
			consumedRate = rate
		}

		isLow := hasInv && lowThreshold.GreaterThan(decimal.Zero) && remainingCny.LessThan(lowThreshold)
		if isLow {
			lowStockCount++
		}

		totalPurchased = totalPurchased.Add(purchasedCny)
		totalRemaining = totalRemaining.Add(remainingCny)

		items = append(items, InventoryItemVO{
			Platform:        p,
			CreditCurrency:  currency,
			PurchasedCny:    api.Decimal{Decimal: purchasedCny},
			PurchasedCredit: api.Decimal{Decimal: purchasedCredit},
			AvgUnitCost:     avgUnitCost,
			RemainingCredit: api.Decimal{Decimal: remainingCredit},
			RemainingCny:    api.Decimal{Decimal: remainingCny},
			ConsumedCny:     api.Decimal{Decimal: consumedCny},
			ConsumedRate:    consumedRate,
			LowThresholdCny: api.Decimal{Decimal: lowThreshold},
			IsLowStock:      isLow,
			Configured:      hasInv,
			RechargeCount:   rechargeCount,
			LastPaidTime:    lastPaid,
			LastCheckedAt:   lastChecked,
			Remark:          remark,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if !items[i].PurchasedCny.Decimal.Equal(items[j].PurchasedCny.Decimal) {
			return items[i].PurchasedCny.Decimal.GreaterThan(items[j].PurchasedCny.Decimal)
		}
		return items[i].Platform < items[j].Platform
	})

	totalConsumed := totalPurchased.Sub(totalRemaining).Round(2)
	totalRate := 0.0
	if totalPurchased.GreaterThan(decimal.Zero) {
		r, _ := totalConsumed.Div(totalPurchased).Mul(decimal.NewFromInt(100)).Float64()
		if r < 0 {
			r = 0
		} else if r > 100 {
			r = 100
		}
		totalRate = r
	}

	summary := InventorySummaryVO{
		TotalPurchasedCny: api.Decimal{Decimal: totalPurchased.Round(2)},
		TotalRemainingCny: api.Decimal{Decimal: totalRemaining.Round(2)},
		TotalConsumedCny:  api.Decimal{Decimal: totalConsumed},
		ConsumedRate:      totalRate,
		PlatformCount:     len(items),
		ConfiguredCount:   configuredCount,
		LowStockCount:     lowStockCount,
	}
	if tenantID, ok := tenant.FromContext(ctx); ok {
		if burn, err := NewSnapshotService(s.db).Burn(ctx, tenantID, 30, time.Now()); err == nil {
			summary.DailyBurnCny = api.Decimal{Decimal: burn.DailyCny}
			summary.DaysLeft = burn.DaysLeft
			summary.BurnWindowDays = burn.WindowDays
			summary.BurnEstimated = burn.Estimated
		}
	}
	return InventoryOverviewVO{Summary: summary, Items: items}, nil
}

func (s *Service) UpsertInventory(ctx context.Context, dto InventoryUpsertDTO) error {
	platform := strings.TrimSpace(dto.Platform)
	if platform == "" {
		return appErrors.NewMsg(appErrors.ParamError, "平台名称不能为空")
	}
	currency := strings.ToUpper(strings.TrimSpace(dto.CreditCurrency))
	if currency == "" {
		currency = "USD"
	}
	remCredit := decimal.Zero
	if dto.RemainingCredit != nil {
		remCredit = dto.RemainingCredit.Round(4)
	}
	remCny := decimal.Zero
	if dto.RemainingCny != nil {
		remCny = dto.RemainingCny.Round(2)
	}
	lowThreshold := decimal.Zero
	if dto.LowThresholdCny != nil {
		lowThreshold = dto.LowThresholdCny.Round(2)
	}
	if remCredit.LessThan(decimal.Zero) || remCny.LessThan(decimal.Zero) || lowThreshold.LessThan(decimal.Zero) {
		return appErrors.NewMsg(appErrors.ParamError, "库存金额与阈值不能小于 0")
	}

	now := time.Now()
	var existing model.RelayPlatformInventory
	if err := s.db.WithContext(ctx).Where("platform = ?", platform).Limit(1).Find(&existing).Error; err != nil {
		return err
	}

	var remark *string
	if r := strings.TrimSpace(dto.Remark); r != "" {
		remark = &r
	}

	if existing.ID != 0 {
		return s.db.WithContext(ctx).Model(&model.RelayPlatformInventory{}).
			Where("id = ?", existing.ID).
			Updates(map[string]any{
				"credit_currency":   currency,
				"remaining_credit":  remCredit,
				"remaining_cny":     remCny,
				"low_threshold_cny": lowThreshold,
				"last_checked_at":   now,
				"remark":            remark,
			}).Error
	}

	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return appErrors.NewMsg(appErrors.Unauthorized, "请先选择空间")
	}
	row := model.RelayPlatformInventory{
		Base:            model.Base{ID: id.Next()},
		TenantID:        tenantID,
		Platform:        platform,
		CreditCurrency:  currency,
		RemainingCredit: remCredit,
		RemainingCny:    remCny,
		LowThresholdCny: lowThreshold,
		LastCheckedAt:   &now,
		Remark:          remark,
	}
	return s.db.WithContext(ctx).Create(&row).Error
}
