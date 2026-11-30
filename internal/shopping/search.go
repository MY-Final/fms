package shopping

import (
	"context"
	"net/url"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
)

var shoppingStatusText = map[string]string{"TODO": "待买", "DONE": "已买"}

// Search 购物清单：匹配名称与备注，与列表页的 keyword 过滤保持一致。
func (s *Service) Search(ctx context.Context, keyword string, limit int,
	_ *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID       int64
		Name     string
		Quantity decimal.Decimal
		Unit     string
		Status   string
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&model.ShoppingItem{}).
		Select("id, name, quantity, unit, status").
		Where("(name LIKE ? ESCAPE '!' OR remark LIKE ? ESCAPE '!')", like, like).
		Order("create_time DESC, id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := make([]string, 0, 3)
		if label, ok := shoppingStatusText[r.Status]; ok {
			parts = append(parts, label)
		} else if r.Status != "" {
			parts = append(parts, r.Status)
		}
		quantity := r.Quantity.String()
		if r.Unit != "" {
			quantity += " " + r.Unit
		}
		parts = append(parts, quantity)
		out = append(out, search.Item{
			Module: "shopping", ModuleLabel: "购物清单", ID: api.ID(r.ID),
			Title: r.Name, Subtitle: strings.Join(parts, " · "),
			URL: "/shopping?q=" + url.QueryEscape(r.Name),
		})
	}
	return out, nil
}
