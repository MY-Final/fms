package tenant

import (
	"strings"
	"time"

	"fms-go/internal/common/api"
)

func apiID(v int64) api.ID         { return api.ID(v) }
func apiTime(v time.Time) api.Time { return api.Time{Time: v} }
func apiTimePtr(v *time.Time) *api.Time {
	if v == nil {
		return nil
	}
	t := api.Time{Time: *v}
	return &t
}
func apiDate(v time.Time) api.Date { return api.Date{Time: v} }
func datePtr(v *time.Time) *api.Date {
	if v == nil {
		return nil
	}
	d := api.Date{Time: *v}
	return &d
}
func strPtr(v string) *string { return &v }
func trim(v string) string    { return strings.TrimSpace(v) }
