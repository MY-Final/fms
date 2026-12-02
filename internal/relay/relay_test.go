package relay

import (
	"os"
	"testing"

	"fms-go/internal/common/id"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	_ = id.Init(1, 1)
	os.Exit(m.Run())
}

func TestAllocateSettlementAmounts(t *testing.T) {
	// 1. 按原 Amount 比例分摊
	rows := []model.RelayRecharge{
		{Amount: decimal.RequireFromString("100")},
		{Amount: decimal.RequireFromString("200")},
	}
	parts := allocateSettlementAmounts(rows, decimal.RequireFromString("270"))
	assert.Equal(t, "90", parts[0].String())
	assert.Equal(t, "180", parts[1].String())

	// 2. 原 Amount 全为 0 时按 CreditAmount 分摊，尾差落到最后一笔
	zeroRows := []model.RelayRecharge{
		{Amount: decimal.Zero, CreditAmount: decimal.NullDecimal{Decimal: decimal.RequireFromString("10"), Valid: true}},
		{Amount: decimal.Zero, CreditAmount: decimal.NullDecimal{Decimal: decimal.RequireFromString("20"), Valid: true}},
	}
	parts2 := allocateSettlementAmounts(zeroRows, decimal.RequireFromString("100"))
	assert.Equal(t, "33.33", parts2[0].String())
	assert.Equal(t, "66.67", parts2[1].String())
	assert.Equal(t, "100", parts2[0].Add(parts2[1]).String())

	// 3. 均分兜底
	equalRows := []model.RelayRecharge{
		{Amount: decimal.Zero},
		{Amount: decimal.Zero},
		{Amount: decimal.Zero},
	}
	parts3 := allocateSettlementAmounts(equalRows, decimal.RequireFromString("100"))
	assert.Equal(t, "33.33", parts3[0].String())
	assert.Equal(t, "33.33", parts3[1].String())
	assert.Equal(t, "33.34", parts3[2].String())
}

func TestManualCreditRevenueFromContent(t *testing.T) {
	row := buildRevenueFromLog(1, "kunrouter", newAPILogItem{
		ID:      873434,
		UserID:  292,
		Content: "Manually credited user 292: paid 15000000, bonus 0; reason: 支付宝",
	}, "newapi-log-873434")

	assert.Equal(t, "30", row.Amount.String())
	assert.Equal(t, "30", row.QuotaAmount.Decimal.String())
	assert.Equal(t, "topup", row.Source)
	assert.Equal(t, "alipay", *row.PaymentMethod)
	assert.Equal(t, "PAID", row.Status)
}

func TestManualCreditRevenueFromStructuredOther(t *testing.T) {
	paid, bonus, ok := manualCreditFromLog(newAPILogItem{
		ID:      873435,
		Content: "Manually credited user 292: paid 7500000, bonus 2500000; reason: 微信",
		Other:   `{"op":{"action":"finance.manual_credit","params":{"paid_delta":7500000,"bonus_delta":2500000}}}`,
	})
	assert.True(t, ok)
	assert.Equal(t, float64(7500000), paid)
	assert.Equal(t, float64(2500000), bonus)

	row := buildRevenueFromLog(1, "kunrouter", newAPILogItem{
		ID:      873435,
		Content: "Manually credited user 292: paid 7500000, bonus 2500000; reason: 微信",
		Other:   `{"op":{"action":"finance.manual_credit","params":{"paid_delta":7500000,"bonus_delta":2500000}}}`,
	}, "newapi-log-873435")
	assert.Equal(t, "15", row.Amount.String())
	assert.Equal(t, "20", row.QuotaAmount.Decimal.String())
	assert.Equal(t, "wechat", *row.PaymentMethod)
}

func TestManualCreditBonusOnlyIsManualSource(t *testing.T) {
	row := buildRevenueFromLog(1, "kunrouter", newAPILogItem{
		ID:      873436,
		UserID:  292,
		Content: "Manually credited user 292: paid 0, bonus 5000000; reason: 活动赠送",
	}, "newapi-log-873436")

	assert.Equal(t, "0", row.Amount.String())
	assert.Equal(t, "10", row.QuotaAmount.Decimal.String())
	assert.Equal(t, "manual", row.Source)
}

func TestRevenueFromYuanAmountStillWorks(t *testing.T) {
	row := buildRevenueFromLog(1, "kunrouter", newAPILogItem{
		ID:      873437,
		UserID:  292,
		Content: "用户充值 实付 ￥9.9",
	}, "newapi-log-873437")

	assert.Equal(t, "9.9", row.Amount.String())
}
