package bill

import (
	"context"
	"strconv"
	"strings"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"
)

var billExportHeaders = []string{
	"名称", "分类", "金额", "周期", "下次到期", "提醒天数", "自动缴费", "支付渠道", "状态", "备注",
}

func (s *Service) Export(ctx context.Context, query QueryDTO) ([]string, [][]string, error) {
	q := s.db.WithContext(ctx).Model(&model.BillItem{})
	if status := strings.ToUpper(strings.TrimSpace(query.Status)); status != "" {
		if !validBillStatus(status) {
			return nil, nil, appErrors.New(appErrors.BillStatusInvalid)
		}
		q = q.Where("status = ?", status)
	}
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(name LIKE ? OR remark LIKE ?)", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError, "导出记录超过 50000 行，请缩小筛选范围")
	}

	var items []model.BillItem
	if err := q.Order("next_due_date ASC, id DESC").Limit(export.MaxExportRows).Find(&items).Error; err != nil {
		return nil, nil, err
	}

	rows := make([][]string, 0, len(items))
	for _, it := range items {
		amt := ""
		if it.Amount.Valid {
			amt = it.Amount.Decimal.String()
		}
		autoPay := "否"
		if it.AutoPay == 1 {
			autoPay = "是"
		}
		remark := ""
		if it.Remark != nil {
			remark = *it.Remark
		}
		ch := ""
		if it.PaymentChannel != nil {
			ch = *it.PaymentChannel
		}
		rows = append(rows, []string{
			it.Name,
			it.Category,
			amt,
			it.Cycle,
			it.NextDueDate.Format("2006-01-02"),
			strconv.Itoa(it.RemindDays),
			autoPay,
			ch,
			it.Status,
			remark,
		})
	}
	return billExportHeaders, rows, nil
}
