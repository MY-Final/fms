# FMS Go

由旧 Java / Spring Boot 后端（`D:\SelfSpace\fms`）1:1 迁移而来的 Go 服务，仓库内含配套的 React + shadcn/ui 前端（`web/`）。

## 技术栈

- Go 1.26+ / Gin
- GORM + MySQL 8
- Redis（不透明 token、验证码、登录失败计数、通知去重）
- shopspring/decimal（金额/数量/汇率，禁止 float64）
- minio-go v7（`StoragePort` 抽象，可扩展本地/OSS）
- golang-migrate 风格的自研 Flyway 兼容迁移器（复用 V1 起的全部脚本与 `flyway_schema_history`）

## 快速开始

```bash
cp .env.example .env
# 修改 MySQL / Redis / MinIO 配置
make migrate     # 新建库：按版本号顺序执行全部迁移；已有库：自动 baseline 到 V10
make run         # http://localhost:8080
```

默认管理员：`admin / Admin@123`（来自 V1 种子数据，请登录后立即修改）。

前端只需要设置一个环境变量（默认走 Vite 代理到 `http://localhost:8080`）：

```bash
# web/.env.local
VITE_API_BASE=/api/v1
```

所有接口路径、字段名、错误码、分页结构、ID/金额/时间序列化规则保持不变。

## 环境变量

完整列表见 `.env.example`。最常用：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `APP_ENV` | `dev` | `dev` 开启 Gin debug，其他值为 release |
| `PORT` | `8080` | HTTP 端口 |
| `MYSQL_HOST/PORT/USER/PASSWORD/DATABASE` | `127.0.0.1:3306 root/root fms` | MySQL 8 |
| `REDIS_HOST/PORT/DB` | `127.0.0.1:6379 db=1` | Redis |
| `FMS_CORS_ORIGIN` | `http://localhost:5173` | 允许的前端 Origin |
| `FMS_STORAGE_PROVIDER` | `MINIO` | 当前只实现 MinIO |
| `FMS_STORAGE_MINIO_ENDPOINT/ACCESS_KEY/SECRET_KEY/BUCKET` | 空 | MinIO；凭证为空时附件接口返回 2908，但服务照常启动 |
| `SNOWFLAKE_WORKER_ID/DATACENTER_ID` | `1/1` | 多实例部署必须每个实例不同 |
| `MIGRATIONS_DIR` | `migrations` | 迁移脚本目录 |
| `LOG_RETENTION_DAYS` | `0` | 操作/登录日志保留天数，`0` 表示不自动清理；每天 03:30 执行 |
| `RECYCLE_RETENTION_DAYS` | `0` | 回收站保留天数，`0` 表示不自动清理；每天 03:30 彻底删除超期记录 |

## 数据库迁移

- 新库：按 `V1__baseline.sql`、`V2__notes_calendar.sql` … 的版本号顺序执行全部迁移，保留全部种子数据。
- 已有库（表已存在但 `flyway_schema_history` 为空）：自动写入 baseline V10，**不会重复执行 V1-V10**。
- 已有库已有 Flyway 历史：按历史继续，缺失版本自动补齐；已执行脚本的 checksum 不一致会直接报错。
- 以后新增迁移取 `migrations/` 当前最大版本号 +1（当前为 `V22__data_transfer.sql`，下一个即 `V23__xxx.sql`），禁止修改已执行脚本。
- 迁移器使用 MySQL `GET_LOCK('fms:migrate')` 串行化，支持多实例同时启动。

```bash
# 只执行迁移后退出
go run ./cmd/api migrate
```

## 测试

```bash
make test                 # 单元测试 + 契约测试
make integration-test     # 真实 MySQL（默认 127.0.0.1 root/root，库 fms_go_it）
go vet ./...
```

集成测试会重建 `fms_go_it` 数据库，不会碰生产库；可通过 `IT_MYSQL_*` 覆盖连接信息。集成测试覆盖：

- 租户自动注入、A/B 租户隔离、缺租户 2202、`ignore` 跨租户
- 逻辑删除 scope
- OWNER / VIEWER 权限矩阵与 SELF 数据范围

## 目录结构

```
cmd/api                 启动入口（HTTP + 定时任务 + 优雅退出）
internal/common         统一响应、错误码、ID/Decimal/时间、auth、trace、tenant scope
internal/common/search      全局搜索条目结构
internal/common/timeline    跨模块日程联动的事件结构
internal/platform       MySQL / Redis / MinIO / Resend
internal/model          全部 GORM 模型（集中定义，配合 SoftDeleteTables / IgnoreTables）
internal/auth           登录、切租户、注册、找回密码、邀请接受
internal/tenant         成员、角色、邀请、租户初始化
internal/asset          资产、分类、位置、流水、附件、分片上传
internal/subscription   订阅、缴费、汇率、统计
internal/note           笔记
internal/calendar       日程、任务、跨模块日程联动聚合
internal/shopping       购物/补货清单
internal/bill           周期账单/缴费
internal/medical        就诊、用药/体检记录、医疗费用
internal/relay          中转充值台账
internal/dict           租户字典
internal/system         邮件、站内通知与自定义提醒、回收站、导入导出/全量备份、审计日志、健康检查
internal/globalsearch   全局搜索（资产/笔记/订阅/账单/就诊）
migrations              Flyway 兼容迁移脚本（V1-V22）
docs/                   兼容清单、旧仓库契约基线、功能提示词（`prompts/`）
test/integration        集成测试（build tag: integration）
web                     React 19 + shadcn/ui 前端
```

## 行为约定

- 统一响应 `code/message/data/timestamp/traceId`，响应头 `X-Trace-Id` 与响应体 `traceId` 一致。
- 未登录 HTTP 401 + 1001；无权限 HTTP 403 + 1002；路由不存在 HTTP 404 + 404；其他错误 HTTP 200 + 业务码。
- 雪花 ID 的 JSON 形式为字符串；金额/数量/汇率为 JSON number；时间 `yyyy-MM-dd HH:mm:ss`，日期 `yyyy-MM-dd`。
- 空列表返回 `[]`；可空字段保留字段名并返回 `null`。
- 多租户由 GORM callback 统一注入 `tenant_id`，业务代码不手写租户条件；无租户上下文返回 2202。
- 密码/API Key/Gotify Token/验证码不会写入日志或操作日志摘要。
- 邮件关闭时注册/找回密码验证码只写日志，开发流程可继续。

## 前端

`web/` 是全新的 React 前端，替换旧 Vue 应用但完全复用 `/api/v1` 契约。

- 技术栈：Vite 8、React 19、TypeScript 6、React Router 7、TanStack Query 5、Tailwind CSS 4、Radix UI、shadcn 风格组件、Recharts、sonner。
- 页面：登录/注册/邀请/找回密码、空间选择、概览（含未来 7 天待关注）、资产（含分类位置、流水、附件分片上传）、订阅与缴费、记事本、日程（业务事件联动）、日程任务、购物清单、周期账单、医疗就诊、中转充值、通知中心、回收站、成员/角色/邀请、字典、邮件与通知设置、数据管理（导入导出/全量备份）、操作/登录日志；全局搜索通过命令面板（⌘/Ctrl+K）触发。
- 权限：导航和操作按钮按后端返回的权限码隐藏；401 自动跳登录，403 显示后端消息；所有写操作成功后失效相关查询。
- 数据规则与后端一致：ID 为字符串、金额/数量/汇率为 number、日期 `yyyy-MM-dd`、时间 `yyyy-MM-dd HH:mm:ss`。

```bash
cd web
pnpm install
pnpm dev        # http://localhost:5173，/api 代理到 localhost:8080
pnpm build      # tsc -b && vite build
pnpm preview    # 构建产物预览
```

生产部署时把 `dist/` 交给 Nginx 等静态服务器，并将 `/api/v1` 反向代理到 Go 服务；也可以直接把 `VITE_API_BASE` 设为完整后端地址后重新构建。

## 日程联动

日历页不只显示自己建的日程/任务，还会把各模块带日期的事件聚合到一起：

- 接口：`GET /api/v1/calendar/timeline?startDate=&endDate=`（复用 `calendar:item:query` 权限）。
- 覆盖：医疗（就诊/复诊/体重记录/身材目标/家庭成员生日）、会员订阅（到期/续费缴费）、周期账单（应还/已还款）、中转充值（充值/结算）、站点经营（收入到账/签到奖励/成本缴费/成本到期）、资产（购入/保修到期/权益到期）、购物清单（已购买/已入库）。
- 实现：`internal/common/timeline` 定义统一事件结构，各模块在 `internal/<module>/timeline.go` 里实现 Collector，`internal/calendar/timeline.go` 聚合。**纯读取、不写库、不需要迁移**，源数据删除后日历上自动消失。
- 权限：每个模块按自己的查询权限单独校验，没有权限的模块直接不返回，不会越权看到数据；医疗就诊 additionally 沿用原有的隐私隔离规则。
- 前端：日历月视图与当日详情合并展示，可按模块筛选，事件可跳转来源页面，也可一键「转为日程/任务」（标题、日期、颜色预填，保存后就是普通日程条目）。概览页另有「未来 7 天待关注」卡片。
- 限制：单次查询跨度不超过一年，聚合结果上限 1000 条，每个模块单次最多 300 条。
- 到期/应还前的多渠道提醒沿用通知中心（`NotifyDailyReminders`，每天 09:00，提前天数在通知设置里配置），不需要额外开发。

## 全局搜索

命令面板（⌘/Ctrl+K）支持跨模块搜索，按模块分组展示并给出跳转链接。

- 覆盖 11 个模块：资产、笔记、订阅、账单、就诊、中转充值、站点收入、签到奖励、运营成本、购物清单、日程任务。
- 每个模块按自己的查询权限单独校验，没有权限的模块直接不参与搜索。
- 后端接口 `GET /api/v1/search?keyword=&limit=`，各模块在 `internal/<module>/search.go` 实现 `Search`，由 `internal/globalsearch` 聚合。
- 前端点击结果跳转到对应模块并带上 `?q=关键词`，目标页面会自动回填搜索框。

## 备份与恢复

- 导出：`POST /api/v1/system/backup/export`（权限 `system:backup:export`），输出当前空间全部业务表的 JSON，含软删除记录，不含附件二进制、密码、Token、密钥与日志。
- 恢复：`POST /api/v1/system/backup/import`（权限 `system:backup:import`，仅 OWNER 默认持有），上传该 JSON 即可回灌。
  - 只允许导入到**没有任何业务数据的空间**，避免覆盖现有数据。
  - 恢复会保留原始 ID，且 `tenant_id` / `create_by` / `update_by` 重写为当前空间与导入人；跨表引用（分类、位置、成员等）仍然有效。
  - 因为 ID 全局唯一，同一份备份**只能恢复一次**，也不能用来复制空间——这是为灾难恢复设计的。
  - 身份类数据（`sys_user`、`sys_role`、成员关系）与字典不在恢复范围内：成员通过邀请重建，字典已由新空间自动初始化。

## 前端联调检查

1. 启动 MySQL / Redis / MinIO，执行 `make migrate && make run`。
2. `cd web && pnpm dev`，确认 `/api` 代理指向 `http://localhost:8080`。
3. 用 `admin / Admin@123` 登录；逐个打开上述页面，检查列表、表单、权限隐藏、邀请链接与附件上传。
4. 浏览器 Network 里检查：ID 是字符串、金额是数字、时间格式、分页字段、401/403 行为与旧后端一致。

## 已知差异

- 旧后端未运行，`docs/legacy/openapi.json` 未能抓取；契约由 Controller / DTO / VO / 前端类型交叉核对。
- 全天日程在服务端按需求归零到 `00:00:00` / `23:59:59`（旧 Service 未显式处理，前端无感知）。
- 内置字典项沿用旧行为：可改名称/颜色/排序/状态，只禁止删除（与旧前端文案一致）。
- 旧后端没有平台 Controller、资产导入导出 Controller；这些能力（含全量备份、回收站、通知中心、全局搜索）为后续新增，不属于 1:1 迁移范围。
