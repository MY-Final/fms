package subscription

import (
	"time"

	"github.com/shopspring/decimal"
)

var billingMonths = map[string]int{
	"MONTHLY":     1,
	"QUARTERLY":   3,
	"HALF_YEARLY": 6,
	"YEARLY":      12,
	"LIFETIME":    0,
}

func validCycle(cycle string) bool {
	_, ok := billingMonths[cycle]
	return ok
}

func renewable(cycle string) bool { return billingMonths[cycle] > 0 }

// endOfPeriod 与 Java BillingCycle.endOfPeriod 一致：start + months 个月 - 1 天，
// 月末按目标月份最后一天收敛（1 月 31 日月付 → 2 月 28/29 日 - 1 天）。
func endOfPeriod(cycle string, start time.Time) *time.Time {
	months := billingMonths[cycle]
	if months <= 0 {
		return nil
	}
	end := addMonthsClamped(start, months).AddDate(0, 0, -1)
	return &end
}

func nextRenewal(cycle string, currentEnd time.Time) *time.Time {
	months := billingMonths[cycle]
	if months <= 0 {
		return nil
	}
	next := addMonthsClamped(currentEnd, months)
	return &next
}

// addMonthsClamped 复刻 java.time.LocalDate.plusMonths：日期超出目标月份天数时取月末。
func addMonthsClamped(date time.Time, months int) time.Time {
	year, month, day := date.Date()
	total := int(month) - 1 + months
	newYear := year + total/12
	newMonth := time.Month(total%12 + 1)
	if total < 0 && total%12 != 0 {
		newYear--
		newMonth = time.Month(total%12 + 13)
	}
	lastDay := time.Date(newYear, newMonth+1, 0, 0, 0, 0, 0, date.Location()).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(newYear, newMonth, day, 0, 0, 0, 0, date.Location())
}

func monthlyCostCNY(price, rate, fee decimal.Decimal, cycle string) decimal.Decimal {
	months := billingMonths[cycle]
	if months <= 0 {
		return decimal.Zero
	}
	total := price.Mul(rate).Add(fee)
	return total.Div(decimal.NewFromInt(int64(months))).Round(2)
}

func totalCNY(price, rate, fee decimal.Decimal) decimal.Decimal {
	return price.Mul(rate).Add(fee).Round(2)
}

func yearlyCostCNY(monthly decimal.Decimal) decimal.Decimal {
	return monthly.Mul(decimal.NewFromInt(12)).Round(2)
}

func effectiveStatus(stored string, endDate *time.Time, remindDays int, today time.Time) string {
	if stored == "PAUSED" || stored == "CANCELLED" {
		return stored
	}
	if endDate == nil {
		return "ACTIVE"
	}
	today = dayStart(today)
	end := dayStart(*endDate)
	if end.Before(today) {
		return "EXPIRED"
	}
	days := remindDays
	if days < 0 {
		days = 0
	}
	if !end.After(today.AddDate(0, 0, days)) {
		return "EXPIRING"
	}
	return "ACTIVE"
}

func daysLeft(endDate *time.Time, today time.Time) *int64 {
	if endDate == nil {
		return nil
	}
	days := int64(dayStart(*endDate).Sub(dayStart(today)).Hours() / 24)
	return &days
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
