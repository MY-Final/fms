package system

import (
	"context"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/export"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db        *gorm.DB
	mail      *MailConfigService
	notify    *NotificationConfigService
	notifier  *NotificationService
	audit     *AuditService
	syncCfg   *SyncConfigService
	inbox     *InboxService
	reminders *ReminderService
	recycle   *RecycleService
	backup    *BackupService
}

func NewHandler(db *gorm.DB, mailSvc *MailConfigService, notifyConfig *NotificationConfigService,
	notifier *NotificationService, audit *AuditService, syncCfg *SyncConfigService,
	inbox *InboxService, reminders *ReminderService, recycle *RecycleService, backup *BackupService) *Handler {
	return &Handler{
		db: db, mail: mailSvc, notify: notifyConfig, notifier: notifier,
		audit: audit, syncCfg: syncCfg, inbox: inbox, reminders: reminders, recycle: recycle, backup: backup,
	}
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	mailPerm := cauth.RequirePermission(h.db, "system:mail:config")
	notifyPerm := cauth.RequirePermission(h.db, "system:notify:config")
	opPerm := cauth.RequirePermission(h.db, "system:log:operation:view")
	loginPerm := cauth.RequirePermission(h.db, "system:log:login:query")
	inboxQuery := cauth.RequirePermission(h.db, "system:inbox:query")
	inboxEdit := cauth.RequirePermission(h.db, "system:inbox:edit")
	remQuery := cauth.RequirePermission(h.db, "system:reminder:query")
	remAdd := cauth.RequirePermission(h.db, "system:reminder:add")
	remEdit := cauth.RequirePermission(h.db, "system:reminder:edit")
	remDelete := cauth.RequirePermission(h.db, "system:reminder:delete")

	mailGroup := v1.Group("/system/mail")
	mailGroup.GET("", mailPerm, h.GetMail)
	mailGroup.PUT("", mailPerm, h.UpdateMail)
	mailGroup.POST("/test", mailPerm, h.TestMail)

	notifyGroup := v1.Group("/system/notifications")
	notifyGroup.GET("", notifyPerm, h.GetNotification)
	notifyGroup.PUT("", notifyPerm, h.UpdateNotification)
	notifyGroup.POST("/remind", notifyPerm, h.RemindNow)
	notifyGroup.POST("/test/:channel", notifyPerm, h.TestChannel)

	if h.inbox != nil {
		inboxGroup := v1.Group("/system/inbox")
		inboxGroup.GET("", inboxQuery, h.ListInbox)
		inboxGroup.GET("/unread-count", inboxQuery, h.UnreadInboxCount)
		inboxGroup.PUT("/read-all", inboxEdit, h.MarkAllInboxRead)
		inboxGroup.PUT("/:id/read", inboxEdit, h.MarkInboxRead)
		inboxGroup.DELETE("/:id", inboxEdit, h.DeleteInbox)
	}

	if h.reminders != nil {
		remGroup := v1.Group("/system/reminders")
		remGroup.GET("", remQuery, h.ListReminders)
		remGroup.POST("", remAdd, h.CreateReminder)
		remGroup.PUT("/:id", remEdit, h.UpdateReminder)
		remGroup.PUT("/:id/toggle", remEdit, h.ToggleReminder)
		remGroup.DELETE("/:id", remDelete, h.DeleteReminder)
	}

	if h.recycle != nil {
		recQuery := cauth.RequirePermission(h.db, "system:recycle:query")
		recRestore := cauth.RequirePermission(h.db, "system:recycle:restore")
		recDelete := cauth.RequirePermission(h.db, "system:recycle:delete")
		recGroup := v1.Group("/system/recycle")
		recGroup.GET("", recQuery, h.ListRecycle)
		recGroup.GET("/modules", recQuery, h.ListRecycleModules)
		recGroup.POST("/restore", recRestore, h.RestoreRecycle)
		recGroup.DELETE("", recDelete, h.PurgeRecycle)
	}

	if h.backup != nil {
		backupPerm := cauth.RequirePermission(h.db, "system:backup:export")
		v1.POST("/system/backup/export", backupPerm, h.ExportBackup)
		importPerm := cauth.RequirePermission(h.db, "system:backup:import")
		v1.POST("/system/backup/import", importPerm, h.ImportBackup)
	}

	logs := v1.Group("/system/logs")
	logs.GET("/operations", opPerm, h.Operations)
	logs.GET("/operations/export", opPerm, h.ExportOperations)
	logs.GET("/logins", loginPerm, h.Logins)
	logs.GET("/logins/export", loginPerm, h.ExportLogins)

	if h.syncCfg != nil {
		syncPerm := cauth.RequirePermission(h.db, "system:sync:config")
		syncGroup := v1.Group("/system/sync")
		syncGroup.GET("", syncPerm, h.GetSyncConfig)
		syncGroup.PUT("", syncPerm, h.UpdateSyncConfig)
		syncGroup.POST("/test", syncPerm, h.TestSyncConfig)
	}
}

func Health(db *gorm.DB, appName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		dbStatus := "UP"
		sqlDB, err := db.DB()
		if err != nil {
			dbStatus = "DOWN"
		} else {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := sqlDB.PingContext(ctx); err != nil {
				dbStatus = "DOWN"
			}
		}
		status := "UP"
		if dbStatus != "UP" {
			status = "DOWN"
		}
		api.OK(c, map[string]any{
			"app": appName, "status": status, "db": dbStatus,
			"time": time.Now().Format("2006-01-02 15:04:05"),
		})
	}
}

func (h *Handler) GetMail(c *gin.Context) {
	vo, err := h.mail.Get(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UpdateMail(c *gin.Context) {
	var dto MailConfigUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.FromAddress, "发件人不能为空") },
		func() string { return web.MaxLen(dto.FromAddress, 255, "发件人最多 255 个字符") },
		func() string {
			if !strings.Contains(dto.FromAddress, "@") || !strings.Contains(dto.FromAddress, ".") {
				return "发件人需要包含有效邮箱地址"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.ReplyTo, 255, "回复地址最多 255 个字符") },
		func() string { return web.MaxLen(dto.APIKey, 512, "API Key 最多 512 个字符") },
		func() string { return web.Required(dto.BaseURL, "API 地址不能为空") },
		func() string {
			if !strings.HasPrefix(dto.BaseURL, "http://") && !strings.HasPrefix(dto.BaseURL, "https://") {
				return "API 地址必须以 http:// 或 https:// 开头"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.BaseURL, 255, "API 地址最多 255 个字符") },
		func() string {
			return rangeInt(dto.DailyLimit, 1, 5000, "每日上限不能小于 1", "每日上限不能大于 5000")
		},
		func() string {
			return rangeInt(dto.PerEmailDailyLimit, 1, 1000, "单邮箱上限不能小于 1", "单邮箱上限不能大于 1000")
		},
		func() string {
			return rangeInt(dto.PerIPDailyLimit, 1, 10000, "单 IP 上限不能小于 1", "单 IP 上限不能大于 10000")
		},
		func() string {
			return rangeInt(dto.CooldownSeconds, 10, 3600, "冷却时间不能小于 10 秒", "冷却时间不能大于 3600 秒")
		},
		func() string {
			return rangeInt(dto.CodeTTLSeconds, 60, 3600, "验证码有效期不能小于 60 秒", "验证码有效期不能大于 3600 秒")
		},
		func() string {
			return rangeInt(dto.MaxAttempts, 1, 20, "最大尝试次数不能小于 1", "最大尝试次数不能大于 20")
		},
	) {
		return
	}
	if err := h.mail.Update(c.Request.Context(), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) TestMail(c *gin.Context) {
	var dto MailTestDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Email, "测试邮箱不能为空") },
		func() string { return web.Email(dto.Email) },
	) {
		return
	}
	if err := h.mail.mail.SendTest(c.Request.Context(), dto.Email); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) GetNotification(c *gin.Context) {
	vo, err := h.notify.Get(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UpdateNotification(c *gin.Context) {
	var dto NotificationUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(dto.NotifyEmail, 255, "通知邮箱最多 255 个字符") },
		func() string {
			if strings.TrimSpace(dto.NotifyEmail) != "" {
				return web.Email(dto.NotifyEmail)
			}
			return ""
		},
		func() string {
			return rangeInt(dto.ReminderDays, 1, 30, "提醒天数不能小于 1", "提醒天数不能大于 30")
		},
		func() string {
			if dto.GotifyURL != "" && !strings.HasPrefix(dto.GotifyURL, "http://") &&
				!strings.HasPrefix(dto.GotifyURL, "https://") {
				return "Gotify 地址必须以 http:// 或 https:// 开头"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.GotifyURL, 255, "Gotify 地址最多 255 个字符") },
		func() string { return web.MaxLen(dto.GotifyToken, 255, "Gotify Token 最多 255 个字符") },
		func() string {
			return rangeInt(dto.GotifyPriority, 0, 10, "优先级不能小于 0", "优先级不能大于 10")
		},
		func() string {
			for _, rule := range dto.Rules {
				if strings.TrimSpace(rule.EventType) == "" {
					return "事件类型不能为空"
				}
			}
			return ""
		},
	) {
		return
	}
	if err := h.notify.Update(c.Request.Context(), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) RemindNow(c *gin.Context) {
	h.notifier.NotifyDailyReminders(true)
	api.OK(c, nil)
}

func (h *Handler) TestGotify(c *gin.Context) {
	if err := h.notifier.TestGotify(c.Request.Context()); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) TestChannel(c *gin.Context) {
	if err := h.notifier.TestChannel(c.Request.Context(), c.Param("channel")); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListInbox(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query := InboxQuery{
		Status:    c.Query("status"),
		Keyword:   c.Query("keyword"),
		EventType: c.Query("eventType"),
	}
	if query.FromDate, query.ToDate, ok = web.ParseDateRangeQuery(c); !ok {
		return
	}
	result, err := h.inbox.Page(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) UnreadInboxCount(c *gin.Context) {
	count, err := h.inbox.UnreadCount(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, map[string]int64{"count": count})
}

func (h *Handler) MarkInboxRead(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.inbox.MarkRead(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) MarkAllInboxRead(c *gin.Context) {
	if err := h.inbox.MarkAllRead(c.Request.Context(), cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteInbox(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.inbox.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListReminders(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	result, err := h.reminders.List(c.Request.Context(), page, c.Query("keyword"), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) CreateReminder(c *gin.Context) {
	var dto ReminderCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Title, "提醒标题不能为空") },
		func() string { return web.MaxLen(dto.Title, 120, "提醒标题最多 120 个字符") },
		func() string { return web.MaxLen(dto.Content, 1000, "提醒内容最多 1000 个字符") },
	) {
		return
	}
	id, err := h.reminders.Create(c.Request.Context(), dto, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateReminder(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto ReminderUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Title, "提醒标题不能为空") },
		func() string { return web.MaxLen(dto.Title, 120, "提醒标题最多 120 个字符") },
		func() string { return web.MaxLen(dto.Content, 1000, "提醒内容最多 1000 个字符") },
	) {
		return
	}
	if err := h.reminders.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ToggleReminder(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto ReminderToggleDTO
	if c.Request.ContentLength > 0 {
		if !api.BindJSON(c, &dto) {
			return
		}
	}
	if err := h.reminders.Toggle(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteReminder(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.reminders.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListRecycle(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query := RecycleQuery{
		Module:  c.Query("module"),
		Keyword: c.Query("keyword"),
	}
	var valid bool
	if query.FromDate, valid = parseDateQuery(c, "fromDate"); !valid {
		return
	}
	if query.ToDate, valid = parseDateQuery(c, "toDate"); !valid {
		return
	}
	result, err := h.recycle.Page(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) ListRecycleModules(c *gin.Context) {
	result, err := h.recycle.Modules(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) RestoreRecycle(c *gin.Context) {
	var dto RecycleBatchDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	count, err := h.recycle.Restore(c.Request.Context(), dto.Items, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, map[string]int64{"restoredCount": count})
}

func (h *Handler) PurgeRecycle(c *gin.Context) {
	var dto RecycleBatchDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	count, err := h.recycle.Purge(c.Request.Context(), dto.Items, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, map[string]int64{"deletedCount": count})
}

// ImportBackup 从上传的 JSON 备份恢复当前空间的业务数据。
func (h *Handler) ImportBackup(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		web.FailParam(c, "请选择备份文件")
		return
	}
	if file.Size <= 0 {
		web.FailParam(c, "备份文件为空")
		return
	}
	if file.Size > 64<<20 {
		web.FailParam(c, "备份文件不能超过 64MB")
		return
	}
	f, err := file.Open()
	if err != nil {
		api.Fail(c, err)
		return
	}
	defer f.Close()

	var env BackupEnvelope
	if err := json.NewDecoder(io.LimitReader(f, 64<<20)).Decode(&env); err != nil {
		web.FailParam(c, "备份文件不是合法的 JSON")
		return
	}
	result, err := h.backup.ImportTenantBackup(c.Request.Context(), cauth.SessionFrom(c), env)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) ExportBackup(c *gin.Context) {
	env, filename, err := h.backup.ExportTenantBackup(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	export.SetAttachmentHeaders(c, "application/json; charset=utf-8", filename)
	if err := h.backup.WriteJSON(c.Writer, env); err != nil {
		api.Fail(c, err)
	}
}

// ExportOperations 导出操作日志（CSV/XLSX），筛选条件与列表页一致。
func (h *Handler) ExportOperations(c *gin.Context) {
	query := OperationLogQueryDTO{Keyword: c.Query("keyword"), Module: c.Query("module")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.Module, 32, "模块最多 32 个字符") },
	) {
		return
	}
	var valid bool
	if query.Success, valid = parseSuccess(c, "success"); !valid {
		return
	}
	if query.FromDate, valid = parseDateQuery(c, "fromDate"); !valid {
		return
	}
	if query.ToDate, valid = parseDateQuery(c, "toDate"); !valid {
		return
	}
	headers, rows, err := h.audit.ExportOperations(c.Request.Context(), query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "operation-logs", "操作日志", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

// ExportLogins 导出登录日志（CSV/XLSX），筛选条件与列表页一致。
func (h *Handler) ExportLogins(c *gin.Context) {
	query := LoginLogQueryDTO{Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	var valid bool
	if query.Success, valid = parseSuccess(c, "success"); !valid {
		return
	}
	if query.FromDate, valid = parseDateQuery(c, "fromDate"); !valid {
		return
	}
	if query.ToDate, valid = parseDateQuery(c, "toDate"); !valid {
		return
	}
	headers, rows, err := h.audit.ExportLogins(c.Request.Context(), query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "login-logs", "登录日志", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) Operations(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query := OperationLogQueryDTO{Keyword: c.Query("keyword"), Module: c.Query("module")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.Module, 32, "模块最多 32 个字符") },
	) {
		return
	}
	var valid bool
	if query.Success, valid = parseSuccess(c, "success"); !valid {
		return
	}
	if query.FromDate, valid = parseDateQuery(c, "fromDate"); !valid {
		return
	}
	if query.ToDate, valid = parseDateQuery(c, "toDate"); !valid {
		return
	}
	result, err := h.audit.Operations(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) Logins(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query := LoginLogQueryDTO{Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	var valid bool
	if query.Success, valid = parseSuccess(c, "success"); !valid {
		return
	}
	if query.FromDate, valid = parseDateQuery(c, "fromDate"); !valid {
		return
	}
	if query.ToDate, valid = parseDateQuery(c, "toDate"); !valid {
		return
	}
	result, err := h.audit.Logins(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func rangeInt(value *int, min, max int, minMessage, maxMessage string) string {
	if value == nil {
		return ""
	}
	if *value < min {
		return minMessage
	}
	if *value > max {
		return maxMessage
	}
	return ""
}

func parseSuccess(c *gin.Context, name string) (*int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		web.FailParam(c, "参数 "+name+" 格式不正确，期望类型 Integer")
		return nil, false
	}
	if value != 0 && value != 1 {
		web.FailParam(c, "状态非法")
		return nil, false
	}
	return &value, true
}

func parseDateQuery(c *gin.Context, name string) (*api.Date, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parsed, err := api.ParseDate(raw)
	if err != nil {
		web.FailParam(c, "参数 "+name+" 格式不正确，期望类型 LocalDate")
		return nil, false
	}
	date := api.Date{Time: parsed}
	return &date, true
}

func (h *Handler) GetSyncConfig(c *gin.Context) {
	vo, err := h.syncCfg.Get(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UpdateSyncConfig(c *gin.Context) {
	var dto SyncConfigUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(dto.SiteName, 100, "站点名称最多 100 个字符") },
		func() string { return web.MaxLen(dto.BaseURL, 255, "BaseURL 最多 255 个字符") },
		func() string { return web.MaxLen(dto.AccessToken, 512, "Token 最多 512 个字符") },
		func() string { return web.MaxLen(dto.APIUserID, 64, "User ID 最多 64 个字符") },
		func() string { return web.MaxLen(dto.ExcludedUsers, 500, "排除账号最多 500 个字符") },
	) {
		return
	}
	if err := h.syncCfg.Update(c.Request.Context(), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) TestSyncConfig(c *gin.Context) {
	var dto SyncTestDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	vo, err := h.syncCfg.TestConnection(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}
