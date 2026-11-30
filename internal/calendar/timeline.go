package calendar

import (
	"context"
	"sort"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/timeline"

	"gorm.io/gorm"
)

// maxTimelineSpanDays 单次查询允许的最大跨度，避免把整张表拉进内存。
const maxTimelineSpanDays = 366

// maxTimelineEvents 聚合结果上限，超出按日期截断。
const maxTimelineEvents = 1000

type TimelineQueryDTO struct {
	StartDate *api.Date
	EndDate   *api.Date
}

type TimelineModuleVO struct {
	Module string `json:"module"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
}

type TimelineResult struct {
	StartDate string             `json:"startDate"`
	EndDate   string             `json:"endDate"`
	Items     []timeline.Event   `json:"items"`
	Modules   []TimelineModuleVO `json:"modules"`
}

type TimelineService struct {
	db        *gorm.DB
	providers []timeline.Provider
	loadPerms func(ctx context.Context, session *cauth.Session) (map[string]bool, error)
}

func NewTimelineService(db *gorm.DB, providers []timeline.Provider) *TimelineService {
	return &TimelineService{
		db:        db,
		providers: providers,
		loadPerms: func(ctx context.Context, session *cauth.Session) (map[string]bool, error) {
			return cauth.LoadPermissionSet(ctx, db, session)
		},
	}
}

// Range 聚合各模块在 [startDate, endDate] 内的业务事件。
// 没有对应模块查询权限的提供方会被跳过，避免越权看到数据。
func (s *TimelineService) Range(ctx context.Context, query TimelineQueryDTO,
	session *cauth.Session) (TimelineResult, error) {
	if session == nil || session.TenantID == nil {
		return TimelineResult{}, appErrors.New(appErrors.Unauthorized)
	}
	start, end, err := resolveTimelineRange(query)
	if err != nil {
		return TimelineResult{}, err
	}

	var perms map[string]bool
	if !session.PlatformAdmin {
		loaded, err := s.loadPerms(ctx, session)
		if err != nil {
			return TimelineResult{}, err
		}
		perms = loaded
	}

	today := timeline.Key(time.Now())
	items := make([]timeline.Event, 0)
	counts := make(map[string]int)
	labels := make(map[string]string)
	failed := 0
	eligible := 0

	for _, provider := range s.providers {
		if provider.Perm != "" && !session.PlatformAdmin && !perms[provider.Perm] {
			continue
		}
		eligible++
		rows, err := provider.Collect(ctx, start, end, session)
		if err != nil {
			failed++
			continue
		}
		if _, seen := labels[provider.Module]; !seen {
			labels[provider.Module] = provider.Label
		}
		for _, row := range rows {
			if row.Module == "" {
				row.Module = provider.Module
			}
			row.Past = row.Date < today
			items = append(items, row)
			counts[provider.Module]++
		}
	}
	if eligible > 0 && failed == eligible {
		return TimelineResult{}, appErrors.New(appErrors.SystemError)
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Date != items[j].Date {
			return items[i].Date < items[j].Date
		}
		left, right := items[i].Time, items[j].Time
		if (left == nil) != (right == nil) {
			return left == nil
		}
		if left != nil && right != nil && !left.Time.Equal(right.Time) {
			return left.Time.Before(right.Time)
		}
		if items[i].Module != items[j].Module {
			return items[i].Module < items[j].Module
		}
		return items[i].Title < items[j].Title
	})
	if len(items) > maxTimelineEvents {
		items = items[:maxTimelineEvents]
	}

	modules := make([]TimelineModuleVO, 0, len(counts))
	for module, count := range counts {
		if count <= 0 {
			continue
		}
		modules = append(modules, TimelineModuleVO{
			Module: module, Label: labels[module], Count: count,
		})
	}
	sort.SliceStable(modules, func(i, j int) bool {
		if modules[i].Count != modules[j].Count {
			return modules[i].Count > modules[j].Count
		}
		return modules[i].Module < modules[j].Module
	})

	return TimelineResult{
		StartDate: timeline.Key(start),
		EndDate:   timeline.Key(end.AddDate(0, 0, -1)),
		Items:     items,
		Modules:   modules,
	}, nil
}

// resolveTimelineRange 默认取本月。
// 只传 startDate 时，结束日期取 startDate 所在月的月底；两个都不传则取当前月。
func resolveTimelineRange(query TimelineQueryDTO) (time.Time, time.Time, error) {
	now := time.Now()
	start := timeline.DayStart(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()))
	end := start.AddDate(0, 1, 0)
	if query.StartDate != nil {
		start = timeline.DayStart(query.StartDate.Time)
		end = start.AddDate(0, 1, 0)
	}
	if query.EndDate != nil {
		end = timeline.DayStart(query.EndDate.Time).AddDate(0, 0, 1)
	}
	if !end.After(start) {
		return time.Time{}, time.Time{}, appErrors.NewMsg(appErrors.ParamError, "结束日期不能早于开始日期")
	}
	if int(end.Sub(start).Hours()/24) > maxTimelineSpanDays {
		return time.Time{}, time.Time{}, appErrors.NewMsg(appErrors.ParamError, "日期跨度不能超过一年")
	}
	return start, end, nil
}
