package calendar

import (
	"context"
	"net/url"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
)

var calendarTypeText = map[string]string{"EVENT": "日程", "TASK": "任务"}

var calendarStatusText = map[string]string{"OPEN": "待办", "DONE": "已完成", "CANCELLED": "已取消"}

// Search 日程/任务：匹配标题与描述。任务跳转到任务列表，日程跳转到日历。
func (s *Service) Search(ctx context.Context, keyword string, limit int,
	session *cauth.Session) ([]search.Item, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []search.Item{}, nil
	}
	limit = search.NormalizeLimit(limit)
	like := "%" + search.EscapeLike(kw) + "%"

	type row struct {
		ID        int64
		Title     string
		ItemType  string
		Status    string
		StartTime time.Time
	}
	var rows []row
	if err := s.scoped(ctx, session).
		Select("id, title, item_type, status, start_time").
		Where("(title LIKE ? ESCAPE '!' OR description LIKE ? ESCAPE '!')", like, like).
		Order("start_time DESC, id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]search.Item, 0, len(rows))
	for _, r := range rows {
		parts := []string{r.StartTime.Format(api.DateLayout)}
		if label, ok := calendarTypeText[r.ItemType]; ok {
			parts = append(parts, label)
		}
		if label, ok := calendarStatusText[r.Status]; ok {
			parts = append(parts, label)
		}
		link := "/calendar"
		if r.ItemType == "TASK" {
			link = "/tasks?q=" + url.QueryEscape(r.Title)
		}
		out = append(out, search.Item{
			Module: "calendar", ModuleLabel: "日程任务", ID: api.ID(r.ID),
			Title: r.Title, Subtitle: strings.Join(parts, " · "), URL: link,
		})
	}
	return out, nil
}
