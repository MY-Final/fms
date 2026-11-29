package system

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const reminderFiredPrefix = "fms:reminder:fired:"

var shanghaiLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}()

type ReminderCreateDTO struct {
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	NextFireAt  *api.Time `json:"nextFireAt"`
	RepeatType  string    `json:"repeatType"`
	RepeatUntil *api.Date `json:"repeatUntil"`
	NotifyScope string    `json:"notifyScope"`
	Enabled     *bool     `json:"enabled"`
}

type ReminderUpdateDTO struct {
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	NextFireAt  *api.Time `json:"nextFireAt"`
	RepeatType  string    `json:"repeatType"`
	RepeatUntil *api.Date `json:"repeatUntil"`
	NotifyScope string    `json:"notifyScope"`
	Enabled     *bool     `json:"enabled"`
}

type ReminderToggleDTO struct {
	Enabled *bool `json:"enabled"`
}

type ReminderVO struct {
	ID            api.ID    `json:"id"`
	CreatorUserID api.ID    `json:"creatorUserId"`
	Title         string    `json:"title"`
	Content       string    `json:"content"`
	NextFireAt    api.Time  `json:"nextFireAt"`
	RepeatType    string    `json:"repeatType"`
	RepeatUntil   *api.Date `json:"repeatUntil"`
	NotifyScope   string    `json:"notifyScope"`
	Enabled       bool      `json:"enabled"`
	LastFiredAt   *api.Time `json:"lastFiredAt"`
	CreateTime    api.Time  `json:"createTime"`
	UpdateTime    api.Time  `json:"updateTime"`
}

type ReminderService struct {
	db       *gorm.DB
	rdb      *redis.Client
	inbox    *InboxService
	notifier *NotificationService
}

func NewReminderService(db *gorm.DB, rdb *redis.Client, inbox *InboxService, notifier *NotificationService) *ReminderService {
	return &ReminderService{db: db, rdb: rdb, inbox: inbox, notifier: notifier}
}

func (s *ReminderService) List(ctx context.Context, page api.PageQuery, keyword string,
	session *cauth.Session) (api.PageResult[ReminderVO], error) {
	if session == nil || session.TenantID == nil {
		return api.PageResult[ReminderVO]{}, appErrors.New(appErrors.Unauthorized)
	}
	q := s.db.WithContext(ctx).Model(&model.SysCustomReminder{}).
		Where("tenant_id = ?", *session.TenantID)

	if !s.isTenantAdmin(ctx, session) {
		q = q.Where("creator_user_id = ?", session.UserID)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[ReminderVO]{}, err
	}
	var rows []model.SysCustomReminder
	if total > 0 {
		if err := q.Order("enabled DESC, next_fire_at ASC, id DESC").
			Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
			return api.PageResult[ReminderVO]{}, err
		}
	}
	items := make([]ReminderVO, 0, len(rows))
	for _, row := range rows {
		items = append(items, toReminderVO(row))
	}
	return api.NewPageResult(items, total, page.Current, page.Size), nil
}

func (s *ReminderService) Create(ctx context.Context, dto ReminderCreateDTO, session *cauth.Session) (int64, error) {
	if session == nil || session.TenantID == nil {
		return 0, appErrors.New(appErrors.Unauthorized)
	}
	if dto.NextFireAt == nil || dto.NextFireAt.IsZero() {
		return 0, appErrors.NewMsg(appErrors.ParamError, "触发时间不能为空")
	}
	nextFire := dto.NextFireAt.In(shanghaiLoc)
	if !nextFire.After(time.Now().In(shanghaiLoc)) {
		return 0, appErrors.NewMsg(appErrors.ParamError, "触发时间必须大于当前时间")
	}
	repeatType, err := normalizeRepeatType(dto.RepeatType)
	if err != nil {
		return 0, err
	}
	scope := s.resolveNotifyScope(dto.NotifyScope, session)
	enabled := int8(1)
	if dto.Enabled != nil && !*dto.Enabled {
		enabled = 0
	}
	var repeatUntil *time.Time
	if dto.RepeatUntil != nil && !dto.RepeatUntil.IsZero() {
		t := dto.RepeatUntil.Time
		repeatUntil = &t
	}
	row := model.SysCustomReminder{
		TenantID:      *session.TenantID,
		CreatorUserID: session.UserID,
		Title:         strings.TrimSpace(dto.Title),
		Content:       strings.TrimSpace(dto.Content),
		NextFireAt:    nextFire,
		RepeatType:    repeatType,
		RepeatUntil:   repeatUntil,
		NotifyScope:   scope,
		Enabled:       enabled,
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *ReminderService) Update(ctx context.Context, id int64, dto ReminderUpdateDTO, session *cauth.Session) error {
	existing, err := s.requireOwned(ctx, id, session)
	if err != nil {
		return err
	}
	repeatType, err := normalizeRepeatType(dto.RepeatType)
	if err != nil {
		return err
	}
	nextFire := existing.NextFireAt
	if dto.NextFireAt != nil && !dto.NextFireAt.IsZero() {
		nextFire = dto.NextFireAt.In(shanghaiLoc)
	}
	enabled := existing.Enabled
	if dto.Enabled != nil {
		if *dto.Enabled {
			enabled = 1
		} else {
			enabled = 0
		}
	}
	if enabled == 1 && (dto.NextFireAt != nil && !dto.NextFireAt.IsZero()) && !nextFire.After(time.Now().In(shanghaiLoc)) {
		return appErrors.NewMsg(appErrors.ParamError, "触发时间必须大于当前时间")
	}
	var repeatUntil *time.Time
	if dto.RepeatUntil != nil && !dto.RepeatUntil.IsZero() {
		t := dto.RepeatUntil.Time
		repeatUntil = &t
	}
	scope := s.resolveNotifyScope(dto.NotifyScope, session)
	return s.db.WithContext(ctx).Model(&model.SysCustomReminder{}).
		Where("id = ? AND tenant_id = ?", id, *session.TenantID).
		Updates(map[string]any{
			"title":        strings.TrimSpace(dto.Title),
			"content":      strings.TrimSpace(dto.Content),
			"next_fire_at": nextFire,
			"repeat_type":  repeatType,
			"repeat_until": repeatUntil,
			"notify_scope": scope,
			"enabled":      enabled,
		}).Error
}

func (s *ReminderService) Toggle(ctx context.Context, id int64, dto ReminderToggleDTO, session *cauth.Session) error {
	existing, err := s.requireOwned(ctx, id, session)
	if err != nil {
		return err
	}
	nextEnabled := int8(1)
	if dto.Enabled != nil {
		if !*dto.Enabled {
			nextEnabled = 0
		}
	} else if existing.Enabled == 1 {
		nextEnabled = 0
	}
	return s.db.WithContext(ctx).Model(&model.SysCustomReminder{}).
		Where("id = ? AND tenant_id = ?", id, *session.TenantID).
		Update("enabled", nextEnabled).Error
}

func (s *ReminderService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	if _, err := s.requireOwned(ctx, id, session); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.SysCustomReminder{}).
		Where("id = ? AND tenant_id = ?", id, *session.TenantID).
		Update("deleted", 1).Error
}

func (s *ReminderService) DispatchDueReminders() {
	ctx := context.Background()
	now := time.Now().In(shanghaiLoc)
	var due []model.SysCustomReminder
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).
		Where("enabled = 1 AND next_fire_at <= ?", now).
		Order("next_fire_at ASC").
		Limit(200).
		Find(&due).Error; err != nil {
		slog.Warn("扫描到期自定义提醒失败", "error", err.Error())
		return
	}
	for _, r := range due {
		if !s.acquireReminderLock(ctx, r.ID, r.NextFireAt) {
			continue
		}
		s.fireSingleReminder(ctx, r, now)
	}
}

func (s *ReminderService) fireSingleReminder(ctx context.Context, r model.SysCustomReminder, now time.Time) {
	content := strings.TrimSpace(r.Content)
	if content == "" {
		content = r.Title
	}
	bizType := "REMINDER"
	bizID := r.ID
	if s.inbox != nil {
		var err error
		if r.NotifyScope == "TENANT" {
			err = s.inbox.CreateInboxForTenant(ctx, r.TenantID, notify.EventCustomReminder,
				r.Title, content, &bizType, &bizID)
		} else {
			err = s.inbox.CreateInboxForUsers(ctx, r.TenantID, []int64{r.CreatorUserID},
				notify.EventCustomReminder, r.Title, content, &bizType, &bizID)
		}
		if err != nil {
			slog.Warn("写入自定义提醒站内通知失败", "reminderId", r.ID, "error", err.Error())
		}
	}
	if s.notifier != nil {
		s.notifier.NotifyEvent(ctx, notify.EventCustomReminder, "FMS · "+r.Title, content)
	}

	nextFire, keepEnabled := computeNextReminderFire(r.NextFireAt, r.RepeatType, r.RepeatUntil, shanghaiLoc)
	enabledVal := int8(0)
	if keepEnabled {
		enabledVal = 1
	}
	updates := map[string]any{
		"last_fired_at": now,
		"enabled":       enabledVal,
	}
	if keepEnabled {
		updates["next_fire_at"] = nextFire
	}
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Model(&model.SysCustomReminder{}).
		Where("id = ?", r.ID).Updates(updates).Error; err != nil {
		slog.Warn("更新自定义提醒触发状态失败", "reminderId", r.ID, "error", err.Error())
	}
}

func (s *ReminderService) acquireReminderLock(ctx context.Context, id int64, fireAt time.Time) bool {
	if s.rdb == nil {
		return true
	}
	key := fmt.Sprintf("%s%d:%d", reminderFiredPrefix, id, fireAt.Unix())
	ok, err := s.rdb.SetNX(ctx, key, "1", 48*time.Hour).Result()
	return err == nil && ok
}

// computeNextReminderFire 计算自定义提醒下一次触发时间（按 Asia/Shanghai）。
// 说明：MONTHLY 使用 Go 标准库 time.AddDate(0, 1, 0)，若遇月末（如 1 月 31 日）会按自然日顺延至下下月初（3 月 3 日/2 日）。
func computeNextReminderFire(cur time.Time, repeatType string, repeatUntil *time.Time, loc *time.Location) (time.Time, bool) {
	if loc == nil {
		loc = shanghaiLoc
	}
	base := cur.In(loc)
	var next time.Time
	switch strings.ToUpper(strings.TrimSpace(repeatType)) {
	case "DAILY":
		next = base.AddDate(0, 0, 1)
	case "WEEKLY":
		next = base.AddDate(0, 0, 7)
	case "MONTHLY":
		next = base.AddDate(0, 1, 0)
	case "YEARLY":
		next = base.AddDate(1, 0, 0)
	default:
		return base, false
	}
	if repeatUntil != nil {
		u := repeatUntil.In(loc)
		untilEnd := time.Date(u.Year(), u.Month(), u.Day(), 23, 59, 59, 999999999, loc)
		if next.After(untilEnd) {
			return next, false
		}
	}
	return next, true
}

func normalizeRepeatType(raw string) (string, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	if v == "" {
		return "NONE", nil
	}
	switch v {
	case "NONE", "DAILY", "WEEKLY", "MONTHLY", "YEARLY":
		return v, nil
	default:
		return "", appErrors.NewMsg(appErrors.ParamError, "不支持的重复类型")
	}
}

func (s *ReminderService) resolveNotifyScope(raw string, session *cauth.Session) string {
	v := strings.ToUpper(strings.TrimSpace(raw))
	if v == "TENANT" && cauth.HasPermission(s.db, session, "system:reminder:tenant") {
		return "TENANT"
	}
	return "SELF"
}

func (s *ReminderService) isTenantAdmin(ctx context.Context, session *cauth.Session) bool {
	if session == nil || session.TenantID == nil {
		return false
	}
	if session.PlatformAdmin {
		return true
	}
	var count int64
	err := s.db.WithContext(tenant.WithIgnore(ctx)).
		Table("sys_user_tenant_role utr").
		Joins("JOIN sys_role r ON r.id = utr.role_id AND r.deleted = 0").
		Where("utr.tenant_id = ? AND utr.user_id = ? AND r.role_code IN ?",
			*session.TenantID, session.UserID, []string{"OWNER", "ADMIN"}).
		Count(&count).Error
	return err == nil && count > 0
}

func (s *ReminderService) requireOwned(ctx context.Context, id int64, session *cauth.Session) (model.SysCustomReminder, error) {
	if session == nil || session.TenantID == nil {
		return model.SysCustomReminder{}, appErrors.New(appErrors.Unauthorized)
	}
	var row model.SysCustomReminder
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_id = ?", id, *session.TenantID).
		Limit(1).Find(&row).Error; err != nil {
		return row, err
	}
	if row.ID == 0 {
		return row, appErrors.New(appErrors.ReminderNotFound)
	}
	if row.CreatorUserID != session.UserID && !s.isTenantAdmin(ctx, session) {
		return model.SysCustomReminder{}, appErrors.New(appErrors.Forbidden)
	}
	return row, nil
}

func toReminderVO(row model.SysCustomReminder) ReminderVO {
	var until *api.Date
	if row.RepeatUntil != nil {
		d := api.Date{Time: *row.RepeatUntil}
		until = &d
	}
	var lastFired *api.Time
	if row.LastFiredAt != nil {
		t := api.Time{Time: *row.LastFiredAt}
		lastFired = &t
	}
	return ReminderVO{
		ID:            api.ID(row.ID),
		CreatorUserID: api.ID(row.CreatorUserID),
		Title:         row.Title,
		Content:       row.Content,
		NextFireAt:    api.Time{Time: row.NextFireAt},
		RepeatType:    row.RepeatType,
		RepeatUntil:   until,
		NotifyScope:   row.NotifyScope,
		Enabled:       row.Enabled == 1,
		LastFiredAt:   lastFired,
		CreateTime:    api.Time{Time: row.CreateTime},
		UpdateTime:    api.Time{Time: row.UpdateTime},
	}
}
