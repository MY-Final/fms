package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

const maxBackupRowsPerTable = 100000

var backupTenantTables = []string{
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
	"sys_dict_item",
	"sys_custom_reminder",
	"sys_user_tenant",
	"sys_user_tenant_role",
	"sys_role",
	"sys_role_permission",
}

// sysUserSafeCols 白名单导出，绝不包含 password / pwd_update_time / last_login_ip / is_platform_admin。
var sysUserSafeCols = []string{
	"id", "username", "nickname", "real_name", "phone", "email", "gender", "status", "avatar", "create_time",
}

type BackupTenantInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BackupEnvelope struct {
	Format              string                      `json:"format"`
	Version             int                         `json:"version"`
	ExportedAt          string                      `json:"exportedAt"`
	Tenant              BackupTenantInfo            `json:"tenant"`
	Counts              map[string]int              `json:"counts"`
	IncludesAttachments bool                        `json:"includesAttachments"`
	Tables              map[string][]map[string]any `json:"tables"`
}

type BackupService struct {
	db *gorm.DB
}

func NewBackupService(db *gorm.DB) *BackupService {
	return &BackupService{db: db}
}

func (s *BackupService) ExportTenantBackup(ctx context.Context, session *cauth.Session) (BackupEnvelope, string, error) {
	if session == nil || session.TenantID == nil || *session.TenantID <= 0 {
		return BackupEnvelope{}, "", appErrors.New(appErrors.Unauthorized)
	}
	tenantID := *session.TenantID

	var t model.SysTenant
	if err := s.db.WithContext(tenant.WithIgnore(tenant.WithDeleted(ctx))).
		Select("id, tenant_name").Where("id = ?", tenantID).Limit(1).Find(&t).Error; err != nil {
		return BackupEnvelope{}, "", err
	}
	tenantName := strings.TrimSpace(t.TenantName)
	if tenantName == "" {
		tenantName = fmt.Sprintf("tenant-%d", tenantID)
	}

	env := BackupEnvelope{
		Format:              "fms-backup",
		Version:             1,
		ExportedAt:          time.Now().Format(time.RFC3339),
		Tenant:              BackupTenantInfo{ID: strconv.FormatInt(tenantID, 10), Name: tenantName},
		Counts:              make(map[string]int, len(backupTenantTables)+1),
		IncludesAttachments: false,
		Tables:              make(map[string][]map[string]any, len(backupTenantTables)+1),
	}

	rawCtx := tenant.WithIgnore(tenant.WithDeleted(ctx))
	for _, tbl := range backupTenantTables {
		rows, err := s.queryTableRows(rawCtx, fmt.Sprintf("SELECT * FROM %s WHERE tenant_id = ? LIMIT ?", tbl), tenantID, maxBackupRowsPerTable+1)
		if err != nil {
			return BackupEnvelope{}, "", err
		}
		if len(rows) > maxBackupRowsPerTable {
			return BackupEnvelope{}, "", appErrors.NewMsg(appErrors.ParamError, fmt.Sprintf("表 %s 数据超过 100000 行上限", tbl))
		}
		env.Tables[tbl] = rows
		env.Counts[tbl] = len(rows)
	}

	userCols := make([]string, len(sysUserSafeCols))
	for i, c := range sysUserSafeCols {
		userCols[i] = "u." + c
	}
	userSQL := fmt.Sprintf(
		"SELECT %s FROM sys_user u JOIN sys_user_tenant ut ON ut.user_id = u.id WHERE ut.tenant_id = ? LIMIT ?",
		strings.Join(userCols, ", "),
	)
	userRows, err := s.queryTableRows(rawCtx, userSQL, tenantID, maxBackupRowsPerTable+1)
	if err != nil {
		return BackupEnvelope{}, "", err
	}
	if len(userRows) > maxBackupRowsPerTable {
		return BackupEnvelope{}, "", appErrors.NewMsg(appErrors.ParamError, "用户数据超过 100000 行上限")
	}
	env.Tables["sys_user"] = userRows
	env.Counts["sys_user"] = len(userRows)

	safeTenant := strings.NewReplacer("/", "-", "\\", "-", " ", "_", ":", "-").Replace(tenantName)
	filename := export.Filename("fms-backup-"+safeTenant, "json")
	return env, filename, nil
}

func (s *BackupService) WriteJSON(w io.Writer, env BackupEnvelope) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(env)
}

func (s *BackupService) queryTableRows(ctx context.Context, query string, args ...any) ([]map[string]any, error) {
	sqlRows, err := s.db.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer sqlRows.Close()

	cols, err := sqlRows.Columns()
	if err != nil {
		return nil, err
	}

	out := make([]map[string]any, 0)
	for sqlRows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := sqlRows.Scan(ptrs...); err != nil {
			return nil, err
		}
		item := make(map[string]any, len(cols))
		for i, col := range cols {
			item[col] = normalizeSQLValue(col, vals[i])
		}
		out = append(out, item)
	}
	return out, sqlRows.Err()
}

func normalizeSQLValue(col string, v any) any {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case []byte:
		return string(val)
	case int64:
		if isIDColumn(col) {
			return strconv.FormatInt(val, 10)
		}
		return val
	case uint64:
		if isIDColumn(col) {
			return strconv.FormatUint(val, 10)
		}
		return val
	case time.Time:
		return val.Format("2006-01-02 15:04:05")
	default:
		return val
	}
}

func isIDColumn(col string) bool {
	return col == "id" || strings.HasSuffix(col, "_id") || col == "create_by" || col == "update_by"
}
