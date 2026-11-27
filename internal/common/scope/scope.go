package scope

import (
	"context"

	"fms-go/internal/common/tenant"

	"gorm.io/gorm"
)

// SelfOnly 与旧 DataScopeServiceImpl 完全一致：
// 平台超管 / 租户所有者 / 任一启用且 data_scope=ALL 的角色 → 全部数据；否则只看本人。
func SelfOnly(ctx context.Context, gdb *gorm.DB, tenantID, userID int64, platformAdmin bool) bool {
	if tenantID == 0 || userID == 0 || platformAdmin {
		return false
	}
	ignore := tenant.WithIgnore(ctx)
	var ownerID *int64
	if err := gdb.WithContext(ignore).Raw(
		`SELECT owner_user_id FROM sys_tenant WHERE id = ? AND deleted = 0 LIMIT 1`, tenantID).
		Scan(&ownerID).Error; err != nil {
		return true
	}
	if ownerID != nil && *ownerID == userID {
		return false
	}
	var count int64
	err := gdb.WithContext(ignore).Raw(`
		SELECT COUNT(*)
		FROM sys_user_tenant_role utr
		JOIN sys_role r ON r.id = utr.role_id AND r.deleted = 0 AND r.status = 1
		WHERE utr.tenant_id = ? AND utr.user_id = ? AND UPPER(r.data_scope) = 'ALL'`,
		tenantID, userID).Scan(&count).Error
	if err != nil {
		return true
	}
	return count == 0
}
