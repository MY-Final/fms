package system

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

// CleanupService 按保留期清理日志与回收站数据。
// 保留期通过环境变量配置，0 表示不清理；实际调用由每日定时任务触发。
type CleanupService struct {
	db *gorm.DB
}

func NewCleanupService(db *gorm.DB) *CleanupService { return &CleanupService{db: db} }

// PurgeLogs 删除 before 之前的操作日志与登录日志，返回各自删除条数。
func (s *CleanupService) PurgeLogs(ctx context.Context, before time.Time) (int64, int64, error) {
	ops := s.db.WithContext(tenant.WithIgnore(ctx)).
		Where("oper_time < ?", before).Delete(&model.SysOperationLog{})
	if ops.Error != nil {
		return 0, 0, ops.Error
	}
	logins := s.db.WithContext(tenant.WithIgnore(ctx)).
		Where("login_time < ?", before).Delete(&model.SysLoginLog{})
	if logins.Error != nil {
		return ops.RowsAffected, 0, logins.Error
	}
	return ops.RowsAffected, logins.RowsAffected, nil
}

// RunRetention 按保留天数清理日志与回收站；传入 0 表示该类数据不清理。
func (s *CleanupService) RunRetention(ctx context.Context, logDays, recycleDays int) {
	now := time.Now()
	if logDays > 0 {
		before := now.AddDate(0, 0, -logDays)
		ops, logins, err := s.PurgeLogs(ctx, before)
		if err != nil {
			slog.Warn("清理过期日志失败", "error", err.Error())
		} else {
			slog.Info("已清理过期日志", "operationLogs", ops, "loginLogs", logins,
				"before", before.Format("2006-01-02"), "retentionDays", logDays)
		}
	}
	if recycleDays > 0 {
		before := now.AddDate(0, 0, -recycleDays)
		count, err := s.PurgeRecycle(ctx, before)
		if err != nil {
			slog.Warn("清理回收站失败", "error", err.Error())
		} else {
			slog.Info("已清理回收站", "rows", count,
				"before", before.Format("2006-01-02"), "retentionDays", recycleDays)
		}
	}
}

// PurgeRecycle 彻底删除 before 之前进入回收站（deleted = 1）的记录。
// 回收站以 update_time 作为删除时间，与列表页展示口径一致。
func (s *CleanupService) PurgeRecycle(ctx context.Context, before time.Time) (int64, error) {
	ignore := tenant.WithIgnore(ctx)
	var total int64
	for _, table := range recycleTables {
		result := s.db.WithContext(ignore).
			Exec(fmt.Sprintf("DELETE FROM %s WHERE deleted = 1 AND update_time < ?", table.Name), before)
		if result.Error != nil {
			return total, fmt.Errorf("清理 %s 失败: %w", table.Name, result.Error)
		}
		total += result.RowsAffected
	}
	return total, nil
}
