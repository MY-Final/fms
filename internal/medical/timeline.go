package medical

import (
	"context"
	"strconv"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/timeline"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

// Timeline 汇总就诊与复诊两类日历事件，沿用就诊列表的隐私隔离规则。
func (s *VisitService) Timeline(ctx context.Context, start, end time.Time,
	session *cauth.Session) ([]timeline.Event, error) {
	q, err := s.applyPrivacyFilter(ctx, s.db.WithContext(ctx).Model(&model.MedicalVisit{}), session)
	if err != nil {
		return nil, err
	}
	var rows []model.MedicalVisit
	if err := q.
		Where("(visit_date >= ? AND visit_date < ?) OR (follow_up_date >= ? AND follow_up_date < ?)",
			start, end, start, end).
		Order("id DESC").Limit(300).Find(&rows).Error; err != nil {
		return nil, err
	}
	names := s.memberNames(ctx, rows)
	out := make([]timeline.Event, 0, len(rows)*2)
	for _, row := range rows {
		label := visitLabel(names[row.MemberID], row.Hospital, row.Department)
		if !row.VisitDate.Before(start) && row.VisitDate.Before(end) {
			link := "/medical/visits?date=" + timeline.Key(row.VisitDate)
			event := timeline.NewEvent(row.VisitDate, "MEDICAL", "MEDICAL_VISIT",
				"就诊："+label, row.ID, link)
			event = timeline.Money(event, row.TotalAmount, "CNY")
			out = append(out, timeline.Text(event, row.Diagnosis))
		}
		if row.FollowUpDate != nil && !row.FollowUpDate.Before(start) && row.FollowUpDate.Before(end) {
			followUp := *row.FollowUpDate
			link := "/medical/visits?date=" + timeline.Key(followUp)
			event := timeline.NewEvent(followUp, "MEDICAL", "MEDICAL_FOLLOW_UP",
				"复诊："+label, row.ID, link)
			out = append(out, timeline.Text(event, row.Diagnosis))
		}
	}
	return out, nil
}

// Timeline 汇总体重/体脂记录与身材目标日两类日历事件。
func (s *BodyService) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var logs []model.MedicalBodyLog
	if err := s.db.WithContext(ctx).
		Where("record_date >= ? AND record_date < ?", start, end).
		Order("record_date DESC").Order("id DESC").Limit(300).Find(&logs).Error; err != nil {
		return nil, err
	}
	names := memberNamesByIDs(ctx, s.db, logMemberIDs(logs))
	out := make([]timeline.Event, 0, len(logs))
	for _, row := range logs {
		event := timeline.NewEvent(row.RecordDate, "MEDICAL", "MEDICAL_BODY",
			"体重记录："+names[row.MemberID], row.ID, "/medical/body")
		out = append(out, timeline.Text(event, api.StrPtr(row.WeightKG.String()+" kg")))
	}

	var goals []model.MedicalBodyGoal
	if err := s.db.WithContext(ctx).
		Where("target_date >= ? AND target_date < ?", start, end).
		Order("target_date ASC").Limit(100).Find(&goals).Error; err != nil {
		return nil, err
	}
	goalNames := memberNamesByIDs(ctx, s.db, goalMemberIDs(goals))
	for _, row := range goals {
		if row.TargetDate == nil {
			continue
		}
		target := *row.TargetDate
		event := timeline.NewEvent(target, "MEDICAL", "MEDICAL_BODY_GOAL",
			"身材目标："+goalNames[row.MemberID], row.ID, "/medical/body")
		if row.TargetWeightKG.Valid {
			event = timeline.Text(event, api.StrPtr("目标 "+row.TargetWeightKG.Decimal.String()+" kg"))
		}
		out = append(out, event)
	}
	return out, nil
}

// Timeline 汇总家庭成员生日，生日按每年重复出现在日历上。
func (s *MemberService) Timeline(ctx context.Context, start, end time.Time,
	_ *cauth.Session) ([]timeline.Event, error) {
	var members []model.MedicalMember
	if err := s.db.WithContext(ctx).
		Where("birth_date IS NOT NULL").
		Order("id ASC").Limit(300).Find(&members).Error; err != nil {
		return nil, err
	}
	out := make([]timeline.Event, 0, len(members))
	for _, member := range members {
		if member.BirthDate == nil {
			continue
		}
		birth := *member.BirthDate
		for year := start.Year() - 1; year <= end.Year()+1; year++ {
			day := time.Date(year, birth.Month(), birth.Day(), 0, 0, 0, 0, start.Location())
			// 2 月 29 日出生在非闰年没有对应日期，跳过。
			if day.Month() != birth.Month() || day.Day() != birth.Day() {
				continue
			}
			if day.Before(start) || !day.Before(end) {
				continue
			}
			age := year - birth.Year()
			link := "/medical/members"
			event := timeline.NewEvent(day, "MEDICAL", "MEDICAL_BIRTHDAY",
				"生日："+member.Name, member.ID, link)
			out = append(out, timeline.Text(event, api.StrPtr(strconv.Itoa(age)+" 岁")))
			break
		}
	}
	return out, nil
}

func visitLabel(memberName, hospital string, department *string) string {
	label := memberName
	if label == "" {
		label = hospital
	} else {
		label = label + " · " + hospital
	}
	if department != nil && *department != "" {
		label = label + "（" + *department + "）"
	}
	return label
}

func (s *VisitService) memberNames(ctx context.Context, rows []model.MedicalVisit) map[int64]string {
	ids := make([]int64, 0, len(rows))
	seen := make(map[int64]bool, len(rows))
	for _, row := range rows {
		if !seen[row.MemberID] {
			seen[row.MemberID] = true
			ids = append(ids, row.MemberID)
		}
	}
	return memberNamesByIDs(ctx, s.db, ids)
}

func memberNamesByIDs(ctx context.Context, db *gorm.DB, ids []int64) map[int64]string {
	names := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return names
	}
	var members []model.MedicalMember
	if err := db.WithContext(ctx).Where("id IN ?", ids).Find(&members).Error; err != nil {
		return names
	}
	for _, member := range members {
		names[member.ID] = member.Name
	}
	return names
}

func logMemberIDs(rows []model.MedicalBodyLog) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.MemberID)
	}
	return ids
}

func goalMemberIDs(rows []model.MedicalBodyGoal) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.MemberID)
	}
	return ids
}
