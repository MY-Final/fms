package bill

import (
	"context"
	"strings"
	"time"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/importer"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

var billImportHeaders = []string{
	"名称", "分类", "金额", "周期", "下次到期", "提醒天数", "自动缴费", "支付渠道", "状态", "备注",
}

var billImportSample = []string{
	"示例账单", "水电燃气", "120.00", "月度", "2026-12-01", "3", "否", "支付宝", "启用", "导入示例行，可删除后填写",
}

var billImportAliases = map[string]string{
	"名称": "name", "name": "name",
	"分类": "category", "category": "category",
	"金额": "amount", "amount": "amount",
	"周期": "cycle", "账单周期": "cycle", "cycle": "cycle",
	"下次到期": "nextDueDate", "下次到期日": "nextDueDate", "nextduedate": "nextDueDate", "next_due_date": "nextDueDate",
	"提醒天数": "remindDays", "reminddays": "remindDays", "remind_days": "remindDays",
	"自动缴费": "autoPay", "autopay": "autoPay", "auto_pay": "autoPay",
	"支付渠道": "paymentChannel", "paymentchannel": "paymentChannel", "payment_channel": "paymentChannel",
	"状态": "status", "status": "status",
	"备注": "remark", "remark": "remark",
}

var billCycleImport = map[string]string{
	"MONTHLY": "MONTHLY", "月": "MONTHLY", "月度": "MONTHLY", "每月": "MONTHLY",
	"QUARTERLY": "QUARTERLY", "季": "QUARTERLY", "季度": "QUARTERLY",
	"YEARLY": "YEARLY", "年": "YEARLY", "年度": "YEARLY", "每年": "YEARLY",
	"ONCE": "ONCE", "一次性": "ONCE",
}

var billStatusImport = map[string]string{
	"ACTIVE": "ACTIVE", "启用": "ACTIVE", "正常": "ACTIVE",
	"PAUSED": "PAUSED", "暂停": "PAUSED",
	"FINISHED": "FINISHED", "已完成": "FINISHED", "结束": "FINISHED",
}

// BuildImportTemplate 返回账单导入模板的表头与示例行。
func BuildImportTemplate() ([]string, []string) {
	return billImportHeaders, billImportSample
}

// Import 批量导入周期账单。
func (s *Service) Import(ctx context.Context, fileBytes []byte, filename, mode string,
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
	cols, err := importer.MapHeaders(raw[0], billImportAliases, map[string]string{
		"name": "名称", "nextDueDate": "下次到期",
	})
	if err != nil {
		return importer.Result{}, err
	}

	res := importer.NewResult(len(dataRows))
	valid := make([]model.BillItem, 0, len(dataRows))
	for idx, row := range dataRows {
		rowNum := idx + 2
		if importer.IsEmptyRow(row) {
			res.Skipped++
			continue
		}
		item, errMsg := buildBillImportRow(row, cols)
		if errMsg != "" {
			res.AddError(rowNum, errMsg)
			continue
		}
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

func buildBillImportRow(row []string, cols map[string]int) (model.BillItem, string) {
	name := importer.Cell(row, cols, "name")
	if name == "" {
		return model.BillItem{}, "名称不能为空"
	}
	if err := importer.MaxRunes(name, 64, "名称"); err != nil {
		return model.BillItem{}, err.Error()
	}

	dueText := importer.Cell(row, cols, "nextDueDate")
	if dueText == "" {
		return model.BillItem{}, "下次到期不能为空"
	}
	duePtr, err := importer.ParseDate(dueText, "下次到期")
	if err != nil || duePtr == nil {
		return model.BillItem{}, "下次到期日期格式不正确（期望 yyyy-MM-dd）"
	}

	cycle, ok := importer.ParseEnum(importer.Cell(row, cols, "cycle"), "周期", billCycleImport)
	if !ok {
		return model.BillItem{}, "周期不合法（月/季/年/一次性）"
	}
	normalizedCycle, err := normalizeCycle(cycle)
	if err != nil {
		return model.BillItem{}, "周期不合法（月/季/年/一次性）"
	}

	status, ok := importer.ParseEnum(importer.Cell(row, cols, "status"), "状态", billStatusImport)
	if !ok {
		return model.BillItem{}, "状态不合法（启用/暂停/已完成）"
	}
	if status == "" {
		status = "ACTIVE"
	}

	amount, err := importer.ParseDecimal(importer.Cell(row, cols, "amount"), 2, "金额")
	if err != nil {
		return model.BillItem{}, err.Error()
	}
	remindDays, err := importer.ParseInt(importer.Cell(row, cols, "remindDays"), "提醒天数")
	if err != nil {
		return model.BillItem{}, err.Error()
	}
	autoPay, err := importer.ParseBool(importer.Cell(row, cols, "autoPay"))
	if err != nil {
		return model.BillItem{}, "自动缴费请填写 是/否"
	}
	autoPayValue := int8(0)
	if autoPay != nil && *autoPay {
		autoPayValue = 1
	}
	days := 0
	if remindDays != nil {
		if *remindDays < 0 || *remindDays > 365 {
			return model.BillItem{}, "提醒天数需在 0-365 之间"
		}
		days = *remindDays
	}
	category := strings.TrimSpace(importer.Cell(row, cols, "category"))
	if category == "" {
		category = "OTHER"
	}
	remark := importer.Cell(row, cols, "remark")
	if err := importer.MaxRunes(remark, 500, "备注"); err != nil {
		return model.BillItem{}, err.Error()
	}

	return model.BillItem{
		Name:           name,
		Category:       category,
		Amount:         amount,
		Cycle:          normalizedCycle,
		NextDueDate:    *duePtr,
		RemindDays:     days,
		AutoPay:        autoPayValue,
		PaymentChannel: importer.Str(importer.Cell(row, cols, "paymentChannel")),
		Status:         status,
		Remark:         importer.Str(remark),
	}, ""
}

var _ = time.Now
