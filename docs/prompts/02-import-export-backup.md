# 提示词 02：数据导入导出与全量 JSON 备份

你是资深全栈工程师，在 `D:\SelfSpace\fms-go` 仓库内实施功能。项目是 Go 1.26 + Gin + GORM + MySQL 8 + Redis 后端，React 19 + Vite + TypeScript + shadcn/ui 前端。

## 0. 开工前必须做

1. 阅读 `AGENTS.md`、`README.md`，以及 `internal/asset/item_service.go`、`internal/asset/handler.go`、`internal/common/api`、`internal/system/handler.go`、`web/src/pages/settings/settings-page.tsx`、`web/src/pages/assets/assets-page.tsx`、`web/src/api/http.ts`。
2. 先输出简短实施计划：迁移号、文件清单、接口、导入字段映射、风险点，然后再动手。
3. 迁移号取 `migrations/` 下当前最大 `V{N}` 的 N+1；禁止修改任何已执行过的迁移脚本。
4. 沿用现有 `api.OK`/`api.Fail`、`appErrors`、`cauth.RequirePermission`、`OperationLog`、前端 shared 组件约定。
5. 不引入新的 UI 库；文件选择/上传使用现有 `Button`/`Input`/`Dialog`，提示用 `sonner`，确认用 `useConfirm()`。
6. 完成后必须通过：`go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build`。

## 1. 目标

1. **资产 CSV/XLSX 导入**：模板下载、字段校验、错误行报告、重复数据跳过、导入结果统计。
2. **模块 CSV/XLSX 导出**：资产、订阅、账单、就诊、笔记；支持当前列表筛选条件；CSV 带 UTF-8 BOM，Excel 用 xlsx。
3. **全量 JSON 备份**：按租户导出业务数据，版本化 envelope，排除密码/token/日志等敏感信息。

## 2. 非目标

- 不做备份恢复（restore）。
- 不做附件二进制打包（MinIO 文件不进入 JSON）；只导出附件元数据。
- 不做定时备份、对象存储上传、云盘同步。
- 不做 Excel 公式、宏、多 sheet 复杂格式；只读第一个 sheet。
- 不做通用 ETL/字段映射器；导入先只支持资产。

## 3. 依赖

- Excel 读写使用 `github.com/xuri/excelize/v2`，执行 `go get github.com/xuri/excelize/v2` 并更新 `go.mod`/`go.sum`。
- CSV 用标准库 `encoding/csv`。

## 4. 数据库

本功能不需要新表，只新增权限点（`V{N}__data_transfer.sql`，使用 `UUID_SHORT()`）：

- `system:backup:export`：全量备份导出，授予 OWNER/ADMIN。
- 模块导入/导出复用现有权限：
  - 资产导入需要 `asset:item:add`，导出需要 `asset:item:query`。
  - 订阅/账单/就诊/笔记导出分别需要对应 `:query` 权限。
- 操作日志模块名增加“数据管理”或“备份”。

## 5. 资产导入

### 5.1 接口

- `GET /asset/items/import/template?format=xlsx|csv`：下载模板，带表头和一行示例数据。
- `POST /asset/items/import`：`multipart/form-data`，字段 `file`，可选 `mode=skip|strict`，默认 `skip`。
  - 文件最大 10MB，最多 5000 行。
  - `format` 按扩展名识别 `.csv`/`.xlsx`，无法识别返回参数错误。
  - `skip`：校验失败的行跳过并记录错误；`strict`：任意一行失败则整批不导入。
  - 导入使用事务；数据库错误整体回滚。
- 返回：
  ```json
  {
    "total": 100,
    "success": 95,
    "skipped": 3,
    "failed": 2,
    "errors": [{ "row": 12, "message": "数量必须大于 0" }]
  }
  ```

### 5.2 列定义

模板表头使用中文，同时兼容英文别名：

| 中文表头 | 字段 | 必填 | 说明 |
|---|---|---|---|
| 名称 | name | 是 | 最长 100 |
| 类型 | kind | 是 | 耐用品/消耗品 或 DURABLE/CONSUMABLE |
| 资产编码 | assetCode | 否 | 租户内唯一；为空则留空 |
| 分类 | category | 否 | 按名称匹配现有 `asset_category` |
| 位置 | location | 否 | 按名称匹配现有 `asset_location` |
| 品牌 | brand | 否 | |
| 型号 | model | 否 | |
| 规格 | spec | 否 | |
| 条码 | barcode | 否 | |
| SN/IMEI | sn | 否 | |
| 单位 | unit | 否 | 默认“件” |
| 数量 | quantity | 否 | 默认 1，必须大于 0 |
| 预警数量 | warnQuantity | 否 | |
| 购买日期 | purchaseDate | 否 | `yyyy-MM-dd` |
| 购买价格 | purchasePrice | 否 | 非负 decimal |
| 币种 | currency | 否 | 默认 CNY，3 位大写 |
| 购买渠道 | purchaseChannel | 否 | |
| 当前价值 | currentValue | 否 | 非负 decimal |
| 保修截止 | warrantyEnd | 否 | `yyyy-MM-dd` |
| 到期日期 | expireDate | 否 | `yyyy-MM-dd` |
| 状态 | status | 否 | 默认 IN_USE，支持中文/枚举 |
| 标签 | tags | 否 | 逗号或顿号分隔 |
| 备注 | remark | 否 | 最长 500 |

### 5.3 校验与规则

- 去除 BOM、首尾空格；表头必须能匹配到上面的列，缺少“名称/类型”直接报错。
- 日期支持 `yyyy-MM-dd`、`yyyy/M/d`；xlsx 日期单元格也要兼容。
- decimal 用 `shopspring/decimal` 解析，禁止 float64。
- 分类/位置按名称精确匹配（同租户、未删除）；找不到时留空并记录 warning，不自动创建。
- 资产编码重复（同租户未删除）时：`skip` 模式跳过并记录，`strict` 模式失败。
- 消耗品数量必须 >0；耐用品数量按现有规则固定为 1，若填写 >1 记录 warning。
- 复用现有资产创建逻辑：拼音字段、`OwnerUserID`、初始 `IN` 入库流水都要生成；不要直接裸插 `asset_item`。
- 每行错误包含行号（从 2 开始，1 是表头）和中文消息；最多返回前 100 条错误。

## 6. 模块导出

### 6.1 接口

- `GET /asset/items/export?format=csv|xlsx&keyword=&categoryId=&locationId=&kind=&status=`
- `GET /subscription/items/export?format=csv|xlsx&keyword=&category=&billingCycle=&status=`
- `GET /bill/items/export?format=csv|xlsx&status=&keyword=`
- `GET /medical/visits/export?format=csv|xlsx&memberId=&keyword=&fromDate=&toDate=`
- `GET /notes/export?format=csv|xlsx&keyword=`

注意路由顺序：Gin 里 `/asset/items/export` 必须注册在 `/asset/items/:id` 之前，否则 `export` 会被 `:id` 捕获；其他模块同理。注册后手动用 `curl` 验证一次。

导出直接返回文件流，不要包 `api.OK`：

- `Content-Type`：`text/csv; charset=utf-8` 或 `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`
- `Content-Disposition: attachment; filename*=UTF-8''<urlencoded name>`
- CSV 开头写 UTF-8 BOM `\xEF\xBB\xBF`，保证 Excel 打开中文不乱码。
- 单文件最多 50000 行；超过返回参数/业务错误，提示缩小筛选范围。
- 权限：复用各模块 `:query`；没有权限返回 403。

### 6.2 导出列

- 资产：资产编码、名称、类型、分类、位置、品牌、型号、规格、条码、SN、单位、数量、预警数量、购买日期、购买价格、币种、购买渠道、当前价值、保修截止、到期日期、状态、标签、备注。
- 订阅：名称、服务商、分类、套餐、账号标识、使用人、计费周期、价格、币种、汇率、开始日期、结束日期、自动续费、状态、支付渠道、提醒天数、席位数、网站、标签、备注。
- 账单：名称、分类、金额、周期、下次到期、提醒天数、自动缴费、支付渠道、状态、备注。
- 就诊：成员、就诊类型、就诊日期、医院、科室、医生、诊断、治疗摘要、复诊日期、总金额、医保金额、自付金额、商保金额、报销状态、备注。
- 笔记：标题、内容、置顶、创建时间、更新时间。

### 6.3 代码组织

- 新增 `internal/common/export` 包：`WriteCSV(w, headers, rows)`、`WriteXLSX(w, sheet, headers, rows)`、`Filename(prefix, ext)`。
- 各模块 service 增加 `Export(ctx, query, session) ([][]string, error)`；handler 负责写响应。
- 导出查询必须复用各模块现有的数据范围逻辑（资产/订阅的 SELF 范围、就诊的隐私过滤），不要绕过权限直接查全表。

## 7. 全量 JSON 备份

### 7.1 接口

- `POST /system/backup/export`：当前租户全量 JSON 备份，返回文件流。
- 权限：`system:backup:export`（OWNER/ADMIN）。
- 该接口是 POST，现有 `OperationLog` 会自动记录；不要用 GET 绕开审计。

### 7.2 Envelope

```json
{
  "format": "fms-backup",
  "version": 1,
  "exportedAt": "2026-11-29T18:00:00+08:00",
  "tenant": { "id": "123", "name": "我的家庭" },
  "counts": { "asset_item": 10, "subscription_item": 3 },
  "includesAttachments": false,
  "tables": {
    "asset_item": [ { "...": "..." } ],
    "subscription_item": [ { "...": "..." } ]
  }
}
```

- `id` 建议序列化为字符串，避免前端/其他语言解析 bigint 精度丢失；如果实现成本高，至少保持 Go 原始 int64 并在文档中说明。
- 使用 `json.Encoder` 流式写出；文件名 `fms-backup-<tenant>-<yyyyMMdd-HHmmss>.json`。
- 单表最多 100000 行；超过返回错误，避免内存打爆。

### 7.3 表范围

以当前仓库 `migrations/` 和 `internal/model/models.go` 为准，至少包含：

- 资产：`asset_category`、`asset_location`、`asset_item`、`asset_attachment`
- 订阅：`subscription_item`、`subscription_payment`
- 日常：`note_item`、`calendar_item`、`shopping_item`、`bill_item`、`bill_payment`
- 经营：`relay_recharge`、`site_revenue`、`site_checkin_reward`、`site_operating_cost`、`relay_platform_inventory`
- 健康：`medical_member`、`medical_visit`、`medical_expense`、`medical_body_goal`、`medical_body_log`
- 字典：`sys_dict_item`
- 成员与角色：`sys_user_tenant`、`sys_user_tenant_role`、`sys_role`、`sys_role_permission`
- 用户：`sys_user` 只导出白名单字段：`id`、`username`、`nickname`、`real_name`、`phone`、`email`、`gender`、`status`、`avatar`、`create_time`；**绝不导出 password、pwd_update_time、last_login_ip、is_platform_admin**。
- 如果 01 提醒中心已完成，包含 `sys_custom_reminder`；`sys_inbox_notification` 属于可丢弃数据，可不导出。

排除：`sys_mail_config`、`sys_notification_config`、`sys_notification_rule`、`relay_sync_config`、`sys_operation_log`、`sys_login_log`、`sys_tenant_invite`、`sys_permission`、`sys_tenant` 中的敏感字段。

- 备份查询必须显式按 `tenant_id` 过滤，包含逻辑删除行（保留 `deleted` 字段），不要依赖 GORM 自动 scope 的默认 `deleted=0`。
- 附件只导出 `asset_attachment` 元数据；在 `includesAttachments: false` 中明确说明二进制未包含。

## 8. 前端

### 8.1 资产页

- 工具栏增加“导入”“导出”按钮，按权限显示。
- 导入 `Dialog`：
  - “下载模板”（xlsx/csv 两个选项）。
  - 文件选择/拖拽，显示文件名和大小。
  - 导入模式：跳过错误行 / 严格模式（`Select`）。
  - 上传后展示结果：总数、成功、跳过、失败；错误表格显示行号和消息（最多滚动查看 100 条）。
  - 导入成功后失效 `["assets"]`、`["asset-stats"]`、`["overview"]`。
- 导出按钮：按当前筛选条件导出；格式选择 xlsx/csv；下载时显示 loading，成功后 toast。

### 8.2 设置页“数据管理”

- 增加一张“数据管理”卡片：
  - “导出全量备份（JSON）”按钮，仅 `system:backup:export` 可见；点击后下载，toast 提示。
  - 各模块导出快捷入口（资产/订阅/账单/就诊/笔记），按权限显示。
  - 说明文字：备份不含附件二进制、不含密码和密钥；恢复需人工处理。
- 不要新建独立页面，放在现有设置页。

### 8.3 下载实现

- 新增 `web/src/lib/download.ts`：
  - 使用现有 axios 实例或 `api` 的 `responseType: "blob"`。
  - 从 `Content-Disposition` 解析文件名；解析失败用默认名。
  - 创建 object URL 触发下载并释放。
  - 后端返回 JSON 错误但响应是 blob 时，要读取文本并 toast 错误。
- 上传用 `FormData`，不要手动设置 `Content-Type`（浏览器自动带 boundary）。

## 9. 验收标准

1. 下载模板 → 填写 → 导入，成功数据出现在资产列表，分类/位置正确匹配，初始入库流水存在。
2. 错误行（缺名称、非法日期、负数量、重复编码）在 `skip`/`strict` 下行为符合定义；错误行号准确。
3. 五个模块导出均能按筛选条件下载；CSV 中文在 Excel 中正常；xlsx 可打开。
4. 全量备份 JSON 结构正确、按租户隔离、包含逻辑删除行、不包含 password/token/日志；附件说明为 false。
5. 无权限用户看不到导入/导出/备份按钮，直接调接口返回 403。
6. `go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build` 全部通过，并补充 CSV/XLSX 解析、导入校验、备份脱敏的单元测试。
