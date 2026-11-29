package system

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type InboxItemVO struct {
	ID         api.ID     `json:"id"`
	EventType  string     `json:"eventType"`
	EventLabel string     `json:"eventLabel"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	BizType    *string    `json:"bizType"`
	BizID      *api.ID    `json:"bizId"`
	Read       bool       `json:"read"`
	ReadAt     *api.Time  `json:"readAt"`
	CreateTime api.Time   `json:"createTime"`
}

type InboxQuery struct {
	Status    string
	Keyword   string
	EventType string
	FromDate  *api.Date
	ToDate    *api.Date
}

type InboxService struct {
	db *gorm.DB
}

func NewInboxService(db *gorm.DB) *InboxService {
	return &InboxService{db: db}
}

func (s *InboxService) CreateInboxForUsers(ctx context.Context, tenantID int64, userIDs []int64,
	event notify.Event, title, content string, bizType *string, bizID *int64) error {
	if tenantID <= 0 || len(userIDs) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(userIDs))
	unique := make([]int64, 0, len(userIDs))
	for _, uid := range userIDs {
		if uid <= 0 {
			continue
		}
		if _, ok := seen[uid]; ok {
			continue
		}
		seen[uid] = struct{}{}
		unique = append(unique, uid)
	}
	if len(unique) == 0 {
		return nil
	}
	safeTitle := truncateRunes(strings.TrimSpace(title), 200)
	safeContent := truncateRunes(strings.TrimSpace(content), 2000)
	rows := make([]model.SysInboxNotification, 0, len(unique))
	for _, uid := range unique {
		rows = append(rows, model.SysInboxNotification{
			TenantID:  tenantID,
			UserID:    uid,
			EventType: string(event),
			Title:     safeTitle,
			Content:   safeContent,
			BizType:   bizType,
			BizID:     bizID,
		})
	}
	return s.db.WithContext(tenant.WithTenant(ctx, tenantID)).Create(&rows).Error
}

func (s *InboxService) CreateInboxForTenant(ctx context.Context, tenantID int64,
	event notify.Event, title, content string, bizType *string, bizID *int64) error {
	if tenantID <= 0 {
		return nil
	}
	var userIDs []int64
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).
		Table("sys_user_tenant ut").
		Joins("JOIN sys_user u ON u.id = ut.user_id AND u.deleted = 0 AND u.status = 1").
		Where("ut.tenant_id = ? AND ut.status = 1", tenantID).
		Pluck("ut.user_id", &userIDs).Error; err != nil {
		return err
	}
	return s.CreateInboxForUsers(ctx, tenantID, userIDs, event, title, content, bizType, bizID)
}

func (s *InboxService) Page(ctx context.Context, page api.PageQuery, query InboxQuery,
	session *cauth.Session) (api.PageResult[InboxItemVO], error) {
	if session == nil || session.TenantID == nil {
		return api.PageResult[InboxItemVO]{}, appErrors.New(appErrors.Unauthorized)
	}
	q := s.db.WithContext(ctx).Model(&model.SysInboxNotification{}).
		Where("tenant_id = ? AND user_id = ?", *session.TenantID, session.UserID)

	switch strings.ToLower(strings.TrimSpace(query.Status)) {
	case "unread":
		q = q.Where("read_at IS NULL")
	case "read":
		q = q.Where("read_at IS NOT NULL")
	}
	if et := strings.ToUpper(strings.TrimSpace(query.EventType)); et != "" {
		q = q.Where("event_type = ?", et)
	}
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}
	if query.FromDate != nil {
		q = q.Where("create_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("create_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[InboxItemVO]{}, err
	}
	var rows []model.SysInboxNotification
	if total > 0 {
		if err := q.Order("create_time DESC, id DESC").
			Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
			return api.PageResult[InboxItemVO]{}, err
		}
	}
	items := make([]InboxItemVO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toInboxVO(row))
	}
	return api.NewPageResult(items, total, page.Current, page.Size), nil
}

func (s *InboxService) UnreadCount(ctx context.Context, session *cauth.Session) (int64, error) {
	if session == nil || session.TenantID == nil {
		return 0, appErrors.New(appErrors.Unauthorized)
	}
	var count int64
	err := s.db.WithContext(ctx).Model(&model.SysInboxNotification{}).
		Where("tenant_id = ? AND user_id = ? AND read_at IS NULL", *session.TenantID, session.UserID).
		Count(&count).Error
	return count, err
}

func (s *InboxService) MarkRead(ctx context.Context, id int64, session *cauth.Session) error {
	if session == nil || session.TenantID == nil {
		return appErrors.New(appErrors.Unauthorized)
	}
	var item model.SysInboxNotification
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_id = ? AND user_id = ?", id, *session.TenantID, session.UserID).
		Limit(1).Find(&item).Error; err != nil {
		return err
	}
	if item.ID == 0 {
		return appErrors.New(appErrors.InboxNotFound)
	}
	if item.ReadAt != nil {
		return nil
	}
	now := time.Now()
	return s.db.WithContext(ctx).Model(&model.SysInboxNotification{}).
		Where("id = ? AND tenant_id = ? AND user_id = ?", id, *session.TenantID, session.UserID).
		Update("read_at", now).Error
}

func (s *InboxService) MarkAllRead(ctx context.Context, session *cauth.Session) error {
	if session == nil || session.TenantID == nil {
		return appErrors.New(appErrors.Unauthorized)
	}
	now := time.Now()
	return s.db.WithContext(ctx).Model(&model.SysInboxNotification{}).
		Where("tenant_id = ? AND user_id = ? AND read_at IS NULL", *session.TenantID, session.UserID).
		Update("read_at", now).Error
}

func (s *InboxService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	if session == nil || session.TenantID == nil {
		return appErrors.New(appErrors.Unauthorized)
	}
	res := s.db.WithContext(ctx).Model(&model.SysInboxNotification{}).
		Where("id = ? AND tenant_id = ? AND user_id = ?", id, *session.TenantID, session.UserID).
		Update("deleted", 1)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return appErrors.New(appErrors.InboxNotFound)
	}
	return nil
}

func toInboxVO(row model.SysInboxNotification) InboxItemVO {
	var readAt *api.Time
	if row.ReadAt != nil {
		t := api.Time{Time: *row.ReadAt}
		readAt = &t
	}
	var bizID *api.ID
	if row.BizID != nil {
		v := api.ID(*row.BizID)
		bizID = &v
	}
	label := row.EventType
	if meta, ok := eventMetas[notify.Event(row.EventType)]; ok {
		label = meta.Label
	}
	return InboxItemVO{
		ID:         api.ID(row.ID),
		EventType:  row.EventType,
		EventLabel: label,
		Title:      row.Title,
		Content:    row.Content,
		BizType:    row.BizType,
		BizID:      bizID,
		Read:       row.ReadAt != nil,
		ReadAt:     readAt,
		CreateTime: api.Time{Time: row.CreateTime},
	}
}

func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "…"
}
