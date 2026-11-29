package asset

import (
	"context"
	"fmt"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
)

var assetStatusText = map[string]string{
	"IN_USE":    "在用",
	"IDLE":      "闲置",
	"LENT":      "借出",
	"REPAIRING": "维修中",
	"SOLD":      "已出售",
	"SCRAPPED":  "已报废",
	"LOST":      "已丢失",
	"DEPLETED":  "已耗尽",
}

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
		Brand  *string
		Model  *string
		Status string
	}
	var rows []row
	err := s.scoped(ctx, session).
		Select("id, name, brand, model, status").
		Where("(name LIKE ? ESCAPE '!' OR brand LIKE ? ESCAPE '!' OR model LIKE ? ESCAPE '!' OR spec LIKE ? ESCAPE '!' OR asset_code LIKE ? ESCAPE '!' OR sn LIKE ? ESCAPE '!' OR barcode LIKE ? ESCAPE '!' OR search_pinyin LIKE ? ESCAPE '!' OR search_initials LIKE ? ESCAPE '!')",
			like, like, like, like, like, like, like, like, like).
		Order("update_time DESC, id DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := make([]string, 0, 3)
		if r.Brand != nil && strings.TrimSpace(*r.Brand) != "" {
			parts = append(parts, strings.TrimSpace(*r.Brand))
		}
		if r.Model != nil && strings.TrimSpace(*r.Model) != "" {
			parts = append(parts, strings.TrimSpace(*r.Model))
		}
		if st, ok := assetStatusText[r.Status]; ok {
			parts = append(parts, st)
		} else if r.Status != "" {
			parts = append(parts, r.Status)
		}
		out = append(out, search.Item{
			Module:      "asset",
			ModuleLabel: "资产",
			ID:          api.ID(r.ID),
			Title:       r.Name,
			Subtitle:    strings.Join(parts, " · "),
			URL:         fmt.Sprintf("/assets?detail=%d", r.ID),
		})
	}
	return out, nil
}
