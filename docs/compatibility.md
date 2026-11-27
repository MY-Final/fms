# FMS Go 迁移兼容清单

> 旧仓库：`D:\SelfSpace\fms`（只读事实来源）
> 新仓库：`D:\SelfSpace\fms-go`
> 状态：**全部 DONE**。行为按旧 Controller / DTO / VO / Service / ErrorCode 对齐；旧前端只需修改 `VITE_API_BASE`。

## 契约基线

- 旧后端启动时已不可用，**未能抓取 `GET /v3/api-docs`**；本清单由旧 Controller、DTO/VO、`ErrorCode`、`schema.sql`、V1-V10 Flyway 与 `web/src/api`、`web/src/types` 交叉核对生成。
- 契约源文件已复制到 `docs/legacy/`：
  - `AGENTS.md`、`schema.sql`、`migrations/V1-V10`
  - `java/controllers`、`java/dto`、`java/vo`、`java/enums`
  - `web-api/`、`web-types/`
- 统一响应：`{ code, message, data, timestamp, traceId }`；每个响应头带 `X-Trace-Id`。
- 约定：未登录 HTTP 401 + code 1001；无权限 HTTP 403 + code 1002；路由不存在 HTTP 404 + code 404；其他业务错误 HTTP 200 + 业务码。
- 雪花 ID 在 JSON 中为字符串；计数仍为数字；金额/数量/汇率为 JSON number；时间 `yyyy-MM-dd HH:mm:ss`，日期 `yyyy-MM-dd`。
- 分页：`records/total/current/size/pages`，`size` 上限 200，空列表返回 `[]`。

## 接口清单

| 模块 | 方法 | 路径 | 权限码 | 旧代码位置 | 状态 |
|---|---|---|---|---|---|
| 健康检查 | GET | `/api/v1/health` | - | `common/controller/HealthController.java` | DONE |
| 认证 | POST | `/api/v1/auth/login` | - | `system/controller/AuthController.java` | DONE |
| 认证 | GET | `/api/v1/auth/tenants` | 登录 | `system/controller/AuthController.java` | DONE |
| 认证 | POST | `/api/v1/auth/tenant/switch` | 登录 | `system/controller/AuthController.java` | DONE |
| 认证 | GET | `/api/v1/auth/me` | 登录 | `system/controller/AuthController.java` | DONE |
| 认证 | POST | `/api/v1/auth/logout` | 登录 | `system/controller/AuthController.java` | DONE |
| 认证 | POST | `/api/v1/auth/password/change` | 登录 | `system/controller/AuthController.java` | DONE |
| 注册 | POST | `/api/v1/auth/register/code` | - | `system/controller/AuthRegisterController.java` | DONE |
| 注册 | POST | `/api/v1/auth/register` | - | `system/controller/AuthRegisterController.java` | DONE |
| 注册 | POST | `/api/v1/auth/password/code` | - | `system/controller/AuthRegisterController.java` | DONE |
| 注册 | POST | `/api/v1/auth/password/reset` | - | `system/controller/AuthRegisterController.java` | DONE |
| 邀请 | GET | `/api/v1/auth/invites/{code}` | - | `system/controller/AuthRegisterController.java` | DONE |
| 邀请 | POST | `/api/v1/auth/invites/{code}/accept` | 登录 | `system/controller/AuthRegisterController.java` | DONE |
| 成员 | GET | `/api/v1/tenant/members` | `system:member:query` | `system/controller/TenantMemberController.java` | DONE |
| 成员 | POST | `/api/v1/tenant/members` | `system:member:add` | `system/controller/TenantMemberController.java` | DONE |
| 成员 | PUT | `/api/v1/tenant/members/{userId}/roles` | `system:member:edit` | `system/controller/TenantMemberController.java` | DONE |
| 成员 | DELETE | `/api/v1/tenant/members/{userId}` | `system:member:delete` | `system/controller/TenantMemberController.java` | DONE |
| 角色 | GET | `/api/v1/tenant/roles` | `system:role:query` | `system/controller/TenantRoleController.java` | DONE |
| 角色 | POST | `/api/v1/tenant/roles` | `system:role:add` | `system/controller/TenantRoleController.java` | DONE |
| 角色 | PUT | `/api/v1/tenant/roles/{roleId}` | `system:role:edit` | `system/controller/TenantRoleController.java` | DONE |
| 角色 | DELETE | `/api/v1/tenant/roles/{roleId}` | `system:role:delete` | `system/controller/TenantRoleController.java` | DONE |
| 角色 | GET | `/api/v1/tenant/permissions` | `system:role:query` | `system/controller/TenantRoleController.java` | DONE |
| 邀请管理 | POST | `/api/v1/tenant/invites` | `system:member:add` | `system/controller/TenantInviteController.java` | DONE |
| 邀请管理 | GET | `/api/v1/tenant/invites` | `system:member:query` | `system/controller/TenantInviteController.java` | DONE |
| 邀请管理 | DELETE | `/api/v1/tenant/invites/{inviteId}` | `system:member:delete` | `system/controller/TenantInviteController.java` | DONE |
| 资产 | GET | `/api/v1/asset/items` | `asset:item:query` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | GET | `/api/v1/asset/items/{id}` | `asset:item:query` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | GET | `/api/v1/asset/items/stats` | `asset:item:query` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | POST | `/api/v1/asset/items` | `asset:item:add` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | PUT | `/api/v1/asset/items/{id}` | `asset:item:edit` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | PUT | `/api/v1/asset/items/{id}/status` | `asset:item:edit` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | DELETE | `/api/v1/asset/items/{id}` | `asset:item:delete` | `asset/controller/AssetItemController.java` | DONE |
| 资产 | GET | `/api/v1/asset/items/{id}/logs` | `asset:log:query` | `asset/controller/AssetItemController.java` | DONE |
| 分类 | GET | `/api/v1/asset/categories/tree` | `asset:category:query` | `asset/controller/AssetCategoryController.java` | DONE |
| 分类 | POST | `/api/v1/asset/categories` | `asset:category:add` | `asset/controller/AssetCategoryController.java` | DONE |
| 分类 | PUT | `/api/v1/asset/categories/{id}` | `asset:category:edit` | `asset/controller/AssetCategoryController.java` | DONE |
| 分类 | DELETE | `/api/v1/asset/categories/{id}` | `asset:category:delete` | `asset/controller/AssetCategoryController.java` | DONE |
| 位置 | GET | `/api/v1/asset/locations/tree` | `asset:location:query` | `asset/controller/AssetLocationController.java` | DONE |
| 位置 | POST | `/api/v1/asset/locations` | `asset:location:add` | `asset/controller/AssetLocationController.java` | DONE |
| 位置 | PUT | `/api/v1/asset/locations/{id}` | `asset:location:edit` | `asset/controller/AssetLocationController.java` | DONE |
| 位置 | DELETE | `/api/v1/asset/locations/{id}` | `asset:location:delete` | `asset/controller/AssetLocationController.java` | DONE |
| 附件 | GET | `/api/v1/asset/attachments` | `asset:attachment:query` | `asset/controller/AssetAttachmentController.java` | DONE |
| 附件 | POST | `/api/v1/asset/attachments` | `asset:attachment:upload` | `asset/controller/AssetAttachmentController.java` | DONE |
| 附件 | DELETE | `/api/v1/asset/attachments/{id}` | `asset:attachment:delete` | `asset/controller/AssetAttachmentController.java` | DONE |
| 分片上传 | POST | `/api/v1/asset/attachments/uploads` | `asset:attachment:upload` | `asset/controller/AssetUploadController.java` | DONE |
| 分片上传 | GET | `/api/v1/asset/attachments/uploads/{sessionId}` | `asset:attachment:upload` | `asset/controller/AssetUploadController.java` | DONE |
| 分片上传 | PUT | `/api/v1/asset/attachments/uploads/{sessionId}/parts/{partNumber}` | `asset:attachment:upload` | `asset/controller/AssetUploadController.java` | DONE |
| 分片上传 | POST | `/api/v1/asset/attachments/uploads/{sessionId}/complete` | `asset:attachment:upload` | `asset/controller/AssetUploadController.java` | DONE |
| 分片上传 | DELETE | `/api/v1/asset/attachments/uploads/{sessionId}` | `asset:attachment:upload` | `asset/controller/AssetUploadController.java` | DONE |
| 订阅 | GET | `/api/v1/subscription/items` | `subscription:item:query` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | GET | `/api/v1/subscription/items/stats` | `subscription:item:query` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | GET | `/api/v1/subscription/items/{id}` | `subscription:item:query` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | GET | `/api/v1/subscription/items/{id}/payments` | `subscription:payment:query` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | POST | `/api/v1/subscription/items` | `subscription:item:add` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | PUT | `/api/v1/subscription/items/{id}` | `subscription:item:edit` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | PUT | `/api/v1/subscription/items/{id}/status` | `subscription:item:edit` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | POST | `/api/v1/subscription/items/{id}/renew` | `subscription:item:edit` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅 | DELETE | `/api/v1/subscription/items/{id}` | `subscription:item:delete` | `subscription/controller/SubscriptionItemController.java` | DONE |
| 订阅费用 | GET | `/api/v1/subscription/payments` | `subscription:payment:query` | `subscription/controller/SubscriptionPaymentController.java` | DONE |
| 订阅费用 | POST | `/api/v1/subscription/payments` | `subscription:payment:add` | `subscription/controller/SubscriptionPaymentController.java` | DONE |
| 订阅费用 | PUT | `/api/v1/subscription/payments/{id}` | `subscription:payment:edit` | `subscription/controller/SubscriptionPaymentController.java` | DONE |
| 订阅费用 | DELETE | `/api/v1/subscription/payments/{id}` | `subscription:payment:delete` | `subscription/controller/SubscriptionPaymentController.java` | DONE |
| 笔记 | GET | `/api/v1/notes` | `note:item:query` | `note/controller/NoteItemController.java` | DONE |
| 笔记 | POST | `/api/v1/notes` | `note:item:add` | `note/controller/NoteItemController.java` | DONE |
| 笔记 | PUT | `/api/v1/notes/{id}` | `note:item:edit` | `note/controller/NoteItemController.java` | DONE |
| 笔记 | DELETE | `/api/v1/notes/{id}` | `note:item:delete` | `note/controller/NoteItemController.java` | DONE |
| 日程 | GET | `/api/v1/calendar/items` | `calendar:item:query` | `calendar/controller/CalendarItemController.java` | DONE |
| 日程 | POST | `/api/v1/calendar/items` | `calendar:item:add` | `calendar/controller/CalendarItemController.java` | DONE |
| 日程 | PUT | `/api/v1/calendar/items/{id}` | `calendar:item:edit` | `calendar/controller/CalendarItemController.java` | DONE |
| 日程 | PUT | `/api/v1/calendar/items/{id}/status` | `calendar:item:edit` | `calendar/controller/CalendarItemController.java` | DONE |
| 日程 | DELETE | `/api/v1/calendar/items/{id}` | `calendar:item:delete` | `calendar/controller/CalendarItemController.java` | DONE |
| 购物 | GET | `/api/v1/shopping/items` | `shopping:item:query` | `shopping/controller/ShoppingItemController.java` | DONE |
| 购物 | GET | `/api/v1/shopping/items/suggestions` | `shopping:item:query` | `shopping/controller/ShoppingItemController.java` | DONE |
| 购物 | POST | `/api/v1/shopping/items` | `shopping:item:add` | `shopping/controller/ShoppingItemController.java` | DONE |
| 购物 | PUT | `/api/v1/shopping/items/{id}` | `shopping:item:edit` | `shopping/controller/ShoppingItemController.java` | DONE |
| 购物 | PUT | `/api/v1/shopping/items/{id}/status` | `shopping:item:edit` | `shopping/controller/ShoppingItemController.java` | DONE |
| 购物 | POST | `/api/v1/shopping/items/{id}/stock-in` | `shopping:item:edit` + `asset:item:edit` | `shopping/controller/ShoppingItemController.java` | DONE |
| 购物 | DELETE | `/api/v1/shopping/items/{id}` | `shopping:item:delete` | `shopping/controller/ShoppingItemController.java` | DONE |
| 账单 | GET | `/api/v1/bill/items` | `bill:item:query` | `bill/controller/BillItemController.java` | DONE |
| 账单 | POST | `/api/v1/bill/items` | `bill:item:add` | `bill/controller/BillItemController.java` | DONE |
| 账单 | PUT | `/api/v1/bill/items/{id}` | `bill:item:edit` | `bill/controller/BillItemController.java` | DONE |
| 账单 | PUT | `/api/v1/bill/items/{id}/status` | `bill:item:edit` | `bill/controller/BillItemController.java` | DONE |
| 账单 | POST | `/api/v1/bill/items/{id}/pay` | `bill:payment:add` | `bill/controller/BillItemController.java` | DONE |
| 账单 | DELETE | `/api/v1/bill/items/{id}` | `bill:item:delete` | `bill/controller/BillItemController.java` | DONE |
| 账单缴费 | GET | `/api/v1/bill/payments` | `bill:item:query` | `bill/controller/BillPaymentController.java` | DONE |
| 中转充值 | GET | `/api/v1/relay/recharges` | `relay:recharge:query` | `relay/controller/RelayRechargeController.java` | DONE |
| 中转充值 | GET | `/api/v1/relay/recharges/stats` | `relay:recharge:query` | `relay/controller/RelayRechargeController.java` | DONE |
| 中转充值 | GET | `/api/v1/relay/recharges/platforms` | `relay:recharge:query` | `relay/controller/RelayRechargeController.java` | DONE |
| 中转充值 | POST | `/api/v1/relay/recharges` | `relay:recharge:add` | `relay/controller/RelayRechargeController.java` | DONE |
| 中转充值 | PUT | `/api/v1/relay/recharges/{id}` | `relay:recharge:edit` | `relay/controller/RelayRechargeController.java` | DONE |
| 中转充值 | DELETE | `/api/v1/relay/recharges/{id}` | `relay:recharge:delete` | `relay/controller/RelayRechargeController.java` | DONE |
| 字典 | GET | `/api/v1/system/dict/types` | `system:dict:query` | `system/controller/DictionaryController.java` | DONE |
| 字典 | GET | `/api/v1/system/dict/items` | `system:dict:query` | `system/controller/DictionaryController.java` | DONE |
| 字典 | POST | `/api/v1/system/dict/items` | `system:dict:add` | `system/controller/DictionaryController.java` | DONE |
| 字典 | PUT | `/api/v1/system/dict/items/{id}` | `system:dict:edit` | `system/controller/DictionaryController.java` | DONE |
| 字典 | PUT | `/api/v1/system/dict/items/{id}/status` | `system:dict:edit` | `system/controller/DictionaryController.java` | DONE |
| 字典 | DELETE | `/api/v1/system/dict/items/{id}` | `system:dict:delete` | `system/controller/DictionaryController.java` | DONE |
| 邮件 | GET | `/api/v1/system/mail` | `system:mail:config` | `system/controller/MailConfigController.java` | DONE |
| 邮件 | PUT | `/api/v1/system/mail` | `system:mail:config` | `system/controller/MailConfigController.java` | DONE |
| 邮件 | POST | `/api/v1/system/mail/test` | `system:mail:config` | `system/controller/MailConfigController.java` | DONE |
| 通知 | GET | `/api/v1/system/notifications` | `system:notify:config` | `system/controller/NotificationController.java` | DONE |
| 通知 | PUT | `/api/v1/system/notifications` | `system:notify:config` | `system/controller/NotificationController.java` | DONE |
| 通知 | POST | `/api/v1/system/notifications/remind` | `system:notify:config` | `system/controller/NotificationController.java` | DONE |
| 通知 | POST | `/api/v1/system/notifications/test/gotify` | `system:notify:config` | `system/controller/NotificationController.java` | DONE |
| 审计 | GET | `/api/v1/system/logs/operations` | `system:log:operation:view` | `system/controller/AuditLogController.java` | DONE |
| 审计 | GET | `/api/v1/system/logs/logins` | `system:log:login:query` | `system/controller/AuditLogController.java` | DONE |

## 旧代码没有 Controller、明确不新增的接口

| 能力 | 说明 | 状态 |
|---|---|---|
| 平台接口 `/api/v1/platform/**` | 旧仓库无独立 Controller；仅保留 `platform:*` 权限与 `platformAdmin` 判断 | 按约定不新增 |
| 资产导入/导出 | 仅种子权限码 `asset:item:import/export`，无 Controller | 按约定不新增 |
| 概览页 | 前端聚合资产 stats、订阅 stats、购物清单、账单、操作日志 | 不新增 |

## 兼容性说明与已确认的旧行为

1. **内置字典项**：旧后端允许修改内置项的名称/颜色/排序/状态，只禁止删除；旧前端文案也是“内置项不可删除，但可以停用”。Go 版本保持该行为。
2. **全天日程**：按需求在服务端将开始归零到 `00:00:00`、结束归到 `23:59:59`；旧 Service 未显式处理，这是唯一按需求修正的点。
3. **金额/汇率/数量**：所有 VO 使用自定义 `api.Decimal` 输出 JSON number，不接受 `float64`；数据库仍是 `decimal(12,2)/decimal(12,3)/decimal(10,4)`。
4. **ID**：使用 `api.ID` 输出字符串，入参接受字符串或数字；`total/current/size/pages/count` 保持数字。
5. **多租户**：GORM callback 统一注入/过滤 `tenant_id`，无租户上下文访问业务表返回 2202；忽略表走白名单，跨租户必须显式 `tenant.WithIgnore`。
6. **逻辑删除**：未使用 GORM `DeletedAt`；统一查询 scope 追加 `deleted = 0`，删除操作写 `deleted = 1`。
7. **Token**：Redis 不透明 token（256-bit），一 token 一租户；切租户注销旧 token 重签；改密/重置密码清空该账号全部 token。
8. **邮件关闭**：验证码仍写日志，注册/找回密码流程可继续；邮件额度实时读取 `sys_mail_config`。

## 验证记录

- `go build ./...`、`go vet ./...`、`go test ./...`、`go test -tags=integration ./...` 通过。
- 新库从 V1-V10 全量初始化通过（MySQL 8 实测）。
- 真实 MySQL + Redis 联调：登录、租户上下文、资产、分类/位置、订阅/缴费/续费、购物补货入库、账单缴费、中转台账、字典、笔记、日程、操作日志、邀请注册、成员权限 403。
- 真实 MinIO 联调：小文件上传、30 分钟预签名 URL、秒传、分片上传（5MB+123B，两片）、合并、秒传共享对象删除保护。
- 序列化契约测试：ID 字符串、Decimal 数字、时间格式、分页数字、空数组、traceId 一致性。
