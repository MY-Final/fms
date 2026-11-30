package system

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/scope"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type OperationLogQueryDTO struct {
	Keyword  string    `json:"keyword"`
	Module   string    `json:"module"`
	Success  *int      `json:"success"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type LoginLogQueryDTO struct {
	Keyword  string    `json:"keyword"`
	Success  *int      `json:"success"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type OperationLogVO struct {
	ID             api.ID   `json:"id"`
	UserID         *api.ID  `json:"userId"`
	Username       *string  `json:"username"`
	Module         string   `json:"module"`
	Action         string   `json:"action"`
	Method         string   `json:"method"`
	Path           string   `json:"path"`
	IP             *string  `json:"ip"`
	UserAgent      *string  `json:"userAgent"`
	RequestSummary *string  `json:"requestSummary"`
	Success        int8     `json:"success"`
	ErrorMessage   *string  `json:"errorMessage"`
	DurationMS     int      `json:"durationMs"`
	OperTime       api.Time `json:"operTime"`
}

type LoginLogVO struct {
	ID         api.ID   `json:"id"`
	UserID     *api.ID  `json:"userId"`
	Username   string   `json:"username"`
	LoginType  string   `json:"loginType"`
	Success    int8     `json:"success"`
	Message    *string  `json:"message"`
	IP         *string  `json:"ip"`
	IPLocation *string  `json:"ipLocation"`
	UserAgent  *string  `json:"userAgent"`
	LoginTime  api.Time `json:"loginTime"`
}

type AuditService struct{ db *gorm.DB }

func NewAuditService(db *gorm.DB) *AuditService { return &AuditService{db: db} }

func (s *AuditService) Operations(ctx context.Context, page api.PageQuery, query OperationLogQueryDTO,
	session *cauth.Session) (api.PageResult[OperationLogVO], error) {
	q := s.operationsQuery(ctx, query, session)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[OperationLogVO]{}, err
	}
	var rows []model.SysOperationLog
	if err := q.Order("oper_time DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[OperationLogVO]{}, err
	}
	out := make([]OperationLogVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, OperationLogVO{
			ID: api.ID(row.ID), UserID: idPtr(row.UserID), Username: row.Username,
			Module: row.Module, Action: row.Action, Method: row.Method, Path: row.Path,
			IP: row.IP, UserAgent: row.UserAgent, RequestSummary: row.RequestSummary,
			Success: row.Success, ErrorMessage: row.ErrorMessage, DurationMS: row.DurationMS,
			OperTime: api.Time{Time: row.OperTime},
		})
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *AuditService) Logins(ctx context.Context, page api.PageQuery, query LoginLogQueryDTO,
	session *cauth.Session) (api.PageResult[LoginLogVO], error) {
	q, err := s.loginsQuery(ctx, query, session)
	if err != nil {
		return api.PageResult[LoginLogVO]{}, err
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[LoginLogVO]{}, err
	}
	var rows []model.SysLoginLog
	if err := q.Order("login_time DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[LoginLogVO]{}, err
	}
	out := make([]LoginLogVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, LoginLogVO{
			ID: api.ID(row.ID), UserID: idPtr(row.UserID), Username: row.Username,
			LoginType: row.LoginType, Success: row.Success, Message: row.Message, IP: row.IP,
			IPLocation: row.IPLocation, UserAgent: row.UserAgent, LoginTime: api.Time{Time: row.LoginTime},
		})
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *AuditService) selfOnly(ctx context.Context, tenantID, userID int64, platformAdmin bool) bool {
	return scope.SelfOnly(ctx, s.db, tenantID, userID, platformAdmin)
}

// operationsQuery 组装操作日志的筛选条件，列表与导出共用同一套规则。
func (s *AuditService) operationsQuery(ctx context.Context, query OperationLogQueryDTO,
	session *cauth.Session) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.SysOperationLog{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(username LIKE ? OR module LIKE ? OR action LIKE ? OR path LIKE ?)", like, like, like, like)
	}
	if module := strings.TrimSpace(query.Module); module != "" {
		q = q.Where("module = ?", module)
	}
	if query.Success != nil {
		q = q.Where("success = ?", *query.Success)
	}
	if session != nil && session.TenantID != nil &&
		s.selfOnly(ctx, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("user_id = ?", session.UserID)
	}
	if query.FromDate != nil {
		q = q.Where("oper_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("oper_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}
	return q
}

// loginsQuery 组装登录日志的筛选条件，列表与导出共用同一套规则。
func (s *AuditService) loginsQuery(ctx context.Context, query LoginLogQueryDTO,
	session *cauth.Session) (*gorm.DB, error) {
	tenantID := int64(0)
	if session != nil && session.TenantID != nil {
		tenantID = *session.TenantID
	}
	var memberIDs []int64
	if tenantID > 0 {
		if err := s.db.WithContext(tenant.WithIgnore(ctx)).Model(&model.SysUserTenant{}).
			Where("tenant_id = ?", tenantID).Pluck("user_id", &memberIDs).Error; err != nil {
			return nil, err
		}
	}
	q := s.db.WithContext(tenant.WithIgnore(ctx)).Model(&model.SysLoginLog{})
	if tenantID > 0 {
		if len(memberIDs) > 0 {
			q = q.Where("(tenant_id = ? OR (tenant_id IS NULL AND user_id IN ?))", tenantID, memberIDs)
		} else {
			q = q.Where("tenant_id = ?", tenantID)
		}
	}
	if session != nil && tenantID > 0 && s.selfOnly(ctx, tenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("user_id = ?", session.UserID)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(username LIKE ? OR ip LIKE ?)", like, like)
	}
	if query.Success != nil {
		q = q.Where("success = ?", *query.Success)
	}
	if query.FromDate != nil {
		q = q.Where("login_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("login_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}
	return q, nil
}

func idPtr(value *int64) *api.ID {
	if value == nil {
		return nil
	}
	id := api.ID(*value)
	return &id
}

var _ = time.Now
