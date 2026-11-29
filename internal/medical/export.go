package medical

import (
	"context"
	"strings"
	"time"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"
)

var visitExportHeaders = []string{
	"成员", "就诊类型", "就诊日期", "医院", "科室", "医生", "诊断",
	"治疗摘要", "复诊日期", "总金额", "医保金额", "自付金额", "商保金额", "报销状态", "备注",
}

func (s *VisitService) Export(ctx context.Context, query VisitQueryDTO, session *cauth.Session) ([]string, [][]string, error) {
	q, err := s.applyFilters(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}), query, session)
	if err != nil {
		return nil, nil, err
	}
	if session != nil && session.TenantID != nil {
		q = q.Where("tenant_id = ?", *session.TenantID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError, "导出记录超过 50000 行，请缩小筛选范围")
	}

	var items []model.MedicalVisit
	if err := q.Order("visit_date DESC, id DESC").Limit(export.MaxExportRows).Find(&items).Error; err != nil {
		return nil, nil, err
	}

	memberNames := map[int64]string{}
	if session != nil && session.TenantID != nil {
		var members []model.MedicalMember
		if err := s.db.WithContext(ctx).Select("id, name").Where("tenant_id = ?", *session.TenantID).Find(&members).Error; err == nil {
			for _, m := range members {
				memberNames[m.ID] = m.Name
			}
		}
	}

	rows := make([][]string, 0, len(items))
	for _, it := range items {
		rows = append(rows, []string{
			memberNames[it.MemberID],
			it.VisitType,
			it.VisitDate.Format("2006-01-02"),
			it.Hospital,
			strPtrVal(it.Department),
			strPtrVal(it.Doctor),
			strPtrVal(it.Diagnosis),
			strPtrVal(it.TreatmentSummary),
			optDateStr(it.FollowUpDate),
			it.TotalAmount.String(),
			it.InsuranceAmount.String(),
			it.SelfPayAmount.String(),
			it.CommercialAmount.String(),
			it.ReimburseStatus,
			strPtrVal(it.Remark),
		})
	}
	return visitExportHeaders, rows, nil
}

func strPtrVal(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func optDateStr(p *time.Time) string {
	if p == nil {
		return ""
	}
	return p.Format("2006-01-02")
}
