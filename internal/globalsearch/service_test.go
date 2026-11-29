package globalsearch

import (
	"context"
	"errors"
	"testing"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGlobalSearchPermissionAndDegradation(t *testing.T) {
	tenantID := int64(1)
	session := &cauth.Session{UserID: 10, TenantID: &tenantID}

	svc := &Service{
		loadPerms: func(ctx context.Context, s *cauth.Session) (map[string]bool, error) {
			return map[string]bool{
				"asset:item:query":   true,
				"note:item:query":    true,
				"medical:visit:query": false,
			}, nil
		},
		providers: []ModuleProvider{
			{
				Module: "asset",
				Label:  "资产",
				Perm:   "asset:item:query",
				Search: func(ctx context.Context, keyword string, limit int, s *cauth.Session) ([]search.Item, error) {
					return []search.Item{{Module: "asset", ID: api.ID(1), Title: "iPhone 17"}}, nil
				},
			},
			{
				Module: "note",
				Label:  "笔记",
				Perm:   "note:item:query",
				Search: func(ctx context.Context, keyword string, limit int, s *cauth.Session) ([]search.Item, error) {
					return nil, errors.New("simulated db timeout")
				},
			},
			{
				Module: "medical",
				Label:  "就诊",
				Perm:   "medical:visit:query",
				Search: func(ctx context.Context, keyword string, limit int, s *cauth.Session) ([]search.Item, error) {
					t.Fatal("medical search should not be called without permission")
					return nil, nil
				},
			},
		},
	}

	// 空关键词直接返回空
	emptyRes, err := svc.Search(context.Background(), "   ", 5, session)
	require.NoError(t, err)
	assert.Equal(t, 0, emptyRes.Total)
	assert.Empty(t, emptyRes.Groups)

	// 无权限模块跳过，单模块失败降级不影响其他模块
	res, err := svc.Search(context.Background(), "iphone", 5, session)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Total)
	require.Len(t, res.Groups, 1)
	assert.Equal(t, "asset", res.Groups[0].Module)

	// 未选租户拒绝
	_, err = svc.Search(context.Background(), "iphone", 5, &cauth.Session{UserID: 10})
	require.Error(t, err)
}

func TestSearchHelpers(t *testing.T) {
	assert.Equal(t, 5, search.NormalizeLimit(0))
	assert.Equal(t, 10, search.NormalizeLimit(50))
	assert.Equal(t, "100!%!!!_abc", search.EscapeLike("100%!_abc"))
}
