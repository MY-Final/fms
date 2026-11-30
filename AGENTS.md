# fms-go 开发规范（AGENTS.md）

本仓库为个人/家庭资产与综合管理平台（Go + Gin + GORM + MySQL 8 + Redis + React/Vite/shadcn-ui）。所有 AI 助手与开发者修改代码时须遵守以下约定。

---

## 1. 前端规范（`web/`）

### 1.1 必须使用项目内置的 shadcn/ui 与共享组件
- **禁止使用原生浏览器控件替代 UI 组件**：
  - 日期/时间选择：禁止 `<input type="date">` / `<input type="datetime-local">`，必须使用 `web/src/components/shared/date-picker.tsx` 中的 `DatePicker`（或同文件内时间选择器）。
  - 下拉选择：禁止原生 `<select>`，必须使用 `@/components/ui/select`（表单栅格中的 `SelectTrigger` 需加 `className="w-full"` 以对齐输入框宽度）。
  - 确认弹窗：禁止 `window.confirm` / `alert`，必须使用 `@/components/shared/confirm-dialog` 的 `useConfirm()`。
  - 消息提示：使用 `sonner` 的 `toast`。
- **优先复用 `web/src/components/shared/`**：
  - 页面头部：`PageHeader`
  - 顶部统计条：`SummaryStrip`
  - 空状态：`EmptyState`
  - 搜索框：`SearchInput`
  - 分页：`TablePagination`
  - 详情/固定高度弹窗：`DetailDialog`（`detail` / `md` / `command` 预设）
- **弹窗尺寸统一**（避免同一类弹窗大小不一、切换内容时跳动）：
  - 宽度只用刻度值 `sm:max-w-md | lg | xl | 2xl | 3xl | 4xl | 5xl`，禁止任意像素值（如 `sm:max-w-[440px]`），且必须带 `sm:` 前缀，否则窄屏行为会和其他弹窗不一致。
  - 高度：短表单用内容高度，长表单加 `max-h-[calc(100dvh-2rem)] overflow-y-auto`；详情、多标签等需要固定高度的弹窗一律用 `DetailDialog` 的尺寸预设，不要手写 `h-[80vh]`。
  - 高度单位统一 `dvh`，禁止 `vh`（移动端地址栏会导致溢出）。
- **基础组件目录**：`web/src/components/ui/`（`Button`、`Card`、`Dialog`、`Input`、`Label`、`Select`、`Switch`、`Table`、`Badge`、`Tabs`、`Textarea` 等）。
- **图标**：统一使用 `lucide-react`。

### 1.2 数据请求与状态
- API 封装放在 `web/src/api/*.ts`，类型放在对应文件或 `web/src/types/api.ts`。
- 服务端状态统一使用 `@tanstack/react-query`，变更后失效对应 `queryKey`。
- 菜单与路由权限分别维护在 `web/src/lib/constants.ts`（`navGroups`）与 `web/src/App.tsx`。

---

## 2. 后端与数据库规范（`internal/`、`migrations/`）

### 2.1 数据库与迁移
- **SQL 迁移是唯一事实来源**（`migrations/V{N}__*.sql`），**禁止使用 GORM `AutoMigrate`**。
- 新增业务表必须包含：`id bigint`（雪花 ID）、`tenant_id bigint`（多租户表）、`create_by`/`create_time`/`update_by`/`update_time`/`deleted`。
- 金额与数量统一使用 `decimal(12,2)` / `decimal(12,3)` 与 `github.com/shopspring/decimal`。
- 新增模型集中放在 `internal/model/models.go`；若含 `deleted` 字段，必须在 `internal/platform/db/db.go` 的 `SoftDeleteTables` 中注册；若无 `tenant_id` 字段，必须在 `IgnoreTables` 中注册。
- 迁移脚本中的权限点与初始数据 ID 使用 `UUID_SHORT()`，避免固定数字 ID 冲突。

### 2.2 权限、错误码与响应格式
- 路由权限使用 `cauth.RequirePermission(gdb, "module:resource:action")`。
- 业务错误统一定义在 `internal/common/errors/errors.go`，通过 `appErrors.New(...)` 返回、`api.Fail(c, err)` 输出；成功响应使用 `api.OK(c, data)`。
- 写操作审计由 `internal/system/operation_log.go` 自动记录，新增路由前缀时同步在 `moduleName` 补充中文模块名。

---

## 3. 提交前验证

- 数据库迁移：`migrations/V{N}__*.sql` 需在本地通过 `go run ./cmd/api migrate` 实际执行验证；UI 交互与样式需在本地浏览器确认。
- 代码编译、静态检查与单元测试（`go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build`）可由 Gitea Actions CI Runner 在推送后自动执行；若有报错再针对性修复。本地亦可视需要提前运行。
- 未经用户明确允许，不修改用户工作区中已有的未提交文件。
