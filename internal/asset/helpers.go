package asset

import (
	"time"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
)

func appErrorAttachmentBizType() error { return appErrors.New(appErrors.AttachmentBizTypeInvalid) }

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

func strPtr(v string) *string { return &v }

func trimToNull(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
