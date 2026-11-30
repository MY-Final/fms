package system

import (
	"context"
	"strconv"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"
)

var operationLogExportHeaders = []string{
	"操作时间", "操作人", "模块", "动作", "方法", "路径", "结果", "耗时(ms)", "IP", "请求摘要", "错误信息",
}

var loginLogExportHeaders = []string{
	"登录时间", "账号", "类型", "结果", "消息", "IP", "归属地", "User-Agent",
}

// ExportOperations 导出操作日志，筛选条件与列表页一致。
func (s *AuditService) ExportOperations(ctx context.Context, query OperationLogQueryDTO,
	session *cauth.Session) ([]string, [][]string, error) {
	q := s.operationsQuery(ctx, query, session)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError,
			"导出记录超过 "+strconv.Itoa(export.MaxExportRows)+" 行，请缩小筛选范围")
	}
	var rows []model.SysOperationLog
	if err := q.Order("oper_time DESC").Order("id DESC").
		Limit(export.MaxExportRows).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	out := make([][]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, []string{
			row.OperTime.Format("2006-01-02 15:04:05"),
			derefString(row.Username),
			row.Module,
			row.Action,
			row.Method,
			row.Path,
			successText(row.Success),
			strconv.Itoa(row.DurationMS),
			derefString(row.IP),
			derefString(row.RequestSummary),
			derefString(row.ErrorMessage),
		})
	}
	return operationLogExportHeaders, out, nil
}

// ExportLogins 导出登录日志，筛选条件与列表页一致。
func (s *AuditService) ExportLogins(ctx context.Context, query LoginLogQueryDTO,
	session *cauth.Session) ([]string, [][]string, error) {
	q, err := s.loginsQuery(ctx, query, session)
	if err != nil {
		return nil, nil, err
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError,
			"导出记录超过 "+strconv.Itoa(export.MaxExportRows)+" 行，请缩小筛选范围")
	}
	var rows []model.SysLoginLog
	if err := q.Order("login_time DESC").Order("id DESC").
		Limit(export.MaxExportRows).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	out := make([][]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, []string{
			row.LoginTime.Format("2006-01-02 15:04:05"),
			row.Username,
			row.LoginType,
			successText(row.Success),
			derefString(row.Message),
			derefString(row.IP),
			derefString(row.IPLocation),
			derefString(row.UserAgent),
		})
	}
	return loginLogExportHeaders, out, nil
}

func successText(value int8) string {
	if value == 1 {
		return "成功"
	}
	return "失败"
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
