package subscription

import (
	"context"
	"net/url"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
)

func (s *ItemService) Search(ctx context.Context, keyword string, limit int, session *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID     int64
		Name   string
		Vendor string
		Plan   *string
	}
	var rows []row
	err := s.scoped(ctx, session).
		Select("id, name, vendor, plan").
		Where("(name LIKE ? ESCAPE '!' OR vendor LIKE ? ESCAPE '!' OR plan LIKE ? ESCAPE '!' OR account_label LIKE ? ESCAPE '!' OR owner_name LIKE ? ESCAPE '!' OR tags LIKE ? ESCAPE '!')",
			like, like, like, like, like, like).
		Order("update_time DESC, id DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := make([]string, 0, 2)
		if strings.TrimSpace(r.Vendor) != "" {
			parts = append(parts, strings.TrimSpace(r.Vendor))
		}
		if r.Plan != nil && strings.TrimSpace(*r.Plan) != "" {
			parts = append(parts, strings.TrimSpace(*r.Plan))
		}
		out = append(out, search.Item{
			Module:      "subscription",
			ModuleLabel: "订阅",
			ID:          api.ID(r.ID),
			Title:       r.Name,
			Subtitle:    strings.Join(parts, " · "),
			URL:         "/subscriptions?q=" + url.QueryEscape(r.Name),
		})
	}
	return out, nil
}
