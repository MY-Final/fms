package system

import (
	"context"
	"fmt"
	"strings"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"

	"gorm.io/gorm"
)

// backupImportTables 是恢复时会写入的业务表。
// 不含 sys_user / sys_role / sys_user_tenant* 等身份与成员数据，
// 也不含 sys_dict_item（新空间已内置字典，重复导入会产生重复项）。
var backupImportTables = []string{
	"asset_category",
	"asset_location",
	"asset_item",
	"asset_stock_log",
	"asset_attachment",
	"subscription_item",
	"subscription_payment",
	"note_item",
	"calendar_item",
	"shopping_item",
	"bill_item",
	"bill_payment",
	"relay_recharge",
	"site_revenue",
	"site_checkin_reward",
	"site_operating_cost",
	"relay_platform_inventory",
	"relay_customer",
	"medical_member",
	"medical_visit",
	"medical_expense",
	"medical_body_goal",
	"medical_body_log",
	"sys_custom_reminder",
}

const (
	backupInsertBatch = 200
	backupMaxFileSize = 64 << 20
)

// BackupImportResult 返回每张表实际导入的行数。
type BackupImportResult struct {
	Total  int            `json:"total"`
	Tables map[string]int `json:"tables"`
}

// ImportTenantBackup 把备份恢复到当前空间。
// 安全约束：只允许导入到没有任何业务数据的空间，保留原始 ID（因此同一份备份只能恢复一次）。
func (s *BackupService) ImportTenantBackup(ctx context.Context, session *cauth.Session,
	env BackupEnvelope) (BackupImportResult, error) {
	if session == nil || session.TenantID == nil || *session.TenantID <= 0 {
		return BackupImportResult{}, appErrors.New(appErrors.Unauthorized)
	}
	if strings.TrimSpace(env.Format) != "fms-backup" {
		return BackupImportResult{}, appErrors.NewMsg(appErrors.ParamError, "这不是 FMS 全量备份文件")
	}
	if env.Version != 1 {
		return BackupImportResult{}, appErrors.NewMsg(appErrors.ParamError,
			fmt.Sprintf("备份文件版本 %d 不受支持，当前仅支持版本 1", env.Version))
	}

	tenantID := *session.TenantID
	ignore := tenant.WithIgnore(ctx)
	for _, table := range backupImportTables {
		var count int64
		if err := s.db.WithContext(ignore).Table(table).
			Where("tenant_id = ?", tenantID).Count(&count).Error; err != nil {
			return BackupImportResult{}, err
		}
		if count > 0 {
			return BackupImportResult{}, appErrors.NewMsg(appErrors.ParamError,
				"当前空间已有业务数据，恢复只能导入到空空间；请新建空间后再导入")
		}
	}

	result := BackupImportResult{Tables: make(map[string]int, len(backupImportTables))}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, table := range backupImportTables {
			rows := env.Tables[table]
			if len(rows) == 0 {
				continue
			}
			cols, err := tableColumns(tx, table)
			if err != nil {
				return err
			}
			inserted, err := insertBackupRows(tx, table, cols, rows, tenantID, session.UserID)
			if err != nil {
				return fmt.Errorf("恢复 %s 失败: %w", table, err)
			}
			result.Tables[table] = inserted
			result.Total += inserted
		}
		return nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return BackupImportResult{}, appErrors.NewMsg(appErrors.ParamError,
				"恢复失败：ID 已被占用。同一份备份只能恢复一次，且要求原空间的数据已删除（这是灾难恢复，不是复制空间）")
		}
		return BackupImportResult{}, err
	}
	return result, nil
}

// tableColumns 以表结构为准过滤字段，避免备份里有历史版本残留的列。
func tableColumns(tx *gorm.DB, table string) ([]string, error) {
	rows, err := tx.Raw("SELECT * FROM " + table + " LIMIT 0").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return rows.Columns()
}

func insertBackupRows(tx *gorm.DB, table string, cols []string, rows []map[string]any,
	tenantID, userID int64) (int, error) {
	inserted := 0
	for start := 0; start < len(rows); start += backupInsertBatch {
		end := start + backupInsertBatch
		if end > len(rows) {
			end = len(rows)
		}
		placeholder := "(" + strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ") + ")"
		var sb strings.Builder
		sb.WriteString("INSERT INTO ")
		sb.WriteString(table)
		sb.WriteString(" (")
		sb.WriteString(strings.Join(cols, ", "))
		sb.WriteString(") VALUES ")
		args := make([]any, 0, (end-start)*len(cols))
		for i, row := range rows[start:end] {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(placeholder)
			for _, col := range cols {
				args = append(args, backupColumnValue(col, row[col], tenantID, userID))
			}
		}
		if err := tx.Exec(sb.String(), args...).Error; err != nil {
			return inserted, err
		}
		inserted += end - start
	}
	return inserted, nil
}

// backupColumnValue 把租户与操作人重写到当前空间/当前用户，其余字段原样写入。
func backupColumnValue(col string, value any, tenantID, userID int64) any {
	switch col {
	case "tenant_id":
		return tenantID
	case "create_by", "update_by":
		return userID
	default:
		return value
	}
}
