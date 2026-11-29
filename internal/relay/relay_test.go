package relay

import (
	"testing"

	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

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
