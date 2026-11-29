package note

import (
	"context"
	"net/url"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
)

func (s *Service) Search(ctx context.Context, keyword string, limit int, session *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID     int64
		Title  string
		Pinned int8
	}
	var rows []row
	err := s.scoped(ctx, session).
		Select("id, title, pinned").
		Where("(title LIKE ? ESCAPE '!' OR content LIKE ? ESCAPE '!')", like, like).
		Order("pinned DESC, update_time DESC, id DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		subtitle := ""
		if r.Pinned == 1 {
			subtitle = "已置顶"
		}
		out = append(out, search.Item{
			Module:      "note",
			ModuleLabel: "笔记",
			ID:          api.ID(r.ID),
			Title:       r.Title,
			Subtitle:    subtitle,
			URL:         "/notes?q=" + url.QueryEscape(r.Title),
		})
	}
	return out, nil
}
