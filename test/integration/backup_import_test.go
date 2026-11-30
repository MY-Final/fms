//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/system"
)

// TestBackupImportIntoEmptyTenant 校验全量备份只能恢复到空空间，且租户与操作人被重写。
func TestBackupImportIntoEmptyTenant(t *testing.T) {
	requireDB(t)

	srcID := int64(9104)
	dstID := int64(9105)
	owner := int64(1)
	for _, id := range []int64{srcID, dstID} {
		require.NoError(t, testDB.WithContext(context.Background()).Create(&model.SysTenant{
			Base: model.Base{ID: id}, TenantCode: "it-bk-" + itoaTest(id), TenantName: "IT Backup",
			OwnerUserID: &owner, Status: 1,
		}).Error)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	srcCtx := tenant.WithTenant(ctx, srcID)

	category := model.AssetCategory{TenantID: srcID, Name: "备份分类"}
	require.NoError(t, testDB.WithContext(srcCtx).Create(&category).Error)
	item := model.AssetItem{Name: "备份资产", Kind: "DURABLE", Unit: "个",
		Quantity: decimal.NewFromInt(2), Status: "IN_USE", CategoryID: category.ID}
	require.NoError(t, testDB.WithContext(srcCtx).Create(&item).Error)
	require.NoError(t, testDB.WithContext(srcCtx).Create(&model.NoteItem{Title: "备份笔记"}).Error)
	require.NoError(t, testDB.WithContext(srcCtx).Create(&model.BillItem{
		Name: "备份账单", Category: "utilities", Cycle: "MONTHLY",
		NextDueDate: time.Now(), Status: "ACTIVE"}).Error)

	svc := system.NewBackupService(testDB)
	srcSession := &cauth.Session{UserID: owner, TenantID: &srcID}
	env, _, err := svc.ExportTenantBackup(srcCtx, srcSession)
	require.NoError(t, err)
	require.Greater(t, env.Counts["asset_item"], 0)

	// 源空间仍有数据：导入应被拒绝（空空间校验）
	_, err = svc.ImportTenantBackup(srcCtx, srcSession, env)
	require.Error(t, err)

	// 模拟灾难恢复：原空间业务数据已被删除，ID 释放
	ignore := tenant.WithIgnore(ctx)
	for _, table := range []string{"asset_item", "asset_category", "note_item", "bill_item"} {
		require.NoError(t, testDB.WithContext(ignore).Exec("DELETE FROM "+table+" WHERE tenant_id = ?", srcID).Error)
	}

	// 目标空间为空：导入成功
	dstSession := &cauth.Session{UserID: owner, TenantID: &dstID}
	result, err := svc.ImportTenantBackup(tenant.WithTenant(ctx, dstID), dstSession, env)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, result.Total, 4, "应导入分类/资产/笔记/账单")
	assert.Equal(t, 1, result.Tables["asset_item"])

	var items []model.AssetItem
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).Where("name = ?", "备份资产").Find(&items).Error)
	require.Len(t, items, 1)
	assert.Equal(t, dstID, items[0].TenantID, "tenant_id 应重写为目标空间")
	assert.Equal(t, item.ID, items[0].ID, "ID 应保留")
	assert.Equal(t, owner, items[0].CreateBy, "create_by 应重写为导入人")

	var categories []model.AssetCategory
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ?", dstID).Find(&categories).Error)
	require.Len(t, categories, 1)
	assert.Equal(t, category.ID, categories[0].ID, "跨表引用应仍指向同一条 ID")

	// 目标空间已有数据：再次导入应失败
	_, err = svc.ImportTenantBackup(tenant.WithTenant(ctx, dstID), dstSession, env)
	require.Error(t, err)

	// 源空间有数据：导入应被拒绝
	_, err = svc.ImportTenantBackup(srcCtx, srcSession, env)
	require.Error(t, err)

	// 非 FMS 备份：拒绝
	_, err = svc.ImportTenantBackup(tenant.WithTenant(ctx, dstID), dstSession, system.BackupEnvelope{Format: "other"})
	require.Error(t, err)
}

func itoaTest(v int64) string {
	if v == 0 {
		return "0"
	}
	digits := ""
	for v > 0 {
		digits = string(rune('0'+v%10)) + digits
		v /= 10
	}
	return digits
}
