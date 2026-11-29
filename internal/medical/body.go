package medical

import (
	"context"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type BodyGoalDTO struct {
	MemberID       *api.ID          `json:"memberId"`
	HeightCM       *decimal.Decimal `json:"heightCm"`
	StartWeightKG  *decimal.Decimal `json:"startWeightKg"`
	TargetWeightKG *decimal.Decimal `json:"targetWeightKg"`
	TargetDate     *api.Date        `json:"targetDate"`
	Remark         string           `json:"remark"`
}

type BodyLogCreateDTO struct {
	MemberID   *api.ID          `json:"memberId"`
	RecordDate *api.Date        `json:"recordDate"`
	WeightKG   *decimal.Decimal `json:"weightKg"`
	BodyFatPct *decimal.Decimal `json:"bodyFatPct"`
	WaistCM    *decimal.Decimal `json:"waistCm"`
	Remark     string           `json:"remark"`
}

type BodyGoalVO struct {
	MemberID       api.ID       `json:"memberId"`
	HeightCM       *api.Decimal `json:"heightCm"`
	StartWeightKG  *api.Decimal `json:"startWeightKg"`
	TargetWeightKG *api.Decimal `json:"targetWeightKg"`
	TargetDate     *api.Date    `json:"targetDate"`
	Remark         *string      `json:"remark"`
}

type BodyLogVO struct {
	ID         api.ID       `json:"id"`
	MemberID   api.ID       `json:"memberId"`
	RecordDate api.Date     `json:"recordDate"`
	WeightKG   api.Decimal  `json:"weightKg"`
	BodyFatPct *api.Decimal `json:"bodyFatPct"`
	WaistCM    *api.Decimal `json:"waistCm"`
	BMI        *api.Decimal `json:"bmi"`
	Remark     *string      `json:"remark"`
	CreateTime api.Time     `json:"createTime"`
}

type BodyOverviewVO struct {
	Goal           BodyGoalVO   `json:"goal"`
	LatestWeightKG *api.Decimal `json:"latestWeightKg"`
	LatestBMI      *api.Decimal `json:"latestBmi"`
	BMILabel       string       `json:"bmiLabel"`
	LatestBodyFat  *api.Decimal `json:"latestBodyFat"`
	LatestWaistCM  *api.Decimal `json:"latestWaistCm"`
	ChangeFromStart *api.Decimal `json:"changeFromStart"`
	ToTarget       *api.Decimal `json:"toTarget"`
	LogCount       int64        `json:"logCount"`
	Logs           []BodyLogVO  `json:"logs"`
}

type BodyService struct {
	db *gorm.DB
}

func NewBodyService(db *gorm.DB) *BodyService { return &BodyService{db: db} }

func (s *BodyService) Overview(ctx context.Context, memberID int64) (BodyOverviewVO, error) {
	if err := s.ensureMember(ctx, memberID); err != nil {
		return BodyOverviewVO{}, err
	}
	var goalRows []model.MedicalBodyGoal
	if err := s.db.WithContext(ctx).Where("member_id = ?", memberID).Limit(1).Find(&goalRows).Error; err != nil {
		return BodyOverviewVO{}, err
	}
	goalVO := BodyGoalVO{MemberID: api.ID(memberID)}
	var heightCM *decimal.Decimal
	var startWeight, targetWeight *decimal.Decimal
	if len(goalRows) > 0 {
		g := goalRows[0]
		goalVO.HeightCM = api.DecNull(g.HeightCM)
		goalVO.StartWeightKG = api.DecNull(g.StartWeightKG)
		goalVO.TargetWeightKG = api.DecNull(g.TargetWeightKG)
		goalVO.TargetDate = datePtr(g.TargetDate)
		goalVO.Remark = g.Remark
		if g.HeightCM.Valid {
			v := g.HeightCM.Decimal
			heightCM = &v
		}
		if g.StartWeightKG.Valid {
			v := g.StartWeightKG.Decimal
			startWeight = &v
		}
		if g.TargetWeightKG.Valid {
			v := g.TargetWeightKG.Decimal
			targetWeight = &v
		}
	}

	var logRows []model.MedicalBodyLog
	if err := s.db.WithContext(ctx).Where("member_id = ?", memberID).
		Order("record_date DESC").Order("id DESC").Limit(180).Find(&logRows).Error; err != nil {
		return BodyOverviewVO{}, err
	}
	logs := make([]BodyLogVO, 0, len(logRows))
	for _, r := range logRows {
		logs = append(logs, BodyLogVO{
			ID:         api.ID(r.ID),
			MemberID:   api.ID(r.MemberID),
			RecordDate: api.Date{Time: r.RecordDate},
			WeightKG:   api.Dec(r.WeightKG),
			BodyFatPct: api.DecNull(r.BodyFatPct),
			WaistCM:    api.DecNull(r.WaistCM),
			BMI:        api.DecNull(r.BMI),
			Remark:     r.Remark,
			CreateTime: api.Time{Time: r.CreateTime},
		})
	}

	out := BodyOverviewVO{
		Goal:     goalVO,
		LogCount: int64(len(logs)),
		Logs:     logs,
	}
	if len(logRows) > 0 {
		latest := logRows[0]
		w := api.Dec(latest.WeightKG)
		out.LatestWeightKG = &w
		out.LatestBodyFat = api.DecNull(latest.BodyFatPct)
		out.LatestWaistCM = api.DecNull(latest.WaistCM)

		bmi := latest.BMI
		if !bmi.Valid && heightCM != nil {
			bmi = calcBMI(latest.WeightKG, heightCM)
		}
		if bmi.Valid {
			b := api.Dec(bmi.Decimal)
			out.LatestBMI = &b
			out.BMILabel = bmiLabel(bmi.Decimal)
		}
		if startWeight != nil {
			diff := api.Dec(latest.WeightKG.Sub(*startWeight))
			out.ChangeFromStart = &diff
		}
		if targetWeight != nil {
			rem := api.Dec(latest.WeightKG.Sub(*targetWeight))
			out.ToTarget = &rem
		}
	}
	return out, nil
}

func (s *BodyService) UpsertGoal(ctx context.Context, dto BodyGoalDTO) error {
	if dto.MemberID == nil || *dto.MemberID <= 0 {
		return appErrors.New(appErrors.MedicalMemberNotFound)
	}
	memberID := int64(*dto.MemberID)
	if err := s.ensureMember(ctx, memberID); err != nil {
		return err
	}
	var existing []model.MedicalBodyGoal
	if err := s.db.WithContext(ctx).Where("member_id = ?", memberID).Limit(1).Find(&existing).Error; err != nil {
		return err
	}
	if len(existing) == 0 {
		row := model.MedicalBodyGoal{
			MemberID:       memberID,
			HeightCM:       toNullDec(dto.HeightCM),
			StartWeightKG:  toNullDec(dto.StartWeightKG),
			TargetWeightKG: toNullDec(dto.TargetWeightKG),
			TargetDate:     rawDatePtr(dto.TargetDate),
			Remark:         trimToNull(dto.Remark),
		}
		return s.db.WithContext(ctx).Create(&row).Error
	}
	return s.db.WithContext(ctx).Model(&model.MedicalBodyGoal{}).Where("id = ?", existing[0].ID).Updates(map[string]any{
		"height_cm":        toNullDec(dto.HeightCM),
		"start_weight_kg":  toNullDec(dto.StartWeightKG),
		"target_weight_kg": toNullDec(dto.TargetWeightKG),
		"target_date":      rawDatePtr(dto.TargetDate),
		"remark":           trimToNull(dto.Remark),
	}).Error
}

func (s *BodyService) CreateLog(ctx context.Context, dto BodyLogCreateDTO) (int64, error) {
	if dto.MemberID == nil || *dto.MemberID <= 0 {
		return 0, appErrors.New(appErrors.MedicalMemberNotFound)
	}
	memberID := int64(*dto.MemberID)
	if err := s.ensureMember(ctx, memberID); err != nil {
		return 0, err
	}
	if dto.WeightKG == nil || dto.WeightKG.LessThanOrEqual(decimal.Zero) {
		return 0, appErrors.New(appErrors.MedicalAmountInvalid)
	}

	var goalRows []model.MedicalBodyGoal
	if err := s.db.WithContext(ctx).Where("member_id = ?", memberID).Limit(1).Find(&goalRows).Error; err != nil {
		return 0, err
	}
	var heightCM *decimal.Decimal
	if len(goalRows) > 0 && goalRows[0].HeightCM.Valid {
		v := goalRows[0].HeightCM.Decimal
		heightCM = &v
	}

	row := model.MedicalBodyLog{
		MemberID:   memberID,
		RecordDate: dto.RecordDate.Time,
		WeightKG:   *dto.WeightKG,
		BodyFatPct: toNullDec(dto.BodyFatPct),
		WaistCM:    toNullDec(dto.WaistCM),
		BMI:        calcBMI(*dto.WeightKG, heightCM),
		Remark:     trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *BodyService) DeleteLog(ctx context.Context, id int64) error {
	var rows []model.MedicalBodyLog
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.MedicalBodyLogNotFound)
	}
	return s.db.WithContext(ctx).Model(&model.MedicalBodyLog{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *BodyService) ensureMember(ctx context.Context, memberID int64) error {
	var cnt int64
	if err := s.db.WithContext(ctx).Model(&model.MedicalMember{}).Where("id = ?", memberID).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt == 0 {
		return appErrors.New(appErrors.MedicalMemberNotFound)
	}
	return nil
}

func toNullDec(v *decimal.Decimal) decimal.NullDecimal {
	if v == nil || v.LessThanOrEqual(decimal.Zero) {
		return decimal.NullDecimal{}
	}
	return decimal.NullDecimal{Decimal: *v, Valid: true}
}

func calcBMI(weightKG decimal.Decimal, heightCM *decimal.Decimal) decimal.NullDecimal {
	if heightCM == nil || heightCM.LessThanOrEqual(decimal.Zero) || weightKG.LessThanOrEqual(decimal.Zero) {
		return decimal.NullDecimal{}
	}
	heightM := heightCM.Div(decimal.NewFromInt(100))
	bmi := weightKG.Div(heightM.Mul(heightM)).Round(1)
	return decimal.NullDecimal{Decimal: bmi, Valid: true}
}

func bmiLabel(bmi decimal.Decimal) string {
	switch {
	case bmi.LessThan(decimal.NewFromFloat(18.5)):
		return "偏瘦"
	case bmi.LessThan(decimal.NewFromFloat(24.0)):
		return "正常"
	case bmi.LessThan(decimal.NewFromFloat(28.0)):
		return "超重"
	default:
		return "肥胖"
	}
}
