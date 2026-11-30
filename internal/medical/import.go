package medical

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

var visitImportHeaders = []string{
	"就诊人", "就诊类型", "就诊日期", "医院", "科室", "医生", "诊断", "治疗摘要",
	"复诊日期", "提醒天数", "总费用", "医保支付", "个人自付", "商保支付", "报销状态", "可见性", "备注",
}

var visitImportSample = []string{
	"本人", "门诊", "2026-11-01", "市第一人民医院", "内科", "张医生", "上呼吸道感染", "对症用药 3 天",
	"", "3", "268.50", "168.50", "100.00", "0", "无需报销", "空间成员可见", "导入示例行，可删除后填写",
}

var visitImportAliases = map[string]string{
	"就诊人": "member", "member": "member",
	"就诊类型": "visitType", "visittype": "visitType", "visit_type": "visitType",
	"就诊日期": "visitDate", "visitdate": "visitDate", "visit_date": "visitDate",
	"医院": "hospital", "hospital": "hospital",
	"科室": "department", "department": "department",
	"医生": "doctor", "doctor": "doctor",
	"诊断": "diagnosis", "diagnosis": "diagnosis",
	"治疗摘要": "summary", "treatment": "summary", "treatment_summary": "summary",
	"复诊日期": "followUpDate", "followupdate": "followUpDate", "follow_up_date": "followUpDate",
	"提醒天数": "remindDays", "reminddays": "remindDays", "remind_days": "remindDays",
	"总费用": "totalAmount", "totalamount": "totalAmount", "total_amount": "totalAmount",
	"医保支付": "insuranceAmount", "insuranceamount": "insuranceAmount", "insurance_amount": "insuranceAmount",
	"个人自付": "selfPayAmount", "selfpayamount": "selfPayAmount", "self_pay_amount": "selfPayAmount",
	"商保支付": "commercialAmount", "commercialamount": "commercialAmount", "commercial_amount": "commercialAmount",
	"报销状态": "reimburseStatus", "reimbursestatus": "reimburseStatus", "reimburse_status": "reimburseStatus",
	"可见性": "visibility", "visibility": "visibility",
	"备注": "remark", "remark": "remark",
}

var visitTypeImport = map[string]string{
	"OUTPATIENT": "OUTPATIENT", "门诊": "OUTPATIENT",
	"EMERGENCY": "EMERGENCY", "急诊": "EMERGENCY",
	"INPATIENT": "INPATIENT", "住院": "INPATIENT",
	"CHECKUP": "CHECKUP", "体检": "CHECKUP",
	"ONLINE": "ONLINE", "线上": "ONLINE", "互联网": "ONLINE",
}

var reimburseImport = map[string]string{
	"NONE": "NONE", "无需报销": "NONE",
	"PENDING": "PENDING", "待报销": "PENDING",
	"REIMBURSED": "REIMBURSED", "已报销": "REIMBURSED",
	"REJECTED": "REJECTED", "报销被拒": "REJECTED",
}

var visibilityImport = map[string]string{
	"FAMILY": "FAMILY", "空间成员可见": "FAMILY", "家庭可见": "FAMILY",
	"PRIVATE": "PRIVATE", "仅自己可见": "PRIVATE", "私密": "PRIVATE",
}

// BuildVisitImportTemplate 返回就诊记录导入模板的表头与示例行。
func BuildVisitImportTemplate() ([]string, []string) {
	return visitImportHeaders, visitImportSample
}

// ImportVisits 批量导入就诊记录，就诊人按姓名匹配健康档案成员。
func (s *VisitService) ImportVisits(ctx context.Context, fileBytes []byte, filename, mode string,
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
	cols, err := importer.MapHeaders(raw[0], visitImportAliases, map[string]string{
		"member": "就诊人", "visitDate": "就诊日期", "hospital": "医院",
	})
	if err != nil {
		return importer.Result{}, err
	}

	memberMap, err := s.importMembers(ctx, *session.TenantID)
	if err != nil {
		return importer.Result{}, err
	}

	res := importer.NewResult(len(dataRows))
	valid := make([]model.MedicalVisit, 0, len(dataRows))
	for idx, row := range dataRows {
		rowNum := idx + 2
		if importer.IsEmptyRow(row) {
			res.Skipped++
			continue
		}
		visit, warn, errMsg := buildVisitImportRow(row, cols, memberMap)
		if errMsg != "" {
			res.AddError(rowNum, errMsg)
			continue
		}
		res.AddWarning(rowNum, warn)
		valid = append(valid, visit)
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

func (s *VisitService) importMembers(ctx context.Context, tenantID int64) (map[string]int64, error) {
	var members []model.MedicalMember
	if err := s.db.WithContext(ctx).Select("id, name").
		Where("tenant_id = ?", tenantID).Find(&members).Error; err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(members))
	for _, member := range members {
		out[strings.TrimSpace(member.Name)] = member.ID
	}
	return out, nil
}

func buildVisitImportRow(row []string, cols map[string]int, memberMap map[string]int64) (model.MedicalVisit, string, string) {
	memberName := importer.Cell(row, cols, "member")
	if memberName == "" {
		return model.MedicalVisit{}, "", "就诊人不能为空"
	}
	memberID, ok := memberMap[memberName]
	if !ok {
		return model.MedicalVisit{}, "", "健康档案中找不到成员「" + memberName + "」，请先添加"
	}

	visitDateText := importer.Cell(row, cols, "visitDate")
	if visitDateText == "" {
		return model.MedicalVisit{}, "", "就诊日期不能为空"
	}
	visitDate, err := importer.ParseDate(visitDateText, "就诊日期")
	if err != nil || visitDate == nil {
		return model.MedicalVisit{}, "", "就诊日期格式不正确（期望 yyyy-MM-dd）"
	}

	hospital := importer.Cell(row, cols, "hospital")
	if hospital == "" {
		return model.MedicalVisit{}, "", "医院不能为空"
	}
	if err := importer.MaxRunes(hospital, 120, "医院"); err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}

	visitType, ok := importer.ParseEnum(importer.Cell(row, cols, "visitType"), "就诊类型", visitTypeImport)
	if !ok {
		return model.MedicalVisit{}, "", "就诊类型不合法（门诊/急诊/住院/体检/线上）"
	}
	if visitType == "" {
		visitType = "OUTPATIENT"
	}

	reimburse, ok := importer.ParseEnum(importer.Cell(row, cols, "reimburseStatus"), "报销状态", reimburseImport)
	if !ok {
		return model.MedicalVisit{}, "", "报销状态不合法（无需报销/待报销/已报销/报销被拒）"
	}
	if reimburse == "" {
		reimburse = "NONE"
	}

	visibility, ok := importer.ParseEnum(importer.Cell(row, cols, "visibility"), "可见性", visibilityImport)
	if !ok {
		return model.MedicalVisit{}, "", "可见性不合法（空间成员可见/仅自己可见）"
	}
	if visibility == "" {
		visibility = "FAMILY"
	}

	followUp, err := importer.ParseDate(importer.Cell(row, cols, "followUpDate"), "复诊日期")
	if err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}
	remindDays, err := importer.ParseInt(importer.Cell(row, cols, "remindDays"), "提醒天数")
	if err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}
	days := 0
	if remindDays != nil {
		if *remindDays < 0 || *remindDays > 365 {
			return model.MedicalVisit{}, "", "提醒天数需在 0-365 之间"
		}
		days = *remindDays
	}

	total, err := importer.ParseDecimal(importer.Cell(row, cols, "totalAmount"), 2, "总费用")
	if err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}
	insurance, err := importer.ParseDecimal(importer.Cell(row, cols, "insuranceAmount"), 2, "医保支付")
	if err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}
	selfPay, err := importer.ParseDecimal(importer.Cell(row, cols, "selfPayAmount"), 2, "个人自付")
	if err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}
	commercial, err := importer.ParseDecimal(importer.Cell(row, cols, "commercialAmount"), 2, "商保支付")
	if err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}

	remark := importer.Cell(row, cols, "remark")
	if err := importer.MaxRunes(remark, 500, "备注"); err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}
	summary := importer.Cell(row, cols, "summary")
	if err := importer.MaxRunes(summary, 2000, "治疗摘要"); err != nil {
		return model.MedicalVisit{}, "", err.Error()
	}

	visit := model.MedicalVisit{
		MemberID:         memberID,
		VisitType:        visitType,
		VisitDate:        *visitDate,
		Hospital:         hospital,
		Department:       importer.Str(importer.Cell(row, cols, "department")),
		Doctor:           importer.Str(importer.Cell(row, cols, "doctor")),
		Diagnosis:        importer.Str(importer.Cell(row, cols, "diagnosis")),
		TreatmentSummary: importer.Str(summary),
		FollowUpDate:     followUp,
		RemindDays:       days,
		TotalAmount:      moneyOrZero(total),
		InsuranceAmount:  moneyOrZero(insurance),
		SelfPayAmount:    moneyOrZero(selfPay),
		CommercialAmount: moneyOrZero(commercial),
		ReimburseStatus:  reimburse,
		Visibility:       visibility,
		Remark:           importer.Str(remark),
	}
	return visit, "", ""
}

func moneyOrZero(value decimal.NullDecimal) decimal.Decimal {
	if !value.Valid {
		return decimal.Zero
	}
	return value.Decimal
}

var _ = time.Now
