package subscription

import (
	"context"
	"strconv"
	"strings"
	"time"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"
)

var subscriptionExportHeaders = []string{
	"名称", "服务商", "分类", "套餐", "账号标识", "使用人", "计费周期",
	"价格", "币种", "汇率", "开始日期", "结束日期", "自动续费", "状态",
	"支付渠道", "提醒天数", "席位数", "网站", "标签", "备注",
}

func (s *ItemService) Export(ctx context.Context, query ItemQueryDTO, session *cauth.Session) ([]string, [][]string, error) {
	q := s.scoped(ctx, session)
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(name LIKE ? OR vendor LIKE ? OR plan LIKE ? OR account_label LIKE ? OR owner_name LIKE ? OR tags LIKE ? OR remark LIKE ?)",
			like, like, like, like, like, like, like)
	}
	if cat := strings.TrimSpace(query.Category); cat != "" {
		q = q.Where("category = ?", cat)
	}
	if cy := strings.ToUpper(strings.TrimSpace(query.BillingCycle)); cy != "" {
		q = q.Where("billing_cycle = ?", cy)
	}
	if st := strings.ToUpper(strings.TrimSpace(query.Status)); st != "" {
		q = q.Where("status = ?", st)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError, "导出记录超过 50000 行，请缩小筛选范围")
	}

	var items []model.SubscriptionItem
	if err := q.Order("update_time DESC, id DESC").Limit(export.MaxExportRows).Find(&items).Error; err != nil {
		return nil, nil, err
	}

	rows := make([][]string, 0, len(items))
	for _, it := range items {
		autoRenew := "否"
		if it.AutoRenew == 1 {
			autoRenew = "是"
		}
		rows = append(rows, []string{
			it.Name,
			it.Vendor,
			it.Category,
			derefStr(it.Plan),
			derefStr(it.AccountLabel),
			derefStr(it.OwnerName),
			it.BillingCycle,
			it.Price.String(),
			it.Currency,
			it.ExchangeRate.String(),
			it.StartDate.Format("2006-01-02"),
			formatOptDate(it.EndDate),
			autoRenew,
			it.Status,
			derefStr(it.PaymentChannel),
			strconv.Itoa(it.RemindDays),
			strconv.Itoa(it.Seats),
			derefStr(it.Website),
			derefStr(it.Tags),
			derefStr(it.Remark),
		})
	}
	return subscriptionExportHeaders, rows, nil
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func formatOptDate(p *time.Time) string {
	if p == nil {
		return ""
	}
	return p.Format("2006-01-02")
}
