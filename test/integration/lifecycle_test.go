//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	tenantSvc "fms-go/internal/tenant"
)

// TestTransferOwnerAndLeave 覆盖空间所有权转让与成员退出。
func TestTransferOwnerAndLeave(t *testing.T) {
	requireDB(t)

	tenantID := int64(9103)
	ownerID := int64(1001)
	otherID := int64(1002)

	ctx, cancel := context.WithTimeout(tenant.WithTenant(context.Background(), tenantID), 15*time.Second)
	defer cancel()

	require.NoError(t, testDB.WithContext(context.Background()).Create(&model.SysTenant{
		Base: model.Base{ID: tenantID}, TenantCode: "it-lifecycle", TenantName: "IT Lifecycle",
		OwnerUserID: &ownerID, Status: 1,
	}).Error)

	ownerRole := model.SysRole{TenantID: tenantID, RoleCode: "OWNER", RoleName: "所有者",
		DataScope: "ALL", IsSystem: 1, Status: 1, Sort: 1}
	adminRole := model.SysRole{TenantID: tenantID, RoleCode: "ADMIN", RoleName: "管理员",
		DataScope: "ALL", IsSystem: 1, Status: 1, Sort: 2}
	require.NoError(t, testDB.WithContext(ctx).Create(&ownerRole).Error)
	require.NoError(t, testDB.WithContext(ctx).Create(&adminRole).Error)

	for _, userID := range []int64{ownerID, otherID} {
		require.NoError(t, testDB.WithContext(ctx).Create(&model.SysUserTenant{
			TenantID: tenantID, UserID: userID, Status: 1, JoinTime: time.Now()}).Error)
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&model.SysUserTenantRole{
		TenantID: tenantID, UserID: ownerID, RoleID: ownerRole.ID}).Error)

	svc := tenantSvc.NewLifecycleService(testDB)

	// 非成员 / 自己 都不能转让
	require.Error(t, svc.TransferOwner(ctx, tenantID, ownerID, ownerID))
	err := svc.TransferOwner(ctx, tenantID, ownerID, 999999)
	require.Error(t, err)
	var biz *appErrors.BizError
	require.True(t, errors.As(err, &biz))
	assert.Equal(t, appErrors.MemberNotFound.Code, biz.Code)

	// 正常转让
	require.NoError(t, svc.TransferOwner(ctx, tenantID, ownerID, otherID))

	var space model.SysTenant
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).Where("id = ?", tenantID).Find(&space).Error)
	require.NotNil(t, space.OwnerUserID)
	assert.Equal(t, otherID, *space.OwnerUserID)

	var targetRoles []model.SysUserTenantRole
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND user_id = ?", tenantID, otherID).Find(&targetRoles).Error)
	require.Len(t, targetRoles, 1)
	assert.Equal(t, ownerRole.ID, targetRoles[0].RoleID, "新所有者应拿到 OWNER 角色")

	var oldRoles []model.SysUserTenantRole
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND user_id = ?", tenantID, ownerID).Find(&oldRoles).Error)
	require.Len(t, oldRoles, 1)
	assert.Equal(t, adminRole.ID, oldRoles[0].RoleID, "原所有者应降级为 ADMIN")

	// 转让后原所有者可以退出
	require.NoError(t, svc.Leave(ctx, tenantID, ownerID))
	var membership []model.SysUserTenant
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND user_id = ?", tenantID, ownerID).Find(&membership).Error)
	assert.Empty(t, membership)

	// 所有者不能直接退出
	err = svc.Leave(ctx, tenantID, otherID)
	require.Error(t, err)
	require.True(t, errors.As(err, &biz))
	assert.Equal(t, appErrors.OwnerProtected.Code, biz.Code)
}
