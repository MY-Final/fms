# 提示词 04：全局搜索（资产 / 笔记 / 订阅 / 账单 / 就诊）

你是资深全栈工程师，在 `D:\SelfSpace\fms-go` 仓库内实施功能。项目是 Go 1.26 + Gin + GORM + MySQL 8 + Redis 后端，React 19 + Vite + TypeScript + shadcn/ui 前端。

## 0. 开工前必须做

1. 阅读 `AGENTS.md`、`README.md`，以及 `web/src/components/layout/command-palette.tsx`、`internal/common/auth/middleware.go`、`internal/common/scope/scope.go`、`internal/asset/item_service.go`、`internal/subscription/item_service.go`、`internal/note/note.go`、`internal/bill/bill.go`、`internal/medical/visit.go`。
2. 先输出简短实施计划：接口、各模块 Search 方法、权限/数据范围、前端合并方式，然后再动手。
3. 本功能不需要迁移和权限点；如果确实要加，迁移号取 `migrations/` 当前最大 V 号 +1，禁止修改已执行脚本。
4. 沿用现有 `api.OK`/`api.Fail`、`cauth`、`scope`、前端 shared 组件约定。
5. 完成后必须通过：`go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build`。

## 1. 现状

- 顶部已有 `Ctrl/Cmd + K` 命令面板：只搜索导航、快捷新建和主题切换，不搜业务数据。
- 各模块已有自己的关键词查询和权限/数据范围逻辑：
  - 资产：`ItemService.scoped`，支持拼音/首字母。
  - 订阅：`ItemService.scoped`，SELF 范围。
  - 笔记：租户内查询，无 SELF 限制。
  - 账单：租户内查询，无 SELF 限制。
  - 就诊：`applyPrivacyFilter`，处理 FAMILY/PRIVATE 和绑定成员。
- 权限中间件有 `cauth.LoadPermissionSet(ctx, gdb, session)`，可一次性加载权限集合。

## 2. 目标

1. 后端提供统一搜索接口，一次返回资产、笔记、订阅、账单、就诊的分组结果。
2. 严格复用各模块现有权限和数据范围：没权限的模块直接跳过；资产/订阅的 SELF 范围、就诊的隐私过滤必须生效。
3. 前端扩展现有 `Ctrl/Cmd + K` 命令面板：输入关键词后展示业务搜索结果，点击跳转对应模块并尽量打开详情。
4. 结果按模块分组，每组默认最多 5 条，总响应控制在合理大小。

## 3. 非目标

- 不引入 Elasticsearch/Meilisearch/全文索引；就用 MySQL `LIKE` + 现有索引，个人数据量足够。
- 不做搜索历史、热门搜索、搜索建议、拼写纠错。
- 不做独立搜索页；命令面板就是全局搜索入口。
- 不搜索经营、购物、日程、健康档案等未列出的模块；架构留扩展点即可。
- 不做结果高亮（可选，成本高就不做）。

## 4. 后端

### 4.1 共享结果类型

新增 `internal/common/search/search.go`：

```go
package search

import "fms-go/internal/common/api"

type Item struct {
    Module      string `json:"module"`      // asset / note / subscription / bill / medical
    ModuleLabel string `json:"moduleLabel"` // 资产 / 笔记 / 订阅 / 账单 / 就诊
    ID          api.ID `json:"id"`
    Title       string `json:"title"`
    Subtitle    string `json:"subtitle,omitempty"`
    URL         string `json:"url"`         // 前端跳转地址
}
```

### 4.2 各模块增加 Search 方法

在每个模块自己的 service 中实现，复用现有 scoped/隐私逻辑，不要在新包里复制一套权限判断。

- `asset.ItemService.Search(ctx, keyword string, limit int, session *cauth.Session) ([]search.Item, error)`
  - 基于 `s.scoped(ctx, session)`。
  - 匹配：`name`、`brand`、`model`、`spec`、`asset_code`、`sn`、`barcode`、`search_pinyin`、`search_initials`。
  - 排序：`update_time DESC`，`LIMIT limit`。
  - URL：`/assets?detail=<id>`（资产页已支持 `detail` 参数）。
  - Subtitle 示例：`品牌 · 型号 · 状态`。
- `note.Service.Search(...)`
  - 租户内查询 `note_item`。
  - 匹配：`title`、`content`；只返回标题，不要返回大段内容。
  - URL：`/notes?detail=<id>`；如果笔记页暂不支持 detail，用 `/notes?q=<urlencoded title>`。
- `subscription.ItemService.Search(...)`
  - 基于 `s.scoped(ctx, session)`。
  - 匹配：`name`、`vendor`、`plan`、`account_label`、`owner_name`、`tags`。
  - URL：`/subscriptions?detail=<id>`；不支持就 `/subscriptions?q=<title>`。
- `bill.Service.Search(...)`
  - 租户内查询 `bill_item`。
  - 匹配：`name`、`remark`。
  - URL：`/bills?detail=<id>`；不支持就 `/bills?q=<title>`。
- `medical.VisitService.Search(...)`
  - 基于现有 `applyPrivacyFilter`。
  - 匹配：`hospital`、`department`、`doctor`、`diagnosis`。
  - 关联 `medical_member` 拿成员姓名；Subtitle 示例：`成员 · 2026-11-29 · 科室`。
  - URL：`/medical/visits?detail=<id>`；不支持就 `/medical/visits?q=<title>`。

通用要求：

- `keyword` 先 `TrimSpace`，空返回空数组。
- `limit` 默认 5，最大 10。
- LIKE 查询对 `%`、`_`、`\` 做转义，避免用户输入变成通配符。
- 各方法只返回与当前用户权限/数据范围一致的记录；不要为了搜索绕过 `scope.SelfOnly` 或就诊隐私过滤。
- 单条 SQL 只查需要的列，不要 `SELECT *` 拉大字段（笔记 content 除外，只用于匹配）。

### 4.3 聚合接口

新增 `internal/globalsearch/service.go` + `handler.go`（不要叫 `internal/search`，避免和共享类型包 `internal/common/search` 同名混淆）：

- `GET /api/v1/search?keyword=&limit=5`
- 需要登录，无额外权限点。
- Handler：
  1. `keyword` 为空返回 `{keyword:"", groups:[], total:0}`。
  2. `perms, err := cauth.LoadPermissionSet(ctx, db, session)` 一次加载。
  3. 按权限决定是否调用：
     - `asset:item:query`
     - `note:item:query`
     - `subscription:item:query`
     - `bill:item:query`
     - `medical:visit:query`
  4. 可以顺序调用；如果延迟明显，再用 goroutine 并行，不要引入重依赖。
  5. 组装分组，空组不返回；`total` 为所有结果数。
- 返回：
  ```json
  {
    "keyword": "iphone",
    "total": 3,
    "groups": [
      {
        "module": "asset",
        "label": "资产",
        "items": [
          { "id": "123", "title": "iPhone 15", "subtitle": "Apple · 256G · 在用", "url": "/assets?detail=123" }
        ]
      }
    ]
  }
  ```
- 在 `cmd/api/main.go` 构造并注册，保持现有依赖注入风格。
- 错误只记录日志，不把 SQL 错误暴露给前端；单个模块查询失败时跳过该模块，不要整次搜索 500（除非全部失败）。

## 5. 前端

### 5.1 API

新增 `web/src/api/search.ts`：

```ts
export type SearchItem = { id: string; title: string; subtitle?: string; url: string }
export type SearchGroup = { module: string; label: string; items: SearchItem[] }
export type SearchResult = { keyword: string; total: number; groups: SearchGroup[] }
export function globalSearch(keyword: string, limit = 5) { ... }
```

### 5.2 扩展命令面板

修改 `web/src/components/layout/command-palette.tsx`，不要新建页面：

- 保留现有快捷新建、导航、主题切换。
- 输入非空时，防抖 250ms 调用 `globalSearch`；用 `useQuery` 或 `useEffect + AbortController` 均可。
- 查询 key 例如 `["global-search", debouncedQuery]`，`enabled: open && debouncedQuery.trim().length > 0`，`staleTime: 10_000`。
- 远程结果按模块分组，映射成现有 `CommandItem`：
  - group 用 `资产`/`笔记`/`订阅`/`账单`/`就诊`。
  - icon 用 `Box`、`NotebookPen`、`CreditCard`、`Wallet`、`Stethoscope`。
  - hint 显示 `subtitle`。
  - onSelect 执行 `navigate(item.url)`。
- 展示顺序建议：快捷操作 → 业务搜索结果 → 导航 → 主题。
- 查询为空时只展示本地项；查询非空时，本地项继续按现有逻辑过滤，远程结果追加。
- 加载中显示一行“搜索中…”；无结果显示“没有找到相关记录”。
- 保持现有键盘上下/回车/ESC 行为；`activeIndex` 要覆盖合并后的列表。
- 远程请求失败时静默降级为本地搜索，不要弹多个 toast。

### 5.3 详情跳转

- 资产：直接复用 `?detail=<id>`。
- 笔记/订阅/账单/就诊：优先在页面初始化时读取 `?detail=<id>`，打开现有详情/编辑弹窗；如果页面改造成本高，至少读取 `?q=<title>` 填入搜索框并过滤。
- 不要为了搜索重构这些页面；改动控制在“读取 query 参数 → 设置现有状态”的范围内。

## 6. 验收标准

1. `Ctrl/Cmd + K` 输入资产名称/品牌/拼音/SN，能出现资产结果；点击打开资产详情。
2. 输入笔记标题、订阅名称、账单名称、医院/诊断，分别出现对应结果；点击能到对应模块并尽量打开详情。
3. 无 `medical:visit:query` 的用户不会看到就诊结果；无 `asset:item:query` 不会看到资产结果；接口层面同样过滤。
4. SELF 数据范围的成员只能搜到自己范围内的资产/订阅；就诊 PRIVATE 记录不会被其他成员搜到。
5. 空关键词不请求后端；输入 `%`/`_` 不会把全表搜出来；每组最多 5 条。
6. 跨租户不可见。
7. `go vet ./...`、`go test ./...`、`cd web && pnpm lint && pnpm build` 全部通过，并补充权限过滤、租户隔离、SELF 范围、LIKE 转义的测试。
