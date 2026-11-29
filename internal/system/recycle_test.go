package system

import (
	"context"
	"errors"
	"testing"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecycleRegistryAndUnionSQL(t *testing.T) {
	assert.GreaterOrEqual(t, len(recycleTables), 20)
	for _, tbl := range recycleTables {
		assert.NotEmpty(t, tbl.Name)
		assert.NotEmpty(t, tbl.Label)
		assert.NotEmpty(t, tbl.TitleExpr)
		assert.NotEmpty(t, tbl.QueryPerm)
		assert.Greater(t, tbl.RestoreOrder, 0)
	}

	sqlStr, args := buildRecycleUnionSQL(recycleTables[:2], 42)
	assert.Len(t, args, 2)
	assert.Equal(t, int64(42), args[0])
	assert.Equal(t, int64(42), args[1])
	assert.Contains(t, sqlStr, "WHERE tenant_id = ? AND deleted = 1")
	assert.Contains(t, sqlStr, "UNION ALL")
}

func TestEscapeLikeAndDuplicateKeyError(t *testing.T) {
	assert.Equal(t, "100!%!!!_test", escapeLike("100%!_test"))

	assert.False(t, isDuplicateKeyError(nil))
	assert.False(t, isDuplicateKeyError(errors.New("record not found")))
	assert.True(t, isDuplicateKeyError(&mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry"}))
	assert.True(t, isDuplicateKeyError(errors.New("Error 1062 (23000): Duplicate entry 'x'")))
}

func TestRecycleValidateAndSortRefs(t *testing.T) {
	svc := NewRecycleService(nil)
	tenantID := int64(1)
	adminSession := &cauth.Session{UserID: 1, TenantID: &tenantID, PlatformAdmin: true}

	// 未登录/无租户拒绝
	_, err := svc.validateAndSortRefs(context.Background(), []RecycleItemRef{{Module: "asset_item", ID: 1}}, nil)
	require.Error(t, err)
	_, err = svc.validateAndSortRefs(context.Background(), []RecycleItemRef{{Module: "asset_item", ID: 1}}, &cauth.Session{UserID: 1})
	require.Error(t, err)

	// 非法模块拒绝
	_, err = svc.validateAndSortRefs(context.Background(), []RecycleItemRef{{Module: "sys_user", ID: 1}}, adminSession)
	require.Error(t, err)

	// 批量恢复排序（父 -> 主 -> 子）与去重
	refs := []RecycleItemRef{
		{Module: "asset_attachment", ID: 300},
		{Module: "asset_item", ID: 200},
		{Module: "asset_category", ID: 100},
		{Module: "asset_category", ID: 100},
	}
	resolved, err := svc.validateAndSortRefs(context.Background(), refs, adminSession)
	require.NoError(t, err)
	require.Len(t, resolved, 3)
	assert.Equal(t, "asset_category", resolved[0].table.Name)
	assert.Equal(t, "asset_item", resolved[1].table.Name)
	assert.Equal(t, "asset_attachment", resolved[2].table.Name)

	// 非法日期范围拦截
	d1, _ := api.ParseDate("2026-11-29")
	d2, _ := api.ParseDate("2026-11-01")
	_, err = svc.Page(context.Background(), api.PageQuery{Current: 1, Size: 20}, RecycleQuery{
		FromDate: &api.Date{Time: d1},
		ToDate:   &api.Date{Time: d2},
	}, adminSession)
	require.Error(t, err)
}
