# 提示词 03：回收站（软删除记录查看、恢复、彻底删除）

你是资深全栈工程师，在 `D:\SelfSpace\fms-go` 仓库内实施功能。项目是 Go 1.26 + Gin + GORM + MySQL 8 + Redis 后端，React 19 + Vite + TypeScript + shadcn/ui 前端。

## 0. 开工前必须做

1. 阅读 `AGENTS.md`、`README.md`，以及 `internal/platform/db/db.go`、`internal/common/tenant/tenant.go`、`internal/common/scope/scope.go`、`internal/system/operation_log.go`、`web/src/pages/logs/logs-page.tsx`、`web/src/components/shared/confirm-dialog.tsx`。
2. 先输出简短实施计划：迁移号、注册表、接口、恢复顺序、风险点，然后再动手。
3. 迁移号取 `migrations/` 下当前最大 `V{N}` 的 N+1；禁止修改任何已执行过的迁移脚本。
4. 沿用现有 `api.OK`/`api.Fail`、`appErrors`、`cauth.RequirePermission`、`OperationLog`、前端 shared 组件约定。
5. 不引入新的 UI 库；确认用 `useConfirm()`，提示用 `sonner`，分页用 `TablePagination`。
6. 完成后必须通过：`go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build`。

## 1. 现状

- 业务表使用自定义 `deleted tinyint` 软删除，GORM callback 在 `internal/platform/db/db.go` 统一加 `deleted = 0` 条件。
- `tenant.WithDeleted(ctx)` 可以让查询跳过 `deleted = 0` 条件。
- 目前前端没有恢复入口，误删只能进数据库捞。
- 不是所有表都有 `deleted`；本功能只覆盖显式注册的业务表，不追求“所有表”。

## 2. 目标

1. 统一回收站：跨模块查看已软删除记录，按模块、关键词、删除时间筛选。
2. 单条/批量恢复：恢复后记录重新出现在原模块。
3. 单条/批量彻底删除：物理删除，二次确认。
4. 权限：仅 OWNER/ADMIN 可见和操作；按模块 query 权限过滤可见数据。
5. 审计：恢复/彻底删除写入操作日志。

## 3. 非目标

- 不做自动过期清理/保留天数策略（后续可加定时任务）。
- 不做“撤销删除”的全局 toast；恢复统一在回收站操作。
- 不恢复附件二进制文件；只恢复 `asset_attachment` 元数据，若 MinIO 文件已不存在，页面提示即可。
- 不做跨租户恢复；所有查询和写入必须带当前 `tenant_id`。

## 4. 数据库

不需要新表，只新增权限点（`V{N}__recycle_bin.sql`，`UUID_SHORT()`）：

- `system:recycle:query`：查看回收站。
- `system:recycle:restore`：恢复。
- `system:recycle:delete`：彻底删除（仅 OWNER；ADMIN 可选）。
- 默认 OWNER/ADMIN 全授予；MEMBER/VIEWER 不授予。
- 操作日志模块名增加“回收站”。

## 5. 后端

新增 `internal/system/recycle.go`（或独立 `internal/recycle` 包；建议放 system，复用 handler 注册）。

### 5.1 注册表

定义一个只含可信常量的注册表，禁止把用户输入拼进表名/列名：

```go
type RecycleTable struct {
    Name         string // 物理表名
    Label        string // 中文模块名
    TitleExpr    string // SELECT 中的标题表达式
    SubtitleExpr string // SELECT 中的副标题表达式，可为空
    QueryPerm    string // 模块查询权限
    RestoreOrder int    // 批量恢复顺序，越小越先
}
```

至少包含以下表：

- 资产：`asset_category`、`asset_location`、`asset_item`、`asset_attachment`
- 订阅：`subscription_item`、`subscription_payment`
- 日常：`note_item`、`calendar_item`、`shopping_item`、`bill_item`、`bill_payment`
- 经营：`relay_recharge`、`site_revenue`、`site_checkin_reward`、`site_operating_cost`、`relay_platform_inventory`
- 健康：`medical_member`、`medical_visit`、`medical_expense`、`medical_body_goal`、`medical_body_log`
- 字典：`sys_dict_item`
- 如果 01 提醒中心已完成，加入 `sys_custom_reminder`；`sys_inbox_notification` 是个人可丢弃数据，可不加入。

**不要加入**：`asset_upload_session`（内部会话）、`sys_notification_config`/`sys_notification_rule`（全局配置）、`sys_tenant_invite`、`sys_user`、`sys_role`、`sys_permission`、`sys_operation_log`、`sys_login_log`。

标题/副标题示例：

- `asset_item`：`name` / `CONCAT_WS(' · ', brand, model, spec)`
- `asset_category`/`asset_location`：`name` / `''`
- `asset_attachment`：`file_name` / `biz_type`
- `subscription_item`：`name` / `vendor`
- `subscription_payment`：`CONCAT('缴费 ', paid_date)` / `CONCAT(amount_cny, ' CNY')`
- `bill_item`：`name` / `category`
- `bill_payment`：`CONCAT('缴费 ', paid_date)` / `CONCAT(amount, ' CNY')`
- `relay_recharge`：`platform` / `order_no`
- `site_revenue`：`site_name` / `trade_no`
- `site_checkin_reward`：`site_name` / `checkin_date`
- `site_operating_cost`：`name` / `provider`
- `relay_platform_inventory`：`platform` / `credit_currency`
- `medical_member`：`name` / `relation`
- `medical_visit`：`hospital` / `CONCAT(visit_date, ' ', IFNULL(department, ''))`
- `medical_expense`：`item_name` / `paid_date`
- `medical_body_goal`：`CONCAT('身材目标 #', member_id)` / `''`
- `medical_body_log`：`CONCAT('体重记录 ', record_date)` / `CONCAT(weight_kg, ' kg')`
- `sys_dict_item`：`item_label` / `dict_type`

### 5.2 列表

`GET /system/recycle?module=&keyword=&fromDate=&toDate=&current=&size=`

- 用 `UNION ALL` 把注册表拼成一个临时结果集，每段：
  ```sql
  SELECT id, '<table>' AS module, <titleExpr> AS title, <subtitleExpr> AS subtitle,
         update_time AS deleted_at, update_by AS deleted_by
  FROM <table>
  WHERE tenant_id = ? AND deleted = 1
  ```
- 外层做模块过滤、`title/subtitle LIKE`、删除时间范围、`ORDER BY deleted_at DESC, id DESC LIMIT ? OFFSET ?`。
- 总数用 `SELECT COUNT(*) FROM (<union>) t`。
- **必须显式写 `tenant_id = ?`**，因为这是 raw SQL，不会走 GORM 的租户 callback。
- 只 UNION 当前用户有 `QueryPerm` 的表；权限集用 `cauth.LoadPermissionSet` 一次性加载，不要每表查一次数据库。
- 返回：
  ```json
  {
    "records": [{
      "module": "asset_item",
      "moduleLabel": "资产台账",
      "id": "123",
      "title": "iPhone 15",
      "subtitle": "Apple · 256G",
      "deletedAt": "2026-11-29 10:00:00",
      "deletedBy": "张三"
    }],
    "total": 1, "current": 1, "size": 20, "pages": 1
  }
  ```
- `deleted_by` 是用户 ID；收集后用 `sys_user` 批量映射为昵称/用户名，查不到显示 `用户#<id>`。
- `keyword` 中的 `%`/`_` 做 LIKE 转义，避免用户输入被当通配符。

### 5.3 恢复

`POST /system/recycle/restore`，body：

```json
{ "items": [{ "module": "asset_item", "id": "123" }] }
```

- 校验 `module` 在注册表内、当前用户有 `system:recycle:restore` 和该模块 `QueryPerm`。
- 事务内按 `RestoreOrder` 升序处理，避免先恢复子记录再恢复父记录。
- 每条执行：
  ```sql
  UPDATE <table>
  SET deleted = 0, update_by = ?, update_time = NOW(3)
  WHERE id = ? AND tenant_id = ? AND deleted = 1
  ```
- `RowsAffected = 0` 返回“记录不存在或已恢复”，整批回滚。
- 唯一键冲突（MySQL 1062）返回友好错误，例如“恢复失败：同名/同编码的记录已存在，请先处理冲突”。特别注意：
  - `asset_item` 的 `uk_item_code (tenant_id, asset_code)` 不含 `deleted`，恢复时可能和现有资产编码冲突。
  - `relay_platform_inventory` 的唯一键含 `deleted`，同一平台只能恢复一条。
  - `medical_body_goal` 的 `(tenant_id, member_id)` 唯一，恢复时可能和现有目标冲突。
- 批量恢复要么全部成功，要么全部回滚。

### 5.4 彻底删除

`DELETE /system/recycle`，body 同恢复：

```json
{ "items": [{ "module": "asset_item", "id": "123" }] }
```

- 需要 `system:recycle:delete`，建议仅 OWNER。
- 事务内执行：
  ```sql
  DELETE FROM <table> WHERE id = ? AND tenant_id = ? AND deleted = 1
  ```
- `RowsAffected = 0` 返回“记录不存在”，整批回滚。
- 不做级联删除；如果用户删除了父记录但子记录还在回收站，允许，由用户自行处理。

### 5.5 路由与审计

- `GET /system/recycle`
- `GET /system/recycle/modules`（返回注册表中当前用户可见的模块和数量，供前端筛选下拉使用）
- `POST /system/recycle/restore`
- `DELETE /system/recycle`
- `internal/system/operation_log.go` 的 `moduleName` 增加 `/api/v1/system/recycle` → “回收站”；`actionName` 对 `/restore` 返回“恢复”，DELETE 返回“彻底删除”。

## 6. 前端

新增 `web/src/pages/recycle/recycle-page.tsx`，路由 `/recycle`，导航放在“系统”分组，名称“回收站”，图标 `Trash2`，权限 `system:recycle:query`。

页面：

- `PageHeader` 标题“回收站”，副标题说明“已删除的记录可恢复或彻底删除”。
- 筛选区：
  - 模块 `Select`（从后端注册表接口返回，或前端常量；建议后端返回 `GET /system/recycle/modules`，避免前后端两套列表）。
  - `SearchInput` 关键词。
  - `DatePicker` 起止删除时间。
- 表格：
  - 复选框列，支持全选当前页。
  - 模块 `Badge`、内容（title 主行 + subtitle 次行）、删除时间、删除人。
  - 行操作“恢复”；批量“恢复”“彻底删除”。
- 彻底删除必须 `useConfirm()` 二次确认，文案明确“不可恢复”。
- 恢复成功后失效 `["recycle"]`，并 `queryClient.invalidateQueries()` 让原模块列表刷新。
- 空状态用 `EmptyState`，分页用 `TablePagination`。
- 权限：无 `system:recycle:query` 不显示导航；无 restore/delete 权限隐藏对应按钮。
- API 放 `web/src/api/recycle.ts`，类型放同文件或 `web/src/types/recycle.ts`。

## 7. 验收标准

1. 删除一条资产、订阅、账单、就诊记录后，回收站能看到；标题/副标题/删除时间正确。
2. 恢复后原模块列表重新出现，`deleted=0`，`update_by/update_time` 更新。
3. 批量恢复按父→子顺序执行；任一条失败整批回滚。
4. 恢复资产编码冲突、平台库存冲突、身材目标冲突时返回友好中文错误，不 500。
5. 彻底删除后数据库物理行消失；二次确认生效。
6. 跨租户不可见、不可恢复；无权限用户 403。
7. `go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build` 全部通过，并补充租户隔离、恢复、冲突、彻底删除的测试。
