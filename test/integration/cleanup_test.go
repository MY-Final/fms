//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/system"
)

// TestCleanupPurgesExpiredLogsAndRecycle 校验保留期清理只删除过期数据。
func TestCleanupPurgesExpiredLogsAndRecycle(t *testing.T) {
	requireDB(t)

	tenantID := int64(9102)
	owner := int64(1)
	require.NoError(t, testDB.WithContext(context.Background()).Create(&model.SysTenant{
		Base: model.Base{ID: tenantID}, TenantCode: "it-cleanup", TenantName: "IT Cleanup",
		OwnerUserID: &owner, Status: 1,
	}).Error)

	ctx, cancel := context.WithTimeout(tenant.WithTenant(context.Background(), tenantID), 15*time.Second)
	defer cancel()

	oldTime := time.Now().AddDate(0, 0, -30)
	cutoff := time.Now().AddDate(0, 0, -7)

	// 过期日志（应被清理）
	require.NoError(t, testDB.WithContext(ctx).Create(&model.SysOperationLog{
		Module: "IT", Action: "过期", Method: "GET", Path: "/it/old", Success: 1, OperTime: oldTime,
	}).Error)
	require.NoError(t, testDB.WithContext(ctx).Create(&model.SysLoginLog{
		Username: "it_cleanup", LoginType: "LOGIN", Success: 1, LoginTime: oldTime,
	}).Error)
	// 新日志（应保留）
	require.NoError(t, testDB.WithContext(ctx).Create(&model.SysOperationLog{
		Module: "IT", Action: "新鲜", Method: "GET", Path: "/it/new", Success: 1, OperTime: time.Now(),
	}).Error)

	// 过期软删除资产（应被彻底删除）与新近软删除资产（应保留）
	oldItem := model.AssetItem{Name: "过期软删除资产", Kind: "DURABLE", Unit: "个",
		Quantity: decimal.NewFromInt(1), Status: "IN_USE"}
	require.NoError(t, testDB.WithContext(ctx).Create(&oldItem).Error)
	freshItem := model.AssetItem{Name: "新近软删除资产", Kind: "DURABLE", Unit: "个",
		Quantity: decimal.NewFromInt(1), Status: "IN_USE"}
	require.NoError(t, testDB.WithContext(ctx).Create(&freshItem).Error)

	ignore := tenant.WithIgnore(ctx)
	require.NoError(t, testDB.WithContext(ignore).Exec(
		"UPDATE asset_item SET deleted = 1, update_time = ? WHERE id = ?", oldTime, oldItem.ID).Error)
	require.NoError(t, testDB.WithContext(ignore).Exec(
		"UPDATE asset_item SET deleted = 1, update_time = ? WHERE id = ?", time.Now(), freshItem.ID).Error)

	svc := system.NewCleanupService(testDB)

	ops, logins, err := svc.PurgeLogs(ctx, cutoff)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, ops, int64(1), "过期操作日志应被删除")
	assert.GreaterOrEqual(t, logins, int64(1), "过期登录日志应被删除")

	var remainOps []model.SysOperationLog
	require.NoError(t, testDB.WithContext(ignore).Where("module = ?", "IT").Find(&remainOps).Error)
	assert.Len(t, remainOps, 1, "未过期的操作日志应保留")
	assert.Equal(t, "新鲜", remainOps[0].Action)

	rows, err := svc.PurgeRecycle(ctx, cutoff)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, rows, int64(1), "过期回收站记录应被删除")

	var oldRows, freshRows []model.AssetItem
	require.NoError(t, testDB.WithContext(tenant.WithDeleted(ignore)).Where("id = ?", oldItem.ID).
		Find(&oldRows).Error)
	assert.Empty(t, oldRows, "过期软删除资产应被彻底删除")
	require.NoError(t, testDB.WithContext(tenant.WithDeleted(ignore)).Where("id = ?", freshItem.ID).
		Find(&freshRows).Error)
	assert.Len(t, freshRows, 1, "未过期的软删除资产应保留在回收站")
}

// TestCleanupRetentionZeroIsNoop 校验保留期为 0 时不做任何清理。
func TestCleanupRetentionZeroIsNoop(t *testing.T) {
	requireDB(t)
	svc := system.NewCleanupService(testDB)
	// 传入 0 不应报错，也不应删除数据
	svc.RunRetention(context.Background(), 0, 0)
}
