package subscription

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMonthlyCostCNYIncludesFee(t *testing.T) {
	monthly := monthlyCostCNY(decimal.RequireFromString("20"), decimal.RequireFromString("6.7"),
		decimal.RequireFromString("2"), "MONTHLY")
	assert.Equal(t, "136", monthly.String())

	yearly := monthlyCostCNY(decimal.RequireFromString("20"), decimal.RequireFromString("6.7"),
		decimal.RequireFromString("2"), "YEARLY")
	assert.Equal(t, "11.33", yearly.String())
	assert.Equal(t, "135.96", yearlyCostCNY(yearly).String())
}

func TestLifetimeHasNoMonthlyCost(t *testing.T) {
	value := monthlyCostCNY(decimal.RequireFromString("999"), decimal.RequireFromString("6.7"),
		decimal.RequireFromString("0"), "LIFETIME")
	assert.True(t, value.IsZero())
}

func TestEndOfPeriodClampsMonthEnd(t *testing.T) {
	start := time.Date(2026, 1, 31, 0, 0, 0, 0, time.Local)
	end := endOfPeriod("MONTHLY", start)
	require.NotNil(t, end)
	assert.Equal(t, "2026-02-27", end.Format("2006-01-02"))

	end = endOfPeriod("QUARTERLY", time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local))
	require.NotNil(t, end)
	assert.Equal(t, "2027-02-27", end.Format("2006-01-02"))
}

func TestNextRenewalUsesClampedMonths(t *testing.T) {
	next := nextRenewal("MONTHLY", time.Date(2026, 1, 31, 0, 0, 0, 0, time.Local))
	require.NotNil(t, next)
	assert.Equal(t, "2026-02-28", next.Format("2006-01-02"))
}

func TestEffectiveStatus(t *testing.T) {
	today := time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local)
	endSoon := today.AddDate(0, 0, 3)
	endLater := today.AddDate(0, 0, 30)
	endPast := today.AddDate(0, 0, -1)

	assert.Equal(t, "ACTIVE", effectiveStatus("ACTIVE", nil, 7, today))
	assert.Equal(t, "EXPIRING", effectiveStatus("ACTIVE", &endSoon, 7, today))
	assert.Equal(t, "ACTIVE", effectiveStatus("ACTIVE", &endLater, 7, today))
	assert.Equal(t, "EXPIRED", effectiveStatus("ACTIVE", &endPast, 7, today))
	assert.Equal(t, "PAUSED", effectiveStatus("PAUSED", &endPast, 7, today))
	assert.Equal(t, "CANCELLED", effectiveStatus("CANCELLED", nil, 7, today))
}

func TestDaysLeft(t *testing.T) {
	today := time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local)
	end := today.AddDate(0, 0, 9)
	days := daysLeft(&end, today)
	require.NotNil(t, days)
	assert.Equal(t, int64(9), *days)
	assert.Nil(t, daysLeft(nil, today))
}
