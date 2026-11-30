// Package timeline 定义跨模块日程联动的统一事件结构。
// 各业务模块实现 Collector，由 internal/calendar 聚合成日历视图；
// 聚合是只读的，不写库、不复制数据，源数据删除后日历上自动消失。
package timeline

import (
	"context"
	"time"

	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/api"

	"github.com/shopspring/decimal"
)

// Event 是一条可以出现在日历上的业务事件。
type Event struct {
	Date     string       `json:"date"`     // yyyy-MM-dd
	Time     *api.Time    `json:"time"`     // 具体时刻；nil 表示全天
	Module   string       `json:"module"`   // ASSET / BILL / SUBSCRIPTION ...
	Kind     string       `json:"kind"`     // ASSET_PURCHASE / BILL_DUE ...
	Title    string       `json:"title"`    // 日历上显示的主标题
	Subtitle *string      `json:"subtitle"` // 医院、平台、渠道等补充信息
	Amount   *api.Decimal `json:"amount"`   // 涉及金额，没有则为 null
	Currency *string      `json:"currency"`
	SourceID api.ID       `json:"sourceId"`  // 源记录 ID
	LinkPath string       `json:"linkPath"`  // 前端跳转路径
	Past     bool         `json:"past"`      // 日期早于今天
}

// Collector 返回 [start, end) 左闭右开区间内的事件，按各模块自身的数据范围过滤。
type Collector func(ctx context.Context, start, end time.Time, session *cauth.Session) ([]Event, error)

// Provider 把一个模块挂到日程联动上。Perm 为空表示不额外校验权限。
type Provider struct {
	Module  string
	Label   string
	Perm    string
	Collect Collector
}

// Key 统一按本地时区输出 yyyy-MM-dd。
func Key(t time.Time) string { return t.Format("2006-01-02") }

// DayStart 把任意时间归整到当天的 00:00:00。
func DayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// NewEvent 构造一条全天事件。
func NewEvent(date time.Time, module, kind, title string, sourceID int64, linkPath string) Event {
	return Event{
		Date: Key(date), Module: module, Kind: kind, Title: title,
		SourceID: api.ID(sourceID), LinkPath: linkPath,
	}
}

// At 给事件补上具体时刻（有时分秒的记录，如充值、缴费）。
func At(e Event, t time.Time) Event {
	value := api.Time{Time: t}
	e.Time = &value
	return e
}

// Text 补上 subtitle；空值忽略。
func Text(e Event, value *string) Event {
	if value != nil && *value != "" {
		e.Subtitle = api.StrPtr(*value)
	}
	return e
}

// Money 补上金额与币种；金额为 0 时忽略。
func Money(e Event, value decimal.Decimal, currency string) Event {
	if value.IsZero() {
		return e
	}
	amount := api.Dec(value)
	e.Amount = &amount
	if currency != "" {
		e.Currency = api.StrPtr(currency)
	}
	return e
}
