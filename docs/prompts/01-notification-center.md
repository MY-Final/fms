# 提示词 01：统一提醒中心（站内通知 + 自定义提醒 + 多渠道）

你是资深全栈工程师，在 `D:\SelfSpace\fms-go` 仓库内实施功能。项目是 Go 1.26 + Gin + GORM + MySQL 8 + Redis 后端，React 19 + Vite + TypeScript + shadcn/ui 前端。

## 0. 开工前必须做

1. 阅读 `AGENTS.md`、`README.md`，以及 `internal/system/notification_service.go`、`notification_config.go`、`gotify.go`、`internal/common/notify/notify.go`、`cmd/api/main.go`、前端 `web/src/pages/settings/settings-page.tsx`、`web/src/components/layout/topbar.tsx`。
2. 先输出一份简短实施计划：迁移号、要改/新增的文件、接口清单、风险点，然后再动手。
3. 迁移号取 `migrations/` 下当前最大 `V{N}` 的 N+1；禁止修改任何已执行过的迁移脚本。
4. 严格沿用现有分层、DTO/VO、`api.OK`/`api.Fail`、`appErrors`、`cauth.RequirePermission`、`OperationLog` 和前端 shared 组件约定。
5. 不引入新的 UI 库；日期时间用 `web/src/components/shared/date-picker.tsx` 的 `DatePicker`/`DateTimePicker`，下拉用 `@/components/ui/select`，确认用 `useConfirm()`，提示用 `sonner`。
6. 完成后必须通过：`go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build`。

## 1. 现状

- 已有 `sys_notification_config`（全局单行，id=1）和 `sys_notification_rule`（`event_type + channel`，全局），目前只支持 `EMAIL` 和 `GOTIFY`。
- `NotificationService.NotifyDailyReminders` 每天 09:00 汇总资产到期、订阅到期、账单到期、运营成本到期，通过邮件/Gotify 发送，Redis 做按天去重。
- 事件枚举在 `internal/common/notify/notify.go`，事件元数据在 `internal/system/notification_config.go` 的 `eventMetas`/`eventOrder`。
- `medical_visit` 已有 `follow_up_date` 和 `remind_days`，但复诊没有接入通知。
- 没有站内通知收件箱、没有已读状态、没有自定义提醒、没有企业微信/Telegram/Bark/ntfy/Webhook。

## 2. 目标

1. **站内通知收件箱**：列表、未读数、标记已读、全部已读、删除；按当前登录用户隔离；按租户隔离。
2. **自定义提醒**：增删改查、启停；支持一次性、每天、每周、每月、每年；支持截止日期；到时写入站内通知并走外部渠道。
3. **新增渠道**：企业微信机器人、Telegram Bot、Bark、ntfy、通用 Webhook；与邮件/Gotify 共用事件规则矩阵；每个渠道可配置、可测试。
4. **设置页**：可配置每个渠道和每个事件的开关；敏感 token/URL 不回显、不写日志。
5. **复诊提醒**：把 `medical_visit.follow_up_date` 接入每日提醒和站内通知。

## 3. 非目标

- 不做 WebSocket/SSE 实时推送；前端 30 秒轮询未读数即可。
- 不做短信、APNs、FCM。
- 不重构现有邮件/Gotify 的发送语义；现有事件仍按天只发一次（Redis 去重）。
- 不做每租户独立 SMTP；沿用现有全局 `sys_notification_config`，不要给它加 `tenant_id`。
- 不做复杂模板引擎、富文本、消息分组/订阅偏好。

## 4. 数据库

新建 `V{N}__notification_center.sql`：

### 4.1 扩展全局渠道配置

用 `information_schema.COLUMNS` 判断后 `ALTER TABLE sys_notification_config`，保持幂等，新增：

- `wecom_enabled tinyint`、`wecom_webhook varchar(500)`
- `telegram_enabled tinyint`、`telegram_bot_token varchar(255)`、`telegram_chat_id varchar(100)`
- `bark_enabled tinyint`、`bark_url varchar(255)`、`bark_device_key varchar(255)`
- `ntfy_enabled tinyint`、`ntfy_server varchar(255)`、`ntfy_topic varchar(100)`、`ntfy_token varchar(255)`
- `webhook_enabled tinyint`、`webhook_url varchar(500)`、`webhook_secret varchar(255)`

敏感字段（wecom_webhook、telegram_bot_token、bark_device_key、ntfy_token、webhook_url、webhook_secret）在 VO 中只返回 masked 值 + `configured` 布尔，更新时只有传了新值才覆盖，支持 `clearXxx` 显式清空。不要明文回显，不要写日志。

### 4.2 事件规则

`sys_notification_rule` 已有唯一键 `(event_type, channel)`。为以下事件 × 新渠道插入默认关闭记录（`INSERT IGNORE`，id 用 `UUID_SHORT()`）：

- 事件：`USER_REGISTERED`、`PASSWORD_RESET`、`ASSET_EXPIRING`、`SUBSCRIPTION_EXPIRING`、`BILL_DUE`、`OPERATING_COST_EXPIRING`、`MEDICAL_FOLLOW_UP`、`CUSTOM_REMINDER`
- 渠道：`EMAIL`、`GOTIFY`、`WECOM`、`TELEGRAM`、`BARK`、`NTFY`、`WEBHOOK`

### 4.3 站内通知表 `sys_inbox_notification`

字段：

- `id bigint`（雪花 ID）
- `tenant_id bigint`
- `user_id bigint`（接收人）
- `event_type varchar(32)`
- `title varchar(200)`
- `content varchar(2000)`
- `biz_type varchar(32) null`、`biz_id bigint null`（用于点击跳转）
- `read_at datetime(3) null`
- `create_by`/`create_time`/`update_by`/`update_time`/`deleted`

索引：`(tenant_id, user_id, deleted, read_at, create_time)`、`(tenant_id, user_id, deleted, create_time)`。

### 4.4 自定义提醒表 `sys_custom_reminder`

字段：

- `id bigint`
- `tenant_id bigint`
- `creator_user_id bigint`
- `title varchar(120)`
- `content varchar(1000)`
- `next_fire_at datetime(3)`（下次触发时间）
- `repeat_type varchar(16)`：`NONE`/`DAILY`/`WEEKLY`/`MONTHLY`/`YEARLY`
- `repeat_until date null`
- `notify_scope varchar(16)`：`SELF`/`TENANT`
- `enabled tinyint`
- `last_fired_at datetime(3) null`
- `create_by`/`create_time`/`update_by`/`update_time`/`deleted`

索引：`(tenant_id, enabled, next_fire_at, deleted)`、`(tenant_id, creator_user_id, deleted)`。

### 4.5 权限

新增权限点并使用 `UUID_SHORT()`：

- `system:inbox:query`、`system:inbox:edit`：所有角色（OWNER/ADMIN/MEMBER/VIEWER）都授予，个人收件箱。
- `system:reminder:query`、`system:reminder:add`、`system:reminder:edit`、`system:reminder:delete`：所有角色都授予，个人提醒。
- `system:reminder:tenant`：只授予 OWNER/ADMIN，用于创建“发给全租户”的提醒。
- 渠道配置继续使用现有 `system:notify:config`。

新表都注册到 `internal/platform/db/db.go` 的 `SoftDeleteTables`；两表都有 `tenant_id`，不要放 `IgnoreTables`。

## 5. 后端

### 5.1 事件与配置

- `internal/common/notify/notify.go`：新增 `EventMedicalFollowUp`、`EventCustomReminder`。
- `internal/system/notification_config.go`：
  - 扩展 `Settings`、`NotificationUpdateDTO`、`NotificationConfigVO`、`NotificationRuleVO`，新增渠道字段和每个事件的渠道开关。
  - `eventMetas`/`eventOrder` 加复诊和自定义提醒；`Rules` 的返回结构建议从“每事件 emailEnabled/gotifyEnabled”扩展为“每事件 channels 数组”或“每事件每个渠道布尔”，但必须保持现有字段兼容，避免破坏前端。
  - 校验 URL 必须以 `http://`/`https://` 开头，长度限制，token 非空校验。
  - 敏感字段 masked + configured + clear 逻辑复用现有 `maskSecret` 风格。
- 渠道发送器放 `internal/system/channel.go`，定义统一接口：
  ```go
  type ChannelSender interface {
      Send(ctx context.Context, settings Settings, title, message string) error
  }
  ```
  实现：
  - 企业微信：POST webhook，`{"msgtype":"markdown","markdown":{"content":"**"+title+"**\n"+message}}`，检查 `errcode=0`。
  - Telegram：POST `https://api.telegram.org/bot{token}/sendMessage`，JSON `chat_id`、`text`、`parse_mode:"HTML"`，文本做 HTML 转义。
  - Bark：POST `{bark_url}/{device_key}`，JSON `{title, body, group:"FMS"}`。
  - ntfy：POST `{ntfy_server}/{ntfy_topic}`，Header `Title`、`Authorization: Bearer <token>`（有 token 时）、body 为 message。
  - Webhook：POST JSON `{event,title,message,timestamp}`；配置了 secret 时加 `X-FMS-Signature: sha256=<HMAC-SHA256(rawBody, secret)>`。
  - 全部 5 秒超时；非 2xx 返回错误；日志只记录渠道和状态码，不记录 token/完整 webhook URL。
- `sendEvent` 改为遍历已启用且已配置的渠道，按规则矩阵发送；每个渠道独立 Redis 去重。新增渠道失败时释放该渠道的去重 key，不影响其他渠道。

### 5.2 站内通知

新增 `internal/system/inbox.go`：

- `CreateInboxForUsers(ctx, tenantID, userIDs, event, title, content, bizType, bizID)`：批量插入 `sys_inbox_notification`。
- `CreateInboxForTenant(ctx, tenantID, event, title, content, bizType, bizID)`：查询 `sys_user_tenant` 中该租户未删除、状态正常的成员，逐个写入。
- 列表/未读数/标记已读/全部已读/删除，全部强制 `user_id = session.UserID`，不要允许用户读别人的通知。
- 删除为软删除，写 `deleted=1`。

**每日提醒改造**：

- 现有 `NotifyDailyReminders` 开头 `if !settings.EmailEnabled && !settings.GotifyEnabled { return }` 必须调整：站内通知始终生成；外部渠道才受开关限制。
- 按租户循环时，为每个租户单独生成站内通知（租户上下文），外部邮件/Gotify 可以继续沿用现在的“所有租户汇总成一条”的行为，避免重复发邮件。
- 站内通知按 `tenant + event + date` 去重；`force` 只影响外部渠道重发，不重复写站内通知。
- 新增复诊查询：按每条 `medical_visit.remind_days`（默认 3）判断 `follow_up_date` 是否进入提醒窗口；查询时带租户上下文，关联 `medical_member` 拿成员姓名；写入 `MEDICAL_FOLLOW_UP` 站内通知和外部渠道。

### 5.3 自定义提醒

新增 `internal/system/reminder.go`：

- CRUD；`next_fire_at` 必须大于当前时间；`repeat_until` 可为空。
- 列表：OWNER/ADMIN 可看全租户；其他角色只看 `creator_user_id = 当前用户`。
- `notify_scope=TENANT` 需要 `system:reminder:tenant` 权限，否则强制 `SELF`。
- 启停接口或 PUT 更新 `enabled`。
- 定时任务每分钟执行：
  - 查询 `enabled=1 AND next_fire_at <= NOW()`。
  - Redis `SETNX fms:reminder:fired:<id>:<unix(next_fire_at)>` 48 小时，防多实例重复。
  - `SELF` 只写给创建者；`TENANT` 写给全租户。
  - 外部渠道走 `EventCustomReminder`。
  - 更新 `last_fired_at`；`NONE` 触发后 `enabled=0`；循环类型用 `AddDate` 计算下一次，超过 `repeat_until` 则停用。
  - 时间统一按 `Asia/Shanghai` 计算；月末用 `AddDate`，在注释里说明顺延规则。

### 5.4 路由

在 `internal/system/handler.go` 或新 handler 中注册：

- `GET /system/inbox`（分页，`status=all|unread`、`keyword`、`eventType`）
- `GET /system/inbox/unread-count`
- `PUT /system/inbox/:id/read`
- `PUT /system/inbox/read-all`
- `DELETE /system/inbox/:id`
- `GET/POST /system/reminders`
- `PUT/DELETE /system/reminders/:id`
- `PUT /system/reminders/:id/toggle`
- `POST /system/notifications/test/:channel`（channel 为 `wecom`/`telegram`/`bark`/`ntfy`/`webhook`；现有 mail/gotify 测试接口保持不变）
- 扩展现有 `GET/PUT /system/notifications`

`internal/system/operation_log.go` 的 `moduleName` 增加 `/api/v1/system/inbox` → “通知中心”、`/api/v1/system/reminders` → “自定义提醒”。

## 6. 前端

### 6.1 顶部铃铛

- `web/src/components/layout/topbar.tsx` 增加铃铛按钮，显示未读数 badge（>99 显示 99+），`useQuery` 30 秒轮询 `unread-count`。
- 点击展开最近 5 条：标题、时间、未读圆点；点击标记已读并跳转；底部“查看全部”跳 `/notifications`。
- 不要影响现有搜索/主题/租户切换布局；移动端可收起。

### 6.2 通知与提醒页

新增 `web/src/pages/notifications/notifications-page.tsx`，路由 `/notifications`，导航放在“日常”分组，名称“通知与提醒”，图标 `Bell`，权限 `system:inbox:query`。

页面用 `PageHeader` + `SummaryStrip` + `Tabs`：

- **收件箱**：全部/未读切换；列表显示事件标签、标题、内容摘要、时间、未读圆点；支持单条已读、全部已读、删除、分页；空状态用 `EmptyState`。
- **自定义提醒**：表格显示标题、下次触发、重复规则、范围、启用开关、操作；新建/编辑用 `Dialog` + `DateTimePicker` + `Select`；启用开关用 `Switch`；删除用 `useConfirm()`。
- 点击通知：按 `biz_type + biz_id` 跳转。资产用 `/assets?detail=<id>`（已支持）；订阅/账单/就诊/运营成本优先复用现有详情弹窗，支持 `?detail=<id>` 自动打开；如果改造成本高，退化为带 `?q=<标题>` 的列表过滤，不要重构页面。
- 所有 mutation 成功后失效 `["inbox"]`、`["inbox-unread"]`、`["reminders"]`。

### 6.3 设置页

在 `settings-page.tsx` 增加“通知渠道”和“事件规则”：

- 渠道卡片：邮件、Gotify、企业微信、Telegram、Bark、ntfy、Webhook；每张卡有启用开关、配置字段、测试按钮。
- 敏感字段只显示 masked 占位，留空表示不修改；提供“清除”操作。
- 事件规则矩阵：行是事件，列是渠道，开关直接保存；保存后失效 `["notification-config"]`。
- 复用现有 `Input`、`Switch`、`Button`、`Card`、`toast`，不要用原生控件。

## 7. 验收标准

1. 09:00 每日提醒仍只发一次邮件/Gotify；站内通知按租户、按用户正确生成，未读数准确，标记已读/全部已读/删除正常。
2. 复诊日期进入窗口后产生 `MEDICAL_FOLLOW_UP` 通知。
3. 自定义提醒一次性准时触发；每天/每周/每月/每年能计算下一次；`repeat_until` 后停用；多实例不会重复。
4. 五个新渠道均可配置、可测试；未配置时不影响其他渠道；token/secret 不出现在响应和日志。
5. 不同用户看不到彼此的收件箱；不同租户完全隔离。
6. `go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build` 全部通过，并补充关键单元测试（渠道 payload、重复规则计算、规则矩阵、收件箱权限）。
