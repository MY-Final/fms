package medical

import (
	"context"
	"net/url"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
	"fms-go/internal/model"
)

func (s *VisitService) Search(ctx context.Context, keyword string, limit int, session *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" || session == nil || session.TenantID == nil {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	q := s.db.WithContext(ctx).Model(&model.MedicalVisit{}).
		Where("tenant_id = ?", *session.TenantID)
	q, err := s.applyPrivacyFilter(ctx, q, session)
	if err != nil {
		return nil, err
	}

	type row struct {
		ID         int64
		MemberID   int64
		Hospital   string
		Department *string
		VisitDate  time.Time
	}
	var rows []row
	err = q.Select("id, member_id, hospital, department, visit_date").
		Where("(hospital LIKE ? ESCAPE '!' OR department LIKE ? ESCAPE '!' OR doctor LIKE ? ESCAPE '!' OR diagnosis LIKE ? ESCAPE '!')",
			like, like, like, like).
		Order("visit_date DESC, id DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	memberIDs := make([]int64, 0, len(rows))
	seen := map[int64]struct{}{}
	for _, r := range rows {
		if _, ok := seen[r.MemberID]; !ok && r.MemberID > 0 {
			seen[r.MemberID] = struct{}{}
			memberIDs = append(memberIDs, r.MemberID)
		}
	}
	memberNames := map[int64]string{}
	if len(memberIDs) > 0 {
		var members []model.MedicalMember
		if err := s.db.WithContext(ctx).Select("id, name").
			Where("tenant_id = ? AND id IN ?", *session.TenantID, memberIDs).
			Find(&members).Error; err == nil {
			for _, m := range members {
				memberNames[m.ID] = m.Name
			}
		}
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := make([]string, 0, 3)
		if name := memberNames[r.MemberID]; name != "" {
			parts = append(parts, name)
		}
		parts = append(parts, r.VisitDate.Format("2006-01-02"))
		if r.Department != nil && strings.TrimSpace(*r.Department) != "" {
			parts = append(parts, strings.TrimSpace(*r.Department))
		}
		out = append(out, search.Item{
			Module:      "medical",
			ModuleLabel: "就诊",
			ID:          api.ID(r.ID),
			Title:       r.Hospital,
			Subtitle:    strings.Join(parts, " · "),
			URL:         "/medical/visits?q=" + url.QueryEscape(r.Hospital),
		})
	}
	return out, nil
}
