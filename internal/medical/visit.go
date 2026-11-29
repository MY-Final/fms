package medical

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type VisitCreateDTO struct {
	MemberID         *api.ID          `json:"memberId"`
	VisitType        string           `json:"visitType"`
	VisitDate        *api.Date        `json:"visitDate"`
	Hospital         string           `json:"hospital"`
	Department       string           `json:"department"`
	Doctor           string           `json:"doctor"`
	Diagnosis        string           `json:"diagnosis"`
	TreatmentSummary string           `json:"treatmentSummary"`
	FollowUpDate     *api.Date        `json:"followUpDate"`
	RemindDays       *int             `json:"remindDays"`
	TotalAmount      *decimal.Decimal `json:"totalAmount"`
	InsuranceAmount  *decimal.Decimal `json:"insuranceAmount"`
	SelfPayAmount    *decimal.Decimal `json:"selfPayAmount"`
	CommercialAmount *decimal.Decimal `json:"commercialAmount"`
	ReimburseStatus  string           `json:"reimburseStatus"`
	Visibility       string           `json:"visibility"`
	Remark           string           `json:"remark"`
}

type VisitUpdateDTO = VisitCreateDTO

type VisitQueryDTO struct {
	MemberID        *api.ID
	VisitType       string
	ReimburseStatus string
	Keyword         string
	FromDate        *api.Date
	ToDate          *api.Date
}

type VisitVO struct {
	ID               api.ID      `json:"id"`
	MemberID         api.ID      `json:"memberId"`
	MemberName       string      `json:"memberName"`
	VisitType        string      `json:"visitType"`
	VisitDate        api.Date    `json:"visitDate"`
	Hospital         string      `json:"hospital"`
	Department       *string     `json:"department"`
	Doctor           *string     `json:"doctor"`
	Diagnosis        *string     `json:"diagnosis"`
	TreatmentSummary *string     `json:"treatmentSummary"`
	FollowUpDate     *api.Date   `json:"followUpDate"`
	RemindDays       int         `json:"remindDays"`
	TotalAmount      api.Decimal `json:"totalAmount"`
	InsuranceAmount  api.Decimal `json:"insuranceAmount"`
	SelfPayAmount    api.Decimal `json:"selfPayAmount"`
	CommercialAmount api.Decimal `json:"commercialAmount"`
	ReimburseStatus  string      `json:"reimburseStatus"`
	Visibility       string      `json:"visibility"`
	Remark           *string     `json:"remark"`
	CreateTime       api.Time    `json:"createTime"`
	UpdateTime       api.Time    `json:"updateTime"`
}

type VisitStatsVO struct {
	VisitCount          int64       `json:"visitCount"`
	TotalAmount         api.Decimal `json:"totalAmount"`
	InsuranceAmount     api.Decimal `json:"insuranceAmount"`
	SelfPayAmount       api.Decimal `json:"selfPayAmount"`
	CommercialAmount    api.Decimal `json:"commercialAmount"`
	PendingReimburseCnt int64       `json:"pendingReimburseCount"`
	UpcomingFollowUpCnt int64       `json:"upcomingFollowUpCount"`
}

type VisitService struct {
	db *gorm.DB
}

func NewVisitService(db *gorm.DB) *VisitService { return &VisitService{db: db} }

func (s *VisitService) Page(ctx context.Context, page api.PageQuery, query VisitQueryDTO, session *cauth.Session) (api.PageResult[VisitVO], error) {
	q, err := s.applyFilters(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}), query, session)
	if err != nil {
		return api.PageResult[VisitVO]{}, err
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[VisitVO]{}, err
	}
	var rows []model.MedicalVisit
	if total > 0 {
		if err := q.Order("visit_date DESC").Order("id DESC").
			Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
			return api.PageResult[VisitVO]{}, err
		}
	}
	vos, err := s.toVOs(ctx, rows)
	if err != nil {
		return api.PageResult[VisitVO]{}, err
	}
	return api.NewPageResult(vos, total, page.Current, page.Size), nil
}

func (s *VisitService) Stats(ctx context.Context, session *cauth.Session) (VisitStatsVO, error) {
	q, err := s.applyPrivacyFilter(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}), session)
	if err != nil {
		return VisitStatsVO{}, err
	}
	type sumRow struct {
		Cnt        int64           `gorm:"column:cnt"`
		Total      decimal.Decimal `gorm:"column:total"`
		Insurance  decimal.Decimal `gorm:"column:insurance"`
		SelfPay    decimal.Decimal `gorm:"column:self_pay"`
		Commercial decimal.Decimal `gorm:"column:commercial"`
	}
	var sum sumRow
	if err := q.Select(`COUNT(*) AS cnt,
		COALESCE(SUM(total_amount), 0) AS total,
		COALESCE(SUM(insurance_amount), 0) AS insurance,
		COALESCE(SUM(self_pay_amount), 0) AS self_pay,
		COALESCE(SUM(commercial_amount), 0) AS commercial`).Scan(&sum).Error; err != nil {
		return VisitStatsVO{}, err
	}

	pendingQ, err := s.applyPrivacyFilter(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}), session)
	if err != nil {
		return VisitStatsVO{}, err
	}
	var pendingCnt int64
	if err := pendingQ.Where("reimburse_status = ?", "PENDING").Count(&pendingCnt).Error; err != nil {
		return VisitStatsVO{}, err
	}

	followQ, err := s.applyPrivacyFilter(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}), session)
	if err != nil {
		return VisitStatsVO{}, err
	}
	today := time.Now().Format("2006-01-02")
	soon := time.Now().AddDate(0, 0, 14).Format("2006-01-02")
	var followCnt int64
	if err := followQ.Where("follow_up_date IS NOT NULL AND follow_up_date BETWEEN ? AND ?", today, soon).Count(&followCnt).Error; err != nil {
		return VisitStatsVO{}, err
	}

	return VisitStatsVO{
		VisitCount:          sum.Cnt,
		TotalAmount:         api.Dec(sum.Total),
		InsuranceAmount:     api.Dec(sum.Insurance),
		SelfPayAmount:       api.Dec(sum.SelfPay),
		CommercialAmount:    api.Dec(sum.Commercial),
		PendingReimburseCnt: pendingCnt,
		UpcomingFollowUpCnt: followCnt,
	}, nil
}

func (s *VisitService) Create(ctx context.Context, dto VisitCreateDTO) (int64, error) {
	row, err := s.buildModel(ctx, dto)
	if err != nil {
		return 0, err
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *VisitService) Update(ctx context.Context, id int64, dto VisitUpdateDTO, session *cauth.Session) error {
	if _, err := s.requireVisibleVisit(ctx, id, session); err != nil {
		return err
	}
	row, err := s.buildModel(ctx, dto)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.MedicalVisit{}).Where("id = ?", id).Updates(map[string]any{
		"member_id":         row.MemberID,
		"visit_type":        row.VisitType,
		"visit_date":        row.VisitDate,
		"hospital":          row.Hospital,
		"department":        row.Department,
		"doctor":            row.Doctor,
		"diagnosis":         row.Diagnosis,
		"treatment_summary": row.TreatmentSummary,
		"follow_up_date":    row.FollowUpDate,
		"remind_days":       row.RemindDays,
		"total_amount":      row.TotalAmount,
		"insurance_amount":  row.InsuranceAmount,
		"self_pay_amount":   row.SelfPayAmount,
		"commercial_amount": row.CommercialAmount,
		"reimburse_status":  row.ReimburseStatus,
		"visibility":        row.Visibility,
		"remark":            row.Remark,
	}).Error
}

func (s *VisitService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	if _, err := s.requireVisibleVisit(ctx, id, session); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.MedicalExpense{}).Where("visit_id = ?", id).Update("deleted", 1).Error; err != nil {
			return err
		}
		return tx.Model(&model.MedicalVisit{}).Where("id = ?", id).Update("deleted", 1).Error
	})
}

func (s *VisitService) buildModel(ctx context.Context, dto VisitCreateDTO) (model.MedicalVisit, error) {
	if dto.MemberID == nil || *dto.MemberID <= 0 {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalMemberNotFound)
	}
	var memberCnt int64
	if err := s.db.WithContext(ctx).Model(&model.MedicalMember{}).Where("id = ?", int64(*dto.MemberID)).Count(&memberCnt).Error; err != nil {
		return model.MedicalVisit{}, err
	}
	if memberCnt == 0 {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalMemberNotFound)
	}
	visitType, ok := normalizeVisitType(dto.VisitType)
	if !ok {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalVisitTypeInvalid)
	}
	reimburseStatus, ok := normalizeReimburseStatus(dto.ReimburseStatus)
	if !ok {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalReimburseInvalid)
	}
	visibility, ok := normalizeVisibility(dto.Visibility)
	if !ok {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalVisibilityInvalid)
	}
	total := zeroIfNil(dto.TotalAmount)
	insurance := zeroIfNil(dto.InsuranceAmount)
	selfPay := zeroIfNil(dto.SelfPayAmount)
	commercial := zeroIfNil(dto.CommercialAmount)
	if total.IsNegative() || insurance.IsNegative() || selfPay.IsNegative() || commercial.IsNegative() {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalAmountInvalid)
	}
	remindDays := 3
	if dto.RemindDays != nil && *dto.RemindDays >= 0 {
		remindDays = *dto.RemindDays
	}
	return model.MedicalVisit{
		MemberID:         int64(*dto.MemberID),
		VisitType:        visitType,
		VisitDate:        dto.VisitDate.Time,
		Hospital:         strings.TrimSpace(dto.Hospital),
		Department:       trimToNull(dto.Department),
		Doctor:           trimToNull(dto.Doctor),
		Diagnosis:        trimToNull(dto.Diagnosis),
		TreatmentSummary: trimToNull(dto.TreatmentSummary),
		FollowUpDate:     rawDatePtr(dto.FollowUpDate),
		RemindDays:       remindDays,
		TotalAmount:      total,
		InsuranceAmount:  insurance,
		SelfPayAmount:    selfPay,
		CommercialAmount: commercial,
		ReimburseStatus:  reimburseStatus,
		Visibility:       visibility,
		Remark:           trimToNull(dto.Remark),
	}, nil
}

func (s *VisitService) applyFilters(ctx context.Context, q *gorm.DB, query VisitQueryDTO, session *cauth.Session) (*gorm.DB, error) {
	q, err := s.applyPrivacyFilter(ctx, q, session)
	if err != nil {
		return nil, err
	}
	if query.MemberID != nil && *query.MemberID > 0 {
		q = q.Where("member_id = ?", int64(*query.MemberID))
	}
	if vt := strings.ToUpper(strings.TrimSpace(query.VisitType)); vt != "" {
		q = q.Where("visit_type = ?", vt)
	}
	if rs := strings.ToUpper(strings.TrimSpace(query.ReimburseStatus)); rs != "" {
		q = q.Where("reimburse_status = ?", rs)
	}
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(hospital LIKE ? OR department LIKE ? OR doctor LIKE ? OR diagnosis LIKE ?)", like, like, like, like)
	}
	if query.FromDate != nil && !query.FromDate.IsZero() {
		q = q.Where("visit_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil && !query.ToDate.IsZero() {
		q = q.Where("visit_date <= ?", query.ToDate.Time)
	}
	return q, nil
}

// applyPrivacyFilter 对 PRIVATE 就诊记录做隐私隔离：OWNER / 平台超管可见全部，
// 其他成员仅可见 FAMILY 记录、本人创建的记录或 bound_user_id 为本人的成员记录。
func (s *VisitService) applyPrivacyFilter(ctx context.Context, q *gorm.DB, session *cauth.Session) (*gorm.DB, error) {
	if session == nil || session.PlatformAdmin {
		return q, nil
	}
	if session.TenantID != nil {
		roles, err := cauth.LoadRoleCodes(ctx, s.db, session.UserID, *session.TenantID)
		if err != nil {
			return nil, err
		}
		for _, r := range roles {
			if r == "OWNER" {
				return q, nil
			}
		}
	}
	var boundMemberIDs []int64
	if err := s.db.WithContext(ctx).Model(&model.MedicalMember{}).
		Where("bound_user_id = ?", session.UserID).
		Pluck("id", &boundMemberIDs).Error; err != nil {
		return nil, err
	}
	if len(boundMemberIDs) > 0 {
		return q.Where("(visibility = 'FAMILY' OR create_by = ? OR member_id IN ?)", session.UserID, boundMemberIDs), nil
	}
	return q.Where("(visibility = 'FAMILY' OR create_by = ?)", session.UserID), nil
}

func (s *VisitService) requireVisibleVisit(ctx context.Context, id int64, session *cauth.Session) (model.MedicalVisit, error) {
	q, err := s.applyPrivacyFilter(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}).Where("id = ?", id), session)
	if err != nil {
		return model.MedicalVisit{}, err
	}
	var rows []model.MedicalVisit
	if err := q.Limit(1).Find(&rows).Error; err != nil {
		return model.MedicalVisit{}, err
	}
	if len(rows) == 0 {
		return model.MedicalVisit{}, appErrors.New(appErrors.MedicalVisitNotFound)
	}
	return rows[0], nil
}

func (s *VisitService) toVOs(ctx context.Context, rows []model.MedicalVisit) ([]VisitVO, error) {
	if len(rows) == 0 {
		return []VisitVO{}, nil
	}
	memberIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		memberIDs = append(memberIDs, r.MemberID)
	}
	var members []model.MedicalMember
	if err := s.db.WithContext(ctx).Where("id IN ?", memberIDs).Find(&members).Error; err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(members))
	for _, m := range members {
		names[m.ID] = m.Name
	}
	out := make([]VisitVO, 0, len(rows))
	for _, r := range rows {
		out = append(out, VisitVO{
			ID:               api.ID(r.ID),
			MemberID:         api.ID(r.MemberID),
			MemberName:       names[r.MemberID],
			VisitType:        r.VisitType,
			VisitDate:        api.Date{Time: r.VisitDate},
			Hospital:         r.Hospital,
			Department:       r.Department,
			Doctor:           r.Doctor,
			Diagnosis:        r.Diagnosis,
			TreatmentSummary: r.TreatmentSummary,
			FollowUpDate:     datePtr(r.FollowUpDate),
			RemindDays:       r.RemindDays,
			TotalAmount:      api.Dec(r.TotalAmount),
			InsuranceAmount:  api.Dec(r.InsuranceAmount),
			SelfPayAmount:    api.Dec(r.SelfPayAmount),
			CommercialAmount: api.Dec(r.CommercialAmount),
			ReimburseStatus:  r.ReimburseStatus,
			Visibility:       r.Visibility,
			Remark:           r.Remark,
			CreateTime:       api.Time{Time: r.CreateTime},
			UpdateTime:       api.Time{Time: r.UpdateTime},
		})
	}
	return out, nil
}

func normalizeVisitType(v string) (string, bool) {
	s := strings.ToUpper(strings.TrimSpace(v))
	if s == "" {
		return "OUTPATIENT", true
	}
	switch s {
	case "OUTPATIENT", "EMERGENCY", "INPATIENT", "CHECKUP", "ONLINE":
		return s, true
	default:
		return "", false
	}
}

func normalizeReimburseStatus(v string) (string, bool) {
	s := strings.ToUpper(strings.TrimSpace(v))
	if s == "" {
		return "NONE", true
	}
	switch s {
	case "NONE", "PENDING", "REIMBURSED", "REJECTED":
		return s, true
	default:
		return "", false
	}
}

func normalizeVisibility(v string) (string, bool) {
	s := strings.ToUpper(strings.TrimSpace(v))
	if s == "" {
		return "FAMILY", true
	}
	switch s {
	case "FAMILY", "PRIVATE":
		return s, true
	default:
		return "", false
	}
}

func zeroIfNil(v *decimal.Decimal) decimal.Decimal {
	if v == nil {
		return decimal.Zero
	}
	return *v
}
