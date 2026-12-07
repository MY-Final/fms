package db

import (
	"context"
	"reflect"
	"time"

	"fms-go/internal/common/actor"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/common/tenant"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// IgnoreTables 是无租户语义的表，与旧 application.yml 的 fms.tenant.ignore-tables 一致。
var IgnoreTables = map[string]bool{
	"sys_tenant":              true,
	"sys_user":                true,
	"sys_user_tenant":         true,
	"sys_user_tenant_role":    true,
	"sys_role":                true,
	"sys_role_permission":     true,
	"sys_permission":          true,
	"sys_login_log":           true,
	"sys_tenant_invite":       true,
	"sys_mail_config":         true,
	"sys_notification_config": true,
	"sys_notification_rule":   true,
}

// SoftDeleteTables 是带 deleted tinyint 的表。统一 scope 自动追加 deleted = 0。
var SoftDeleteTables = map[string]bool{
	"sys_tenant":               true,
	"sys_user":                 true,
	"sys_permission":           true,
	"sys_role":                 true,
	"sys_tenant_invite":        true,
	"asset_category":           true,
	"asset_location":           true,
	"asset_item":               true,
	"asset_attachment":         true,
	"asset_upload_session":     true,
	"subscription_item":        true,
	"subscription_payment":     true,
	"sys_dict_item":            true,
	"note_item":                true,
	"calendar_item":            true,
	"shopping_item":            true,
	"bill_item":                true,
	"relay_recharge":           true,
	"relay_customer":           true,
	"site_revenue":             true,
	"site_checkin_reward":      true,
	"site_checkin_detail":      true,
	"site_operating_cost":      true,
	"relay_platform_inventory": true,
	"relay_daily_snapshot":     true,
	"relay_sync_config":        true,
	"sys_mail_config":          true,
	"sys_notification_config":  true,
	"sys_notification_rule":    true,
	"sys_inbox_notification":   true,
	"sys_custom_reminder":      true,
	"medical_member":           true,
	"medical_visit":            true,
	"medical_expense":          true,
	"medical_body_goal":        true,
	"medical_body_log":         true,
}

// Open 打开 MySQL 连接并注册统一的多租户 / 逻辑删除 scope。
func Open(dsn string) (*gorm.DB, error) {
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true,
		NamingStrategy:         schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(40)
	sqlDB.SetMaxIdleConns(10)

	if err := registerScopes(gdb); err != nil {
		return nil, err
	}
	return gdb, nil
}

func registerScopes(gdb *gorm.DB) error {
	if err := gdb.Callback().Query().Before("gorm:query").Register("fms:tenant_scope", queryScope); err != nil {
		return err
	}
	if err := gdb.Callback().Create().Before("gorm:create").Register("fms:tenant_fill", createScope); err != nil {
		return err
	}
	if err := gdb.Callback().Update().Before("gorm:update").Register("fms:tenant_scope_update", updateScope); err != nil {
		return err
	}
	return gdb.Callback().Delete().Before("gorm:delete").Register("fms:tenant_scope_delete", deleteScope)
}

func tableOf(stmt *gorm.Statement) string {
	if stmt == nil || stmt.Schema == nil {
		return ""
	}
	return stmt.Schema.Table
}

func addDeletedScope(tx *gorm.DB, table string) {
	if SoftDeleteTables[table] && !tenant.IncludeDeleted(tx.Statement.Context) {
		tx.Clauses(clause.Where{Exprs: []clause.Expression{
			clause.Eq{Column: clause.Column{Name: "deleted"}, Value: 0},
		}})
	}
}

func queryScope(tx *gorm.DB) {
	stmt := tx.Statement
	table := tableOf(stmt)
	if table == "" {
		return
	}
	if tenant.Ignored(stmt.Context) {
		addDeletedScope(tx, table)
		return
	}
	if !IgnoreTables[table] {
		tid, ok := tenant.FromContext(stmt.Context)
		if !ok {
			stmt.AddError(appErrors.NewMsg(appErrors.TenantNotJoined, "缺少租户上下文，请先选择空间"))
			return
		}
		tx.Clauses(clause.Where{Exprs: []clause.Expression{
			clause.Eq{Column: clause.Column{Name: "tenant_id"}, Value: tid},
		}})
	}
	addDeletedScope(tx, table)
}

func createScope(tx *gorm.DB) {
	stmt := tx.Statement
	table := tableOf(stmt)
	if table == "" {
		return
	}
	if stmt.Schema.LookUpField("id") != nil {
		if field := stmt.Schema.LookUpField("id"); field != nil && stmt.ReflectValue.IsValid() &&
			stmt.ReflectValue.Kind() == reflect.Struct {
			if value := stmt.ReflectValue.FieldByIndex(field.StructField.Index); value.IsValid() &&
				value.Kind() == reflect.Int64 && value.Int() == 0 {
				stmt.SetColumn("id", id.Next())
			}
		}
	}
	now := time.Now()
	if stmt.Schema.LookUpField("create_time") != nil {
		stmt.SetColumn("create_time", now)
	}
	if stmt.Schema.LookUpField("update_time") != nil {
		stmt.SetColumn("update_time", now)
	}
	if userID := actor.UserID(stmt.Context); userID > 0 {
		if stmt.Schema.LookUpField("create_by") != nil {
			stmt.SetColumn("create_by", userID)
		}
		if stmt.Schema.LookUpField("update_by") != nil {
			stmt.SetColumn("update_by", userID)
		}
	}
	if IgnoreTables[table] || tenant.Ignored(stmt.Context) {
		return
	}
	if stmt.Schema.LookUpField("tenant_id") == nil {
		return
	}
	tid, ok := tenant.FromContext(stmt.Context)
	if !ok {
		stmt.AddError(appErrors.NewMsg(appErrors.TenantNotJoined, "缺少租户上下文，请先选择空间"))
		return
	}
	stmt.SetColumn("tenant_id", tid)
}

func updateScope(tx *gorm.DB) { applyWriteScope(tx) }
func deleteScope(tx *gorm.DB) { applyWriteScope(tx) }

func applyWriteScope(tx *gorm.DB) {
	stmt := tx.Statement
	table := tableOf(stmt)
	if table == "" {
		return
	}
	if stmt.Schema.LookUpField("update_time") != nil {
		stmt.SetColumn("update_time", time.Now())
	}
	if userID := actor.UserID(stmt.Context); userID > 0 && stmt.Schema.LookUpField("update_by") != nil {
		stmt.SetColumn("update_by", userID)
	}
	if !tenant.Ignored(stmt.Context) && !IgnoreTables[table] {
		tid, ok := tenant.FromContext(stmt.Context)
		if !ok {
			stmt.AddError(appErrors.NewMsg(appErrors.TenantNotJoined, "缺少租户上下文，请先选择空间"))
			return
		}
		tx.Clauses(clause.Where{Exprs: []clause.Expression{
			clause.Eq{Column: clause.Column{Name: "tenant_id"}, Value: tid},
		}})
	}
	addDeletedScope(tx, table)
}

var _ = context.Background
