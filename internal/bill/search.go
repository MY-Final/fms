package bill

import (
	"context"
	"net/url"
	"strings"

	"fms-go/internal/common/api"
	"fms-go/internal/common/search"
	"fms-go/internal/model"
)

func (s *Service) Search(ctx context.Context, keyword string, limit int) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID       int64
		Name     string
		Category string
		Status   string
	}
	var rows []row
	err := s.db.WithContext(ctx).Model(&model.BillItem{}).
		Select("id, name, category, status").
		Where("(name LIKE ? ESCAPE '!' OR remark LIKE ? ESCAPE '!')", like, like).
		Order("update_time DESC, id DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		out = append(out, search.Item{
			Module:      "bill",
			ModuleLabel: "账单",
			ID:          api.ID(r.ID),
			Title:       r.Name,
			Subtitle:    strings.TrimSpace(r.Category),
			URL:         "/bills?q=" + url.QueryEscape(r.Name),
		})
	}
	return out, nil
}
