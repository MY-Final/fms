package system

import (
	"bytes"
	"context"
	"testing"

	cauth "fms-go/internal/common/auth"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackupSecurityAndEnvelope(t *testing.T) {
	// sysUserSafeCols 绝不包含敏感字段
	for _, forbidden := range []string{"password", "pwd_update_time", "last_login_ip", "is_platform_admin"} {
		assert.NotContains(t, sysUserSafeCols, forbidden)
	}

	// backupTenantTables 绝不包含全局配置、日志或内部会话表
	for _, excluded := range []string{
		"sys_mail_config", "sys_notification_config", "sys_notification_rule",
		"relay_sync_config", "sys_operation_log", "sys_login_log",
		"sys_tenant_invite", "sys_permission", "asset_upload_session",
	} {
		assert.NotContains(t, backupTenantTables, excluded)
	}
	assert.Contains(t, backupTenantTables, "sys_custom_reminder")

	// 无租户拒绝
	svc := NewBackupService(nil)
	_, _, err := svc.ExportTenantBackup(context.Background(), nil)
	require.Error(t, err)
	_, _, err = svc.ExportTenantBackup(context.Background(), &cauth.Session{UserID: 1})
	require.Error(t, err)

	// ID 列序列化为字符串防精度丢失
	assert.Equal(t, "123456789012345678", normalizeSQLValue("id", int64(123456789012345678)))
	assert.Equal(t, "987654321", normalizeSQLValue("tenant_id", int64(987654321)))
	assert.Equal(t, int64(42), normalizeSQLValue("sort", int64(42)))

	var buf bytes.Buffer
	env := BackupEnvelope{
		Format:              "fms-backup",
		Version:             1,
		ExportedAt:          "2026-11-29T20:00:00+08:00",
		Tenant:              BackupTenantInfo{ID: "1", Name: "默认空间"},
		Counts:              map[string]int{"asset_item": 1},
		IncludesAttachments: false,
		Tables:              map[string][]map[string]any{"asset_item": {{"id": "100", "name": "手机"}}},
	}
	require.NoError(t, svc.WriteJSON(&buf, env))
	assert.Contains(t, buf.String(), `"format": "fms-backup"`)
	assert.Contains(t, buf.String(), `"includesAttachments": false`)
}
