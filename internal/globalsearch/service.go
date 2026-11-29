package globalsearch

import (
	"context"
	"log/slog"
	"strings"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/search"

	"gorm.io/gorm"
)

type SearchFunc func(ctx context.Context, keyword string, limit int, session *cauth.Session) ([]search.Item, error)

type ModuleProvider struct {
	Module string
	Label  string
	Perm   string
	Search SearchFunc
}

type Group struct {
	Module string        `json:"module"`
	Label  string        `json:"label"`
	Items  []search.Item `json:"items"`
}

type Result struct {
	Keyword string  `json:"keyword"`
	Total   int     `json:"total"`
	Groups  []Group `json:"groups"`
}

type Service struct {
	db        *gorm.DB
	providers []ModuleProvider
	loadPerms func(ctx context.Context, session *cauth.Session) (map[string]bool, error)
}

func NewService(db *gorm.DB, providers []ModuleProvider) *Service {
	return &Service{
		db:        db,
		providers: providers,
		loadPerms: func(ctx context.Context, session *cauth.Session) (map[string]bool, error) {
			return cauth.LoadPermissionSet(ctx, db, session)
		},
	}
}

func (s *Service) Search(ctx context.Context, keyword string, limit int, session *cauth.Session) (Result, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return Result{Keyword: "", Total: 0, Groups: []Group{}}, nil
	}
	if session == nil || session.TenantID == nil || *session.TenantID <= 0 {
		return Result{}, appErrors.New(appErrors.Unauthorized)
	}
	limit = search.NormalizeLimit(limit)

	var perms map[string]bool
	if !session.PlatformAdmin {
		loaded, err := s.loadPerms(ctx, session)
		if err != nil {
			return Result{}, err
		}
		perms = loaded
	}

	groups := make([]Group, 0, len(s.providers))
	total := 0
	eligibleCount := 0
	failedCount := 0

	for _, p := range s.providers {
		if !session.PlatformAdmin && p.Perm != "" && !perms[p.Perm] {
			continue
		}
		eligibleCount++
		items, err := p.Search(ctx, kw, limit, session)
		if err != nil {
			failedCount++
			slog.Warn("全局搜索模块查询失败", "module", p.Module, "error", err.Error())
			continue
		}
		if len(items) == 0 {
			continue
		}
		groups = append(groups, Group{
			Module: p.Module,
			Label:  p.Label,
			Items:  items,
		})
		total += len(items)
	}

	if eligibleCount > 0 && failedCount == eligibleCount {
		return Result{}, appErrors.New(appErrors.SystemError)
	}

	return Result{
		Keyword: kw,
		Total:   total,
		Groups:  groups,
	}, nil
}
