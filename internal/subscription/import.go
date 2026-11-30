package subscription

import (
	"context"
	"strings"
	"time"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/importer"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var subscriptionImportHeaders = []string{
	"名称", "服务商", "分类", "套餐", "账号标识", "账单周期", "价格", "币种",
	"汇率", "手续费", "开始日期", "结束日期", "自动续费", "状态", "提醒天数", "席位数", "备注",
}

var subscriptionImportSample = []string{
	"示例会员", "示例服务商", "AI", "Pro", "家庭账号", "年度", "99.00", "CNY",
	"1", "0", "2026-01-01", "", "是", "在用", "7", "1", "导入示例行，可删除后填写",
}

var subscriptionImportAliases = map[string]string{
	"名称": "name", "name": "name",
	"服务商": "vendor", "vendor": "vendor",
	"分类": "category", "category": "category",
	"套餐": "plan", "plan": "plan",
	"账号标识": "accountLabel", "账号": "accountLabel", "accountlabel": "accountLabel", "account_label": "accountLabel",
	"账单周期": "billingCycle", "周期": "billingCycle", "billingcycle": "billingCycle", "billing_cycle": "billingCycle",
	"价格": "price", "金额": "price", "price": "price",
	"币种": "currency", "currency": "currency",
	"汇率": "exchangeRate", "exchangerate": "exchangeRate", "exchange_rate": "exchangeRate",
	"手续费": "fee", "fee": "fee",
	"开始日期": "startDate", "startdate": "startDate", "start_date": "startDate",
	"结束日期": "endDate", "到期日期": "endDate", "enddate": "endDate", "end_date": "endDate",
	"自动续费": "autoRenew", "autorenew": "autoRenew", "auto_renew": "autoRenew",
	"状态": "status", "status": "status",
	"提醒天数": "remindDays", "reminddays": "remindDays", "remind_days": "remindDays",
	"席位数": "seats", "seats": "seats",
	"备注": "remark", "remark": "remark",
}

var subscriptionCycleImport = map[string]string{
	"MONTHLY": "MONTHLY", "月": "MONTHLY", "月度": "MONTHLY", "每月": "MONTHLY",
	"QUARTERLY": "QUARTERLY", "季": "QUARTERLY", "季度": "QUARTERLY",
	"YEARLY": "YEARLY", "年": "YEARLY", "年度": "YEARLY", "每年": "YEARLY",
	"ONCE": "ONCE", "一次性": "ONCE",
}

var subscriptionStatusImport = map[string]string{
	"ACTIVE": "ACTIVE", "在用": "ACTIVE", "生效": "ACTIVE",
	"PAUSED": "PAUSED", "暂停": "PAUSED",
	"CANCELLED": "CANCELLED", "已取消": "CANCELLED", "取消": "CANCELLED",
}

// BuildImportTemplate 返回订阅导入模板的表头与示例行。
func BuildImportTemplate() ([]string, []string) {
	return subscriptionImportHeaders, subscriptionImportSample
}

// Import 批量导入订阅。导入只写订阅本身，不生成首期缴费记录。
func (s *ItemService) Import(ctx context.Context, fileBytes []byte, filename, mode string,
	session *cauth.Session) (importer.Result, error) {
	if session == nil || session.TenantID == nil {
		return importer.Result{}, appErrors.New(appErrors.Unauthorized)
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "skip"
	}
	if mode != "skip" && mode != "strict" {
		return importer.Result{}, appErrors.NewMsg(appErrors.ParamError, "不支持的导入模式")
	}

	raw, err := importer.ParseRows(fileBytes, filename)
	if err != nil {
		return importer.Result{}, err
	}
	dataRows, err := importer.DataRows(raw)
	if err != nil {
		return importer.Result{}, err
	}
	cols, err := importer.MapHeaders(raw[0], subscriptionImportAliases,
		map[string]string{"name": "名称"})
	if err != nil {
		return importer.Result{}, err
	}

	res := importer.NewResult(len(dataRows))
	valid := make([]model.SubscriptionItem, 0, len(dataRows))
	for idx, row := range dataRows {
		rowNum := idx + 2
		if importer.IsEmptyRow(row) {
			res.Skipped++
			continue
		}
		item, warn, errMsg := buildSubscriptionImportRow(row, cols, rowNum)
		if errMsg != "" {
			res.AddError(rowNum, errMsg)
			continue
		}
		res.AddWarning(rowNum, warn)
		valid = append(valid, item)
	}
	if mode == "strict" && res.Failed > 0 {
		res.Skipped = res.Total - res.Failed
		return *res, nil
	}
	if len(valid) > 0 {
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for i := range valid {
				if err := tx.Create(&valid[i]).Error; err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return importer.Result{}, err
		}
	}
	res.Success = len(valid)
	return *res, nil
}

func buildSubscriptionImportRow(row []string, cols map[string]int, rowNum int) (model.SubscriptionItem, string, string) {
	name := importer.Cell(row, cols, "name")
	if name == "" {
		return model.SubscriptionItem{}, "", "名称不能为空"
	}
	if err := importer.MaxRunes(name, 64, "名称"); err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}

	cycle, ok := importer.ParseEnum(importer.Cell(row, cols, "billingCycle"), "账单周期", subscriptionCycleImport)
	if !ok {
		return model.SubscriptionItem{}, "", "账单周期不合法（月/季/年/一次性）"
	}
	normalizedCycle, err := normalizeCycle(cycle)
	if err != nil {
		return model.SubscriptionItem{}, "", "账单周期不合法（月/季/年/一次性）"
	}

	status, ok := importer.ParseEnum(importer.Cell(row, cols, "status"), "状态", subscriptionStatusImport)
	if !ok {
		return model.SubscriptionItem{}, "", "状态不合法（在用/暂停/已取消）"
	}
	normalizedStatus, err := normalizeStatus(status, "ACTIVE")
	if err != nil {
		return model.SubscriptionItem{}, "", "状态不合法（在用/暂停/已取消）"
	}

	price, err := importer.ParseDecimal(importer.Cell(row, cols, "price"), 2, "价格")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}
	rateNull, err := importer.ParseDecimal(importer.Cell(row, cols, "exchangeRate"), 4, "汇率")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}
	feeNull, err := importer.ParseDecimal(importer.Cell(row, cols, "fee"), 2, "手续费")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}
	var ratePtr, feePtr *decimal.Decimal
	if rateNull.Valid {
		v := rateNull.Decimal
		ratePtr = &v
	}
	if feeNull.Valid {
		v := feeNull.Decimal
		feePtr = &v
	}
	rate, err := normalizeRate(ratePtr)
	if err != nil {
		return model.SubscriptionItem{}, "", "汇率必须大于 0"
	}
	fee, err := normalizeFee(feePtr)
	if err != nil {
		return model.SubscriptionItem{}, "", "手续费不能为负数"
	}

	startPtr, err := importer.ParseDate(importer.Cell(row, cols, "startDate"), "开始日期")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}
	start := time.Now()
	if startPtr != nil {
		start = *startPtr
	}
	endPtr, err := importer.ParseDate(importer.Cell(row, cols, "endDate"), "结束日期")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}
	end, err := resolveEndDate(normalizedCycle, start, endPtr)
	if err != nil {
		return model.SubscriptionItem{}, "", "结束日期不能早于开始日期"
	}

	autoRenew, err := importer.ParseBool(importer.Cell(row, cols, "autoRenew"))
	if err != nil {
		return model.SubscriptionItem{}, "", "自动续费请填写 是/否"
	}
	remindDays, err := importer.ParseInt(importer.Cell(row, cols, "remindDays"), "提醒天数")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}
	seats, err := importer.ParseInt(importer.Cell(row, cols, "seats"), "席位数")
	if err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}

	currency := normalizeCurrency(importer.Cell(row, cols, "currency"))
	if len(currency) != 3 {
		return model.SubscriptionItem{}, "", "币种需为 3 位字母"
	}
	remark := importer.Cell(row, cols, "remark")
	if err := importer.MaxRunes(remark, 500, "备注"); err != nil {
		return model.SubscriptionItem{}, "", err.Error()
	}

	item := model.SubscriptionItem{
		Name:           name,
		Vendor:         strings.TrimSpace(importer.Cell(row, cols, "vendor")),
		Category:       normalizeCategory(importer.Cell(row, cols, "category")),
		Plan:           importer.Str(importer.Cell(row, cols, "plan")),
		AccountLabel:   importer.Str(importer.Cell(row, cols, "accountLabel")),
		BillingCycle:   normalizedCycle,
		Price:          scaleMoney(price.Decimal),
		Currency:       currency,
		ExchangeRate:   rate,
		Fee:            fee,
		StartDate:      start,
		EndDate:        end,
		AutoRenew:      resolveAutoRenew(autoRenew, normalizedCycle, normalizedStatus),
		Status:         normalizedStatus,
		RemindDays:     resolveRemindDays(remindDays),
		Seats:          resolveSeats(seats),
		Remark:         importer.Str(remark),
		Version:        0,
	}
	return item, "", ""
}
