//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/scope"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
)

func TestTenantScopeInjectsAndIsolates(t *testing.T) {
	requireDB(t)
	owner := int64(1)
	tenantA := model.SysTenant{Base: model.Base{ID: 9001}, TenantCode: "it-a", TenantName: "IT A",
		OwnerUserID: &owner, Status: 1}
	tenantB := model.SysTenant{Base: model.Base{ID: 9002}, TenantCode: "it-b", TenantName: "IT B",
		OwnerUserID: &owner, Status: 1}
	require.NoError(t, testDB.WithContext(context.Background()).Create(&tenantA).Error)
	require.NoError(t, testDB.WithContext(context.Background()).Create(&tenantB).Error)

	ctxA := tenant.WithTenant(context.Background(), tenantA.ID)
	item := model.AssetItem{
		Name: "隔离测试资产", Kind: "CONSUMABLE", Unit: "个",
		Quantity: decimal.NewFromInt(1), Status: "IN_USE",
	}
	require.NoError(t, testDB.WithContext(ctxA).Create(&item).Error)
	assert.Equal(t, tenantA.ID, item.TenantID)
	assert.NotZero(t, item.ID)

	var found []model.AssetItem
	require.NoError(t, testDB.WithContext(ctxA).Where("id = ?", item.ID).Find(&found).Error)
	assert.Len(t, found, 1)

	ctxB := tenant.WithTenant(context.Background(), tenantB.ID)
	found = nil
	require.NoError(t, testDB.WithContext(ctxB).Where("id = ?", item.ID).Find(&found).Error)
	assert.Empty(t, found)

	var missingTenantErr error
	found = nil
	missingTenantErr = testDB.WithContext(context.Background()).Where("id = ?", item.ID).Find(&found).Error
	var biz *appErrors.BizError
	require.True(t, errors.As(missingTenantErr, &biz))
	assert.Equal(t, appErrors.TenantNotJoined.Code, biz.Code)

	found = nil
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(context.Background())).
		Where("tenant_id IN ?", []int64{tenantA.ID, tenantB.ID}).Find(&found).Error)
	assert.Len(t, found, 1)
}

func TestSoftDeleteScope(t *testing.T) {
	requireDB(t)
	tenantID := int64(9001)
	ctx := tenant.WithTenant(context.Background(), tenantID)
	item := model.AssetItem{Name: "软删除资产", Kind: "DURABLE", Unit: "个",
		Quantity: decimal.NewFromInt(1), Status: "IN_USE"}
	require.NoError(t, testDB.WithContext(ctx).Create(&item).Error)

	require.NoError(t, testDB.WithContext(ctx).Model(&model.AssetItem{}).Where("id = ?", item.ID).
		Update("deleted", 1).Error)

	var rows []model.AssetItem
	require.NoError(t, testDB.WithContext(ctx).Where("id = ?", item.ID).Find(&rows).Error)
	assert.Empty(t, rows)

	rows = nil
	require.NoError(t, testDB.WithContext(tenant.WithDeleted(tenant.WithIgnore(context.Background()))).
		Where("id = ?", item.ID).Find(&rows).Error)
	assert.Len(t, rows, 1)
	assert.Equal(t, int8(1), rows[0].Deleted)
}

func TestPermissionAndDataScopeMatrix(t *testing.T) {
	requireDB(t)
	ctx := context.Background()

	viewer := model.SysUser{Username: "it_viewer", Password: "x", Nickname: "Viewer", Status: 1}
	require.NoError(t, testDB.WithContext(ctx).Create(&viewer).Error)
	membership := model.SysUserTenant{TenantID: 1, UserID: viewer.ID, Status: 1, JoinTime: time.Now()}
	require.NoError(t, testDB.WithContext(ctx).Create(&membership).Error)
	relation := model.SysUserTenantRole{TenantID: 1, UserID: viewer.ID, RoleID: 4}
	require.NoError(t, testDB.WithContext(ctx).Create(&relation).Error)

	tenantID := int64(1)
	session := &cauth.Session{UserID: viewer.ID, TenantID: &tenantID}
	perms, err := cauth.LoadPermissionSet(ctx, testDB, session)
	require.NoError(t, err)
	assert.True(t, perms["asset:item:query"])
	assert.False(t, perms["asset:item:delete"])

	roles, err := cauth.LoadRoleCodes(ctx, testDB, viewer.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, []string{"VIEWER"}, roles)

	// 所有者看全部数据
	assert.False(t, scope.SelfOnly(ctx, testDB, tenantID, 1, false))

	// 自定义 SELF 角色只看本人数据
	selfRole := model.SysRole{TenantID: tenantID, RoleCode: "IT_SELF", RoleName: "IT SELF",
		DataScope: "SELF", IsSystem: 0, Status: 1, Sort: 999}
	require.NoError(t, testDB.WithContext(ctx).Create(&selfRole).Error)
	selfUser := model.SysUser{Username: "it_self", Password: "x", Nickname: "Self", Status: 1}
	require.NoError(t, testDB.WithContext(ctx).Create(&selfUser).Error)
	require.NoError(t, testDB.WithContext(ctx).Create(&model.SysUserTenant{
		TenantID: 1, UserID: selfUser.ID, Status: 1, JoinTime: time.Now()}).Error)
	require.NoError(t, testDB.WithContext(ctx).Create(&model.SysUserTenantRole{
		TenantID: 1, UserID: selfUser.ID, RoleID: selfRole.ID}).Error)
	assert.True(t, scope.SelfOnly(ctx, testDB, tenantID, selfUser.ID, false))
}
