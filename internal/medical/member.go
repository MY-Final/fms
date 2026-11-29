package medical

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type MemberCreateDTO struct {
	Name              string    `json:"name"`
	Relation          string    `json:"relation"`
	BoundUserID       *api.ID   `json:"boundUserId"`
	Gender            *int8     `json:"gender"`
	BirthDate         *api.Date `json:"birthDate"`
	BloodType         string    `json:"bloodType"`
	Allergies         string    `json:"allergies"`
	ChronicConditions string    `json:"chronicConditions"`
	Remark            string    `json:"remark"`
}

type MemberUpdateDTO = MemberCreateDTO

type MemberVO struct {
	ID                api.ID      `json:"id"`
	Name              string      `json:"name"`
	Relation          string      `json:"relation"`
	BoundUserID       *api.ID     `json:"boundUserId"`
	Gender            int8        `json:"gender"`
	BirthDate         *api.Date   `json:"birthDate"`
	BloodType         string      `json:"bloodType"`
	Allergies         *string     `json:"allergies"`
	ChronicConditions *string     `json:"chronicConditions"`
	Remark            *string     `json:"remark"`
	VisitCount        int64       `json:"visitCount"`
	TotalSpent        api.Decimal `json:"totalSpent"`
	CreateTime        api.Time    `json:"createTime"`
	UpdateTime        api.Time    `json:"updateTime"`
}

type MemberService struct {
	db *gorm.DB
}

func NewMemberService(db *gorm.DB) *MemberService { return &MemberService{db: db} }

func (s *MemberService) List(ctx context.Context) ([]MemberVO, error) {
	var rows []model.MedicalMember
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []MemberVO{}, nil
	}

	type aggRow struct {
		MemberID   int64           `gorm:"column:member_id"`
		VisitCount int64           `gorm:"column:visit_count"`
		TotalSpent decimal.Decimal `gorm:"column:total_spent"`
	}
	var aggs []aggRow
	if err := s.db.WithContext(ctx).Model(&model.MedicalVisit{}).
		Select("member_id, COUNT(*) AS visit_count, COALESCE(SUM(total_amount), 0) AS total_spent").
		Group("member_id").Scan(&aggs).Error; err != nil {
		return nil, err
	}
	aggMap := make(map[int64]aggRow, len(aggs))
	for _, a := range aggs {
		aggMap[a.MemberID] = a
	}

	out := make([]MemberVO, 0, len(rows))
	for _, r := range rows {
		agg := aggMap[r.ID]
		out = append(out, MemberVO{
			ID:                api.ID(r.ID),
			Name:              r.Name,
			Relation:          r.Relation,
			BoundUserID:       idPtr(r.BoundUserID),
			Gender:            r.Gender,
			BirthDate:         datePtr(r.BirthDate),
			BloodType:         r.BloodType,
			Allergies:         r.Allergies,
			ChronicConditions: r.ChronicConditions,
			Remark:            r.Remark,
			VisitCount:        agg.VisitCount,
			TotalSpent:        api.Dec(agg.TotalSpent),
			CreateTime:        api.Time{Time: r.CreateTime},
			UpdateTime:        api.Time{Time: r.UpdateTime},
		})
	}
	return out, nil
}

func (s *MemberService) Create(ctx context.Context, dto MemberCreateDTO) (int64, error) {
	var gender int8
	if dto.Gender != nil {
		gender = *dto.Gender
	}
	row := model.MedicalMember{
		Name:              strings.TrimSpace(dto.Name),
		Relation:          normalizeRelation(dto.Relation),
		BoundUserID:       rawIDPtr(dto.BoundUserID),
		Gender:            gender,
		BirthDate:         rawDatePtr(dto.BirthDate),
		BloodType:         normalizeBloodType(dto.BloodType),
		Allergies:         trimToNull(dto.Allergies),
		ChronicConditions: trimToNull(dto.ChronicConditions),
		Remark:            trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *MemberService) Update(ctx context.Context, id int64, dto MemberUpdateDTO) error {
	if _, err := s.requireMember(ctx, id); err != nil {
		return err
	}
	var gender int8
	if dto.Gender != nil {
		gender = *dto.Gender
	}
	return s.db.WithContext(ctx).Model(&model.MedicalMember{}).Where("id = ?", id).Updates(map[string]any{
		"name":               strings.TrimSpace(dto.Name),
		"relation":           normalizeRelation(dto.Relation),
		"bound_user_id":      rawIDPtr(dto.BoundUserID),
		"gender":             gender,
		"birth_date":         rawDatePtr(dto.BirthDate),
		"blood_type":         normalizeBloodType(dto.BloodType),
		"allergies":          trimToNull(dto.Allergies),
		"chronic_conditions": trimToNull(dto.ChronicConditions),
		"remark":             trimToNull(dto.Remark),
	}).Error
}

func (s *MemberService) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireMember(ctx, id); err != nil {
		return err
	}
	var visitCnt int64
	if err := s.db.WithContext(ctx).Model(&model.MedicalVisit{}).Where("member_id = ?", id).Count(&visitCnt).Error; err != nil {
		return err
	}
	var expCnt int64
	if err := s.db.WithContext(ctx).Model(&model.MedicalExpense{}).Where("member_id = ?", id).Count(&expCnt).Error; err != nil {
		return err
	}
	if visitCnt > 0 || expCnt > 0 {
		return appErrors.New(appErrors.MedicalMemberInUse)
	}
	return s.db.WithContext(ctx).Model(&model.MedicalMember{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *MemberService) requireMember(ctx context.Context, id int64) (model.MedicalMember, error) {
	var rows []model.MedicalMember
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.MedicalMember{}, err
	}
	if len(rows) == 0 {
		return model.MedicalMember{}, appErrors.New(appErrors.MedicalMemberNotFound)
	}
	return rows[0], nil
}

func normalizeRelation(v string) string {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "SELF", "SPOUSE", "PARENT", "CHILD", "OTHER":
		return strings.ToUpper(strings.TrimSpace(v))
	default:
		return "SELF"
	}
}

func normalizeBloodType(v string) string {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "A", "B", "AB", "O", "UNKNOWN":
		return strings.ToUpper(strings.TrimSpace(v))
	default:
		return "UNKNOWN"
	}
}

func trimToNull(v string) *string {
	s := strings.TrimSpace(v)
	if s == "" {
		return nil
	}
	return &s
}

func idPtr(v *int64) *api.ID {
	if v == nil || *v <= 0 {
		return nil
	}
	id := api.ID(*v)
	return &id
}

func rawIDPtr(v *api.ID) *int64 {
	if v == nil || *v <= 0 {
		return nil
	}
	id := int64(*v)
	return &id
}

func datePtr(v *time.Time) *api.Date {
	if v == nil {
		return nil
	}
	d := api.Date{Time: *v}
	return &d
}

func rawDatePtr(v *api.Date) *time.Time {
	if v == nil || v.IsZero() {
		return nil
	}
	t := v.Time
	return &t
}
