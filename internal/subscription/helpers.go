package subscription

import (
	"time"

	"fms-go/internal/common/api"
	"github.com/shopspring/decimal"
)

func apiID(v int64) api.ID { return api.ID(v) }

func apiIDPtr(v *int64) *api.ID {
	if v == nil {
		return nil
	}
	id := api.ID(*v)
	return &id
}

func apiTime(v time.Time) api.Time { return api.Time{Time: v} }

func apiTimePtr(v *time.Time) *api.Time {
	if v == nil {
		return nil
	}
	t := api.Time{Time: *v}
	return &t
}

func apiDate(v time.Time) api.Date { return api.Date{Time: v} }

func apiDatePtr(v *time.Time) *api.Date {
	if v == nil {
		return nil
	}
	d := api.Date{Time: *v}
	return &d
}

func timePtr(v *api.Date) *time.Time {
	if v == nil || v.IsZero() {
		return nil
	}
	t := v.Time
	return &t
}

func timeValue(v *api.Date) time.Time {
	if v == nil {
		return time.Time{}
	}
	return v.Time
}

func strPtr(v string) *string { return &v }

func trimToNull(value string) *string {
	if len(value) == 0 {
		return nil
	}
	return &value
}

func decimalOr(value *decimal.Decimal, fallback decimal.Decimal) decimal.Decimal {
	if value == nil {
		return fallback
	}
	return *value
}

func scaleMoney(value decimal.Decimal) decimal.Decimal { return value.Round(2) }
