# FMS 开发规范（AI 协作必读）

> 本文件是项目的"单一事实来源"。AI 生成任何代码前先读这里；与本文件冲突的实现一律视为 bug。
> 表结构变更以 `docs/db/schema.sql` 为准。

## 1. 项目定位

个人/家庭资产管理系统（3C、食品、日用等），支持多租户（一个租户 = 一个数据空间）与多用户协作。

技术栈（版本以 `pom.xml` 为准）：

| 项 | 选型 |
|---|---|
| 运行时 | Java 17 |
| 框架 | Spring Boot 3.2.12 |
| 持久层 | MyBatis-Plus 3.5.15 + MySQL 8.0 |
| 连接池 | Druid 1.2.20 |
| 鉴权 | Sa-Token（`sa-token-spring-boot3-starter`） |
| 对象存储 | MinIO 8.5.17（`StoragePort` 策略，后续可加本地/OSS） |
| 密码 | BCrypt（`$2a$` 密文） |
| 构建 | Maven（`mvnw`） |

## 2. 目录与包结构

```
src/main/java/com/myfinal/fms
├─ FmsApplication.java
├─ common
│  ├─ api         ApiResult / PageResult / PageQuery / ErrorCode / BizException / GlobalExceptionHandler / TraceIdFilter / TraceIdAdvice
│  ├─ controller  HealthController 等与业务无关的通用接口
│  ├─ entity      BaseEntity（审计字段基类）
│  ├─ config      MybatisPlusConfig / SaTokenConfig / JacksonConfig / TenantProperties
│  ├─ handler     MyMetaObjectHandler（审计填充） / FmsTenantLineHandler（租户 SQL 注入）
│  ├─ mail        MailPort / MailDispatcher / ResendMailClient / MailConfigSnapshot
│  ├─ storage     StoragePort / StorageManager / MinioStorageAdapter / StorageProperties
│  ├─ util        RequestUtils（客户端 IP 等）
│  ├─ security    StpInterfaceImpl（Sa-Token 权限来源）
│  ├─ context     LoginContext（当前登录态/租户） / TenantContext
├─ system        sys_* 表相关：controller / service(+impl) / mapper / entity / dto / vo / enums
├─ asset         asset_* 表相关：同上
├─ subscription  subscription_* 表相关：同上
├─ bill          周期账单 / 缴费
├─ shopping      购物 / 补货清单
├─ note / calendar
└─ relay         中转站进货充值台账
```

- 按**业务模块**分包，模块内再分层；禁止按"全局 controller/service"横切分层。
- Mapper XML 放 `src/main/resources/mapper/{module}/XxxMapper.xml`。
- 建表/改表 SQL 放 `docs/db/schema.sql`（后续引入 Flyway 后迁到 `db/migration`）。

## 3. 数据库规范

### 3.1 通用字段（所有业务表必须一致）

| 列 | 类型 | 说明 |
|---|---|---|
| `id` | `bigint` | 雪花ID，应用层生成 |
| `tenant_id` | `bigint` | 租户ID，由多租户插件自动注入 |
| `create_by` | `bigint` | 创建人用户ID，0=系统 |
| `create_time` | `datetime(3)` | 创建时间 |
| `update_by` | `bigint` | 更新人用户ID |
| `update_time` | `datetime(3)` | 更新时间 |
| `deleted` | `tinyint` | 逻辑删除 0/1 |
| `version` | `int` | 乐观锁，仅并发敏感表（如 `asset_item`） |
| `remark` | `varchar(500)` | 备注 |

例外：流水表（`asset_stock_log`、`sys_login_log`）只保留 `create_by/create_time`，只增不改不删。

### 3.2 命名

- 表名：`模块前缀_单数名词`，小写下划线。`sys_user`、`asset_item`。
- 列名：小写下划线；布尔/状态用 `status` / `deleted` / `is_xxx`（0/1）。
- 索引/唯一键：`idx_{列}` / `uk_{语义}`，长度不超过 64 字符。
- Java 类：表名去前缀转大驼峰，实体不加后缀 —— `sys_user` → `SysUser`，`asset_item` → `AssetItem`。
- DTO：`XxxCreateDTO` / `XxxUpdateDTO` / `XxxQueryDTO`；VO：`XxxVO` / `XxxDetailVO`。
- 枚举：`XxxEnum implements IEnum<String>`，数据库存**大写下划线 code**。
- 权限码：`{模块}:{资源}:{动作}`，如 `asset:item:add`、`system:tenant:member`。

### 3.3 主键

- 一律雪花ID：`bigint` + MyBatis-Plus `IdType.ASSIGN_ID`，全局配置在 `application.yml`。
- **禁止**自增主键、`UUID` 字符串主键、业务字段当主键。
- 多实例部署时需要显式配置 worker-id / datacenter-id，避免雪花ID撞号（单机用默认值即可）。
- 雪花ID超出 JS 安全整数范围，HTTP 响应中的 `Long` 必须序列化为字符串（见 §8）。

### 3.4 金额 / 数量 / 时间

- 金额 `decimal(12,2)` ↔ Java `BigDecimal`；**禁止 double/float**。
- 数量 `decimal(12,3)` ↔ `BigDecimal`（支持 0.5kg 这类）。
- 时间 `datetime(3)` ↔ `LocalDateTime`；日期 `date` ↔ `LocalDate`；时区统一 `Asia/Shanghai`。
- 所有时间字段禁止用字符串存储。

### 3.5 索引 / 唯一键 / 删除

- 索引一律以 `tenant_id` 打头，再跟查询条件列。
- 唯一键只加在"业务编码"类可空列上（`uk_item_code (tenant_id, asset_code)`）；重名校验在应用层用 `deleted = 0` 条件查一次。
- 业务表用逻辑删除（`deleted`）；关系表、流水表物理删除。
- 有唯一键的表（`sys_tenant`、`sys_user`）**不做逻辑删除**，用 `status = 0` 停用。

### 3.6 表清单（v0.17.0，29 张）

| 分组 | 表 | 说明 |
|---|---|---|
| 租户账号 | `sys_tenant` | 租户/数据空间 |
| | `sys_user` | 全局账号（无 tenant_id，可跨租户） |
| | `sys_user_tenant` | 成员关系（账号↔租户），物理删除 |
| | `sys_login_log` | 登录日志，追加写 |
| | `sys_tenant_invite` | 租户邀请码（角色、过期时间、使用次数） |
| 权限 | `sys_permission` | 权限点字典，**全局** |
| | `sys_role` | 角色，**租户级**，内置 4 个 + 自定义 |
| | `sys_role_permission` | 角色↔权限点 |
| | `sys_user_tenant_role` | 成员↔角色（同租户可多角色） |
| 资产 | `asset_category` / `asset_location` | 分类树 / 位置树 |
| | `asset_item` | 资产主表（DURABLE / CONSUMABLE） |
| | `asset_stock_log` | 库存与状态流水，追加写 |
| | `asset_attachment` | 附件 |
| | `asset_upload_session` | 分片上传会话（秒传/断点续传） |
| | `asset_upload_part` | 分片记录，合并后清理 |
| 订阅 | `subscription_item` | 会员订阅主表（周期、价格、汇率、到期日） |
| | `subscription_payment` | 订阅费用记录（原币金额 + 折算 CNY） |
| 协作 | `note_item` | Markdown 笔记（租户级，置顶排序） |
| | `calendar_item` | 日程与任务统一模型（EVENT / TASK） |
| 日常 | `shopping_item` | 购物/补货清单（家庭共享，可关联资产入库） |
| | `bill_item` | 周期账单（水电燃气、物业、房租等） |
| | `bill_payment` | 账单缴费记录，追加写 |
| 经营 | `relay_recharge` | 中转站上游进货充值台账（实付、到账额度、采购成本） |
| 字典 | `sys_dict_item` | 租户级可运营字典（服务商/订阅分类/支付渠道/账单分类） |
| 审计 | `sys_operation_log` | 业务操作日志，追加写 |
| 配置 | `sys_mail_config` | 全局邮件服务配置（Resend，固定一条） |
| | `sys_notification_config` | 通知提醒全局配置（邮件/Gotify） |
| | `sys_notification_rule` | 事件 × 通道订阅开关 |

内置角色：`OWNER` 所有者（全部权限）、`ADMIN` 管理员（除角色管理、租户信息修改）、`MEMBER` 成员（资产/订阅增改 + 流水与费用登记 + 购物清单 + 账单缴费 + 中转充值登记 + 字典只读）、`VIEWER` 只读。

### 3.6.1 SQL 变更流程

1. 版本管理由 Flyway 负责，脚本目录：`src/main/resources/db/migration/`，命名 `V{序号}__{说明}.sql`。
2. 新环境：启动应用，Flyway 自动执行 `V1__baseline.sql` 初始化全部表和种子数据。
3. 已有环境：Flyway 自动 baseline 到 V1，后续新增 `V2__xxx.sql`、`V3__xxx.sql`；不要修改已执行的版本文件。
4. `docs/db/schema.sql` 作为结构参考需要同步更新；新增迁移脚本必须幂等，只写增量。
5. 同步实体、Mapper、DTO/VO，并把变更说明写进本次提交信息。

## 4. 多租户

- 已启用 MyBatis-Plus `TenantLineInnerInterceptor`（`common/config/MybatisPlusConfig`），业务代码**不要手写 `tenant_id` 条件，也不要手动 set**。
- 拦截顺序固定：**租户 → 分页 → 乐观锁**。租户排第一，否则分页的 count SQL 会统计到全部租户。
- 忽略清单（无租户语义的表）：`sys_tenant`、`sys_user`、`sys_user_tenant`、`sys_user_tenant_role`、`sys_role`、`sys_role_permission`、`sys_permission`、`sys_login_log`。
  这些表的查询必须**显式**带 `tenant_id`（见 `AuthMapper`），拦截器不兜底。
- 当前租户来源：`TenantContext.set` 显式值 > 登录态 token 里的 tenantId；两者都没有时，操作 `asset_*` 表会直接抛 `2202`，**绝不退化成全表查询**。
- 跨租户操作（平台管理员）必须显式走 `TenantContext.ignore(...)`（支持嵌套，异常也会恢复）并记审计日志。
- 切换租户 = 注销旧 token + 重新签发绑定新租户的 token，禁止只改 session 里的 tenantId。
- 测试见 `TenantIsolationIT`：插入自动带 tenant_id、租户间不可见、缺租户报错、ignore 可跨租户。
- 数据范围 `SELF`：`system/service/DataScopeService` 解析当前用户角色；租户所有者、平台超管或任一 `ALL` 角色看全部数据，否则只查本人。资产按使用人/创建人，订阅/费用按创建人，笔记/日程按创建人，操作与登录日志按操作人过滤。购物清单和周期账单是家庭共享的，不做 SELF 过滤；但补货建议与入库仍按资产数据权限校验。

## 5. 鉴权与权限（Sa-Token，细粒度 RBAC）

权限模型：`账号 --(成员关系 sys_user_tenant)--> 租户 --(成员角色 sys_user_tenant_role)--> 角色 --(sys_role_permission)--> 权限点`。
详见 `docs/design/multi-tenant.md`。

已实现的接口（`system/controller/AuthController`）：

| 接口 | 说明 |
|---|---|
| `POST /api/v1/auth/login` | 账号密码登录，返回 token + 我加入的租户列表；只有一个租户时自动绑定 |
| `GET /api/v1/auth/tenants` | 我的租户列表（需要登录） |
| `POST /api/v1/auth/tenant/switch` | 校验成员关系/租户状态后**注销旧 token 并重签**，保证一 token 一租户 |
| `GET /api/v1/auth/me` | 当前用户 + 租户 + 角色 + 权限，前端刷新页面时还原 |
| `POST /api/v1/auth/logout` | 注销当前 token |

- `tenantId`、`platformAdmin` 存在 **Token-Session**（`StpUtil.getTokenSession()`），不是 Account-Session：同一账号多端登录时，A 设备在"我家"、B 设备在"爸妈家"不能互相覆盖。
- 未选租户的 token（`needSelectTenant=true`）只能访问 `/api/v1/auth/**`，业务接口会被拦成 `2202 请先选择要进入的空间`。
- 登录失败计数在 Redis：`fms:login:fail:{username}`，15 分钟窗口，5 次锁定（`2104`），登录成功清零。
- 拦截链顺序：登录校验 → `/api/v1/platform/**` 校验平台超管（否则 403）→ 业务接口必须有租户上下文。
- 未登录返回 HTTP 401 + `code=1001`；无权限返回 HTTP 403 + `code=1002`（`NotLoginException` / `NotPermissionException` 已在全局处理器里映射）。
- 后续新增接口时必须：① 在 `sys_permission` 登记权限码（seed 写进 `schema.sql`）② 把权限码分配给相应角色 ③ 接口上标注 `@SaCheckPermission`。

租户内成员/角色接口（`/api/v1/tenant/**`，权限码 `system:member:*` / `system:role:*`）：

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/tenant/members` | `system:member:query` | 成员列表（账号 + 租户内昵称 + 角色） |
| `POST /api/v1/tenant/members` | `system:member:add` | 按账号名添加成员，必须分配至少一个角色 |
| `PUT /api/v1/tenant/members/{userId}/roles` | `system:member:edit` | 全量覆盖成员角色 |
| `DELETE /api/v1/tenant/members/{userId}` | `system:member:delete` | 移除成员（物理删除关系） |
| `GET /api/v1/tenant/roles` | `system:role:query` | 角色列表（含成员数、权限点） |
| `POST /api/v1/tenant/roles` | `system:role:add` | 新建自定义角色 |
| `PUT /api/v1/tenant/roles/{roleId}` | `system:role:edit` | 修改名称/数据范围/权限点 |
| `DELETE /api/v1/tenant/roles/{roleId}` | `system:role:delete` | 删除自定义角色（被占用时拒绝） |
| `GET /api/v1/tenant/permissions` | `system:role:query` | 可分配的权限点字典（不含 `platform:*`） |

成员/角色业务规则（已实现）：

- 租户 ID 一律取 `TenantContext`，**不接收前端传入的 tenantId**；
- `sys_tenant.owner_user_id` 对应的所有者：不能被移除、不能被改角色；
- 不能移除自己（防止把自己锁在门外）；
- `OWNER` 角色不能通过接口分配，所有者身份只由 `owner_user_id` 决定；
- 内置角色（`is_system=1`）只读，不允许改权限或删除；
- 自定义角色被成员占用时不允许删除；
- 平台权限 `platform:*` 永远不出现在可分配字典里，服务端再校验一次；
- 写操作全部 `@Transactional(rollbackFor = Exception.class)`，角色权限采用"全量覆盖"避免增量不一致。

注册 / 找回密码 / 邀请接口：

| 接口 | 权限 | 说明 |
|---|---|---|
| `POST /api/v1/auth/register/code` | 免登录 | 发送注册验证码（邮箱已注册直接报 `2105`） |
| `POST /api/v1/auth/register` | 免登录 | 注册；`inviteCode` 为空则自动建"某某的空间" + 复制 4 个内置角色 |
| `POST /api/v1/auth/password/code` | 免登录 | 发送重置验证码（邮箱不存在也返回成功，防枚举） |
| `POST /api/v1/auth/password/reset` | 免登录 | 重置密码并踢掉该账号全部会话 |
| `GET /api/v1/auth/invites/{code}` | 免登录 | 邀请预览（租户名 + 角色名 + 过期时间） |
| `POST /api/v1/auth/invites/{code}/accept` | 登录 | 已登录账号凭邀请码加入租户 |
| `POST /api/v1/tenant/invites` | `system:member:add` | 创建邀请（角色不可为 OWNER） |
| `GET /api/v1/tenant/invites` | `system:member:query` | 邀请列表 |
| `DELETE /api/v1/tenant/invites/{id}` | `system:member:delete` | 撤销邀请 |

邮件与验证码规则：

- 业务只依赖 `MailPort`；是否真正发送由后台「系统设置 → 邮件服务」的启用开关决定，关闭时验证码只写日志；
- Resend 的 API Key、发件人、域名、限额都存在 `sys_mail_config`，保存后立即生效，不需要改代码或重启；
- API Key 只写不读，接口只返回末四位；操作日志里的 `apiKey` 会自动脱敏；
- Resend 免费额度 100 封/天，限额四层：单邮箱冷却 60s、单邮箱 5 封/天、单 IP 20 封/天、全局 90 封/天；
- 验证码 6 位、10 分钟有效、一次性、错误 5 次作废，存 Redis 不落库；
- 登录支持"用户名或已验证邮箱"，`AuthMapper.selectByAccount` 统一处理；
- 注册、找回密码、邀请相关测试见 `AccountFlowIT`，验证码限额逻辑见 `VerificationCodeServiceTest`。

### 5.1 记事本与日程（协作模块）

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/notes` | `note:item:query` | 笔记分页，支持关键词与置顶筛选 |
| `POST /api/v1/notes` | `note:item:add` | 新建笔记（Markdown 内容） |
| `PUT /api/v1/notes/{id}` | `note:item:edit` | 修改标题/内容/置顶 |
| `DELETE /api/v1/notes/{id}` | `note:item:delete` | 逻辑删除笔记 |
| `GET /api/v1/calendar/items` | `calendar:item:query` | 按日期区间、类型、状态、关键词查询 |
| `POST /api/v1/calendar/items` | `calendar:item:add` | 新建日程或任务 |
| `PUT /api/v1/calendar/items/{id}` | `calendar:item:edit` | 全量修改 |
| `PUT /api/v1/calendar/items/{id}/status` | `calendar:item:edit` | 任务完成/恢复/取消 |
| `DELETE /api/v1/calendar/items/{id}` | `calendar:item:delete` | 逻辑删除 |

业务规则：

- `calendar_item.item_type` 只有 `EVENT`（日程）和 `TASK`（任务），任务复用同一张表与接口；
- `status` 取值 `OPEN` / `DONE` / `CANCELLED`，`priority` 取值 `LOW` / `NORMAL` / `HIGH`，`color` 为 `#RRGGBB`；
- 结束时间不得早于开始时间；全天日程开始时间归零到 `00:00`，结束时间归到 `23:59:59`；
- 笔记和日程都按 `data_scope` 过滤：`SELF` 只看自己创建的，`ALL` / 所有者 / 平台超管看租户全部；
- 测试见 `NoteCalendarIT`。

### 5.2 附件与对象存储

附件统一走 `common/storage/StoragePort`，业务代码禁止直接依赖 MinIO / OSS SDK：

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/asset/attachments` | `asset:attachment:query` | 按 `bizType + bizId` 查询附件 |
| `POST /api/v1/asset/attachments` | `asset:attachment:upload` | multipart 上传单文件（小文件兼容接口） |
| `DELETE /api/v1/asset/attachments/{id}` | `asset:attachment:delete` | 逻辑删除并清理对象 |
| `POST /api/v1/asset/attachments/uploads` | `asset:attachment:upload` | 初始化分片上传：秒传/续传判断 |
| `GET /api/v1/asset/attachments/uploads/{sessionId}` | `asset:attachment:upload` | 查询已上传分片 |
| `PUT /api/v1/asset/attachments/uploads/{sessionId}/parts/{n}` | `asset:attachment:upload` | 上传第 n 个分片 |
| `POST /api/v1/asset/attachments/uploads/{sessionId}/complete` | `asset:attachment:upload` | 合并分片并生成附件 |
| `DELETE /api/v1/asset/attachments/uploads/{sessionId}` | `asset:attachment:upload` | 放弃上传并清理分片 |

规则：

- 写入使用 `fms.storage.provider` 对应策略；读取按 `asset_attachment.storage_provider` 选策略，切换存储后老附件仍可访问；
- 当前支持 MinIO，bucket 默认私有；接口返回 30 分钟预签名 URL，前端不接触密钥；
- 分片上传：默认 5 MB 一片、单文件上限 2 GB；分片对象先独立上传，完成后用 `composeObject` 合并；
- 秒传：客户端算 MD5，服务端命中同租户同 MD5 + 大小且**当前用户可见资产**的附件时直接复制附件记录；
- 断点续传：初始化时按 `create_by + biz + MD5 + size` 复用未完成会话，返回已上传分片；会话默认 24h 过期；
- 秒传会让多条附件共享同一个对象 key，删除附件时必须先检查引用数，还有引用时不能删对象；
- 单文件小接口默认上限 2 GB，但 Spring multipart 单请求限制 20 MB；大文件走分片接口；
- 对象 key 形如 `tenant/{tenantId}/asset_item/{assetId}/{yyyyMM}/{uuid}.{ext}`，分片前缀 `.../uploads/{token}/{n}`；
- 附件权限复用资产数据权限：看不到资产的人也不能查看/删除其附件；
- 本机凭证放 `src/main/resources/application-local.yml`（已 gitignore），生产用 `FMS_STORAGE_MINIO_ACCESS_KEY` / `FMS_STORAGE_MINIO_SECRET_KEY` 环境变量；
- 测试见 `AssetAttachmentServiceImplTest`、`AssetUploadServiceImplTest`、`AttachmentCrudIT`、`AttachmentChunkIT`；真实 MinIO 测试由 `FMS_MINIO_IT=true` 开启。

### 5.3 后台邮件配置

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/system/mail` | `system:mail:config` | 读取配置，API Key 只返回末四位 |
| `PUT /api/v1/system/mail` | `system:mail:config` | 保存 Resend 配置与发送限额 |
| `POST /api/v1/system/mail/test` | `system:mail:config` | 向指定邮箱发送测试邮件 |

- 配置存 `sys_mail_config`（全局单例，id=1），不参与租户隔离，仅 OWNER 有权限；
- API Key 留空表示保留原值，勾选清除才会置空；启用状态下必须存在 Key；
- 保存后 `MailDispatcher` 每次发送重新读取配置，立即生效，无需重启；
- 关闭时验证码只写日志，开发流程不变；测试见 `MailConfigServiceImplTest`、`MailDispatcherTest`。

### 5.4 到期提醒与通知事件

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/system/notifications` | `system:notify:config` | 读取通知配置与事件订阅 |
| `PUT /api/v1/system/notifications` | `system:notify:config` | 保存邮件/Gotify 配置和事件勾选 |
| `POST /api/v1/system/notifications/remind` | `system:notify:config` | 立即执行一次到期检查（忽略当天去重） |
| `POST /api/v1/system/notifications/test/gotify` | `system:notify:config` | 发送 Gotify 测试消息 |

- 通道：`EMAIL`（复用 `sys_mail_config` 的 Resend 配置）和 `GOTIFY`（`POST /message?token=...`）；
- 事件：`USER_REGISTERED` / `PASSWORD_RESET` / `ASSET_EXPIRING` / `SUBSCRIPTION_EXPIRING` / `BILL_DUE`；
- 验证码邮件始终发送给用户，不受事件勾选影响；事件勾选控制的是管理员通知；
- 每天 09:00（可用 `fms.notification.reminder-cron` 调整）检查资产过期、保修到期、订阅到期和周期账单；
- 提醒按事件汇总，同一天同一事件同一通道用 Redis 去重；手动“立即检查”跳过去重；
- 通知失败只记日志，不阻断注册、改密或定时任务；Gotify Token 只写不读并脱敏；
- 多实例部署时 Redis 去重避免重复推送；测试见 `NotificationConfigServiceImplTest`、`NotificationServiceTest`、`GotifyClientTest`。

### 5.5 购物 / 补货清单

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/shopping/items` | `shopping:item:query` | 清单列表，可按状态/关键词/分类筛选 |
| `GET /api/v1/shopping/items/suggestions` | `shopping:item:query` | 消耗品低库存/临期补货建议 |
| `POST /api/v1/shopping/items` | `shopping:item:add` | 新增清单项；补货建议可带 `assetId` |
| `PUT /api/v1/shopping/items/{id}` | `shopping:item:edit` | 修改名称/分类/数量/单位/备注 |
| `PUT /api/v1/shopping/items/{id}/status` | `shopping:item:edit` | 勾选已购 / 恢复待买 |
| `POST /api/v1/shopping/items/{id}/stock-in` | `shopping:item:edit` + `asset:item:edit` | 按关联资产入库并写库存流水 |
| `DELETE /api/v1/shopping/items/{id}` | `shopping:item:delete` | 逻辑删除 |

业务规则：

- 清单是**租户共享**的，不做 `SELF` 过滤；补货建议与入库仍遵守资产数据权限；
- 状态只有 `TODO` / `DONE`，来源 `MANUAL` / `LOW_STOCK` / `EXPIRING`；
- 补货建议只查 `CONSUMABLE` 资产：`quantity <= warn_quantity` 或 7 天内到期；已存在待买项的资产不重复出现；
- 勾选已购只改清单状态，不自动改库存；需要入库时再点「入库」，由 `AssetItemService.restock` 写 `asset_stock_log`；
- 已入库的清单项不能恢复为待买，也不能重复入库；耐用品不允许通过补货入库；
- 测试见 `ShoppingItemIT`。

### 5.6 周期账单 / 缴费

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/bill/items` | `bill:item:query` | 账单列表，可按状态/关键词筛选 |
| `POST /api/v1/bill/items` | `bill:item:add` | 新增账单 |
| `PUT /api/v1/bill/items/{id}` | `bill:item:edit` | 修改账单 |
| `PUT /api/v1/bill/items/{id}/status` | `bill:item:edit` | 暂停 / 恢复 |
| `POST /api/v1/bill/items/{id}/pay` | `bill:payment:add` | 记录缴费，按周期顺延下次到期日 |
| `DELETE /api/v1/bill/items/{id}` | `bill:item:delete` | 逻辑删除账单，保留缴费记录 |
| `GET /api/v1/bill/payments` | `bill:item:query` | 缴费历史，可按账单/关键词筛选 |

业务规则：

- 账单是家庭共享的，不做 `SELF` 过滤；缴费记录追加写，账单删除后仍保留 `bill_name` 快照；
- 周期 `MONTHLY` / `QUARTERLY` / `YEARLY` / `ONCE`；缴费后按当前到期日顺延，一次性账单缴费后变为 `FINISHED`；
- 账单金额是预计/上次金额，缴费时可以改，实际金额写入 `bill_payment` 并回填到账单作为下次默认值；
- 暂停的账单不提醒、不能缴费；恢复后按原到期日继续；
- 缴费方式复用 `payment_channel` 字典，账单分类使用 `bill_category` 字典，两者都在「字典管理」维护；
- 每天 09:00 检查 `ACTIVE` 账单，按账单自己的 `remind_days` 提前提醒，事件 `BILL_DUE`，同一天去重；
- 测试见 `BillCrudIT`。

### 5.7 订阅汇率与手续费

- 汇率是**手动维护**的：订阅和每条缴费记录都存 `exchange_rate`（4 位小数），默认 USD→CNY 参考值为 `6.7`，以表单实际填写为准；
- `amount_cny = 原币金额 × exchange_rate + fee`，手续费 `fee` 以 **CNY** 计，按每次缴费收取；
- 月均 CNY = `(原币金额 × exchange_rate + fee) ÷ 周期月数`，年化 = 月均 × 12；均含手续费；
- 每条缴费记录保存自己的汇率和手续费快照，历史记录不随之后汇率变化重算；
- 续费时填写的汇率/手续费会成为订阅新的默认值，历史缴费记录不变；
- 测试见 `SubscriptionCalculatorTest`、`SubscriptionCrudIT`。

### 5.8 中转充值台账（经营）

| 接口 | 权限码 | 说明 |
|---|---|---|
| `GET /api/v1/relay/recharges` | `relay:recharge:query` | 分页查询，支持关键词、状态、平台、日期区间 |
| `GET /api/v1/relay/recharges/stats` | `relay:recharge:query` | 累计进货、本月进货、待到账、台账笔数 |
| `GET /api/v1/relay/recharges/platforms` | `relay:recharge:query` | 已录入平台去重，用于表单联想 |
| `POST /api/v1/relay/recharges` | `relay:recharge:add` | 记录一笔上游进货充值 |
| `PUT /api/v1/relay/recharges/{id}` | `relay:recharge:edit` | 修改充值记录 |
| `DELETE /api/v1/relay/recharges/{id}` | `relay:recharge:delete` | 逻辑删除 |

业务规则：

- 台账是**租户共享**的经营数据，不做 `SELF` 过滤；
- `amount` 是实付人民币，固定 CNY；`credit_amount` 是到账额度，可为空，币种支持 `CNY` / `USD` / `USDT`；
- 采购成本 = `amount ÷ credit_amount`，由后端返回 4 位小数，前端展示为「¥x.xxxx / $1」；
- 状态 `PAID` / `PENDING` / `REFUNDED`；统计只计 `PAID`，`PENDING` 单独汇总，`REFUNDED` 不计入进货金额；
- 删除为逻辑删除；测试见 `RelayRechargeServiceImplTest`、`RelayRechargeIT`。

## 6. 接口规范

- 接口文档：`springdoc` + `Knife4j`，启动后访问 `http://localhost:8080/doc.html`；OpenAPI JSON 在 `/v3/api-docs`，说明见 `docs/api.md`。
- 前缀 `/api/v1`，RESTful 风格，资源用复数：`GET/POST /api/v1/asset/items`、`GET/PUT/DELETE /api/v1/asset/items/{id}`。
- 路由分两层，**按"访问谁的数据"划分，不按角色划分**：
  - `/api/v1/{module}/**`：租户内业务与租户内管理（成员、角色、分类、位置）。"租户管理员"只是拥有 `system:member:*` 等权限的普通登录用户，**不要**因为角色是 ADMIN 就换前缀。
  - `/api/v1/platform/**`：平台超管（跨租户：创建/停用租户、全局字典、平台账号）。不参与普通租户权限体系，SQL 必须显式 `TenantContext.ignore(...)` 并写操作审计；权限码统一 `platform:` 前缀。
  - 平台接口同样带版本号，禁止出现无版本的 `/admin/**` 或 `/manage/**`。
- 统一响应 `ApiResult<T>`（`common.api`）：`code=0` 成功；`1000` 参数错误；`1001` 未登录；`1002` 无权限；`5000` 系统异常；业务错误用 2xxx 模块码。HTTP 状态码只用于「未登录 401」「资源不存在 404」，其余一律 200 + 业务码。
- 分页：入参用 `PageQuery`（`@Min(1)` / `@Max(200)`），返回 `ApiResult<PageResult<XxxVO>>`。
  **禁止**把 MyBatis-Plus 的 `IPage`/`Page` 直接返回，也禁止让分页类继承 `ApiResult`。
- 每个响应都带 `traceId`（响应头 `X-Trace-Id` 与响应体一致）和 `timestamp`（毫秒数），由 `TraceIdFilter` + `TraceIdAdvice` 自动填充，业务代码不用管。
- Controller 只做参数绑定 + 校验 + 调用 Service，**禁止**业务逻辑、事务、`try-catch`、直接返回实体。
- 查询条件用 DTO 接收，禁止 `@RequestParam` 堆十几个参数。

## 7. 代码分层

```java
@RestController
@RequestMapping("/api/v1/asset/items")
@RequiredArgsConstructor
@Validated
public class AssetItemController {
    private final AssetItemService assetItemService;

    @GetMapping
    @SaCheckPermission("asset:item:query")
    public ApiResult<PageResult<AssetItemVO>> page(@Valid PageQuery page, @Valid AssetItemQueryDTO query) {
        return ApiResult.ok(assetItemService.page(page, query));
    }

    @GetMapping("/{id}")
    @SaCheckPermission("asset:item:query")
    public ApiResult<AssetItemVO> detail(@PathVariable Long id) {
        return ApiResult.ok(assetItemService.detail(id));
    }

    @PostMapping
    @SaCheckPermission("asset:item:add")
    public ApiResult<Long> create(@Valid @RequestBody AssetItemCreateDTO dto) {
        return ApiResult.ok(assetItemService.create(dto));
    }
}
```

- Service 分页写法：

```java
IPage<AssetItem> p = assetItemMapper.selectPage(new Page<>(page.getCurrent(), page.getSize()), wrapper);
List<AssetItemVO> vos = p.getRecords().stream().map(AssetItemConverter::toVO).toList();
return PageResult.of(p, vos);
```

- 业务校验失败直接 `throw new BizException(ErrorCode.ASSET_NOT_FOUND);`，需要自定义文案就传第二个参数，**不要**手工构造错误 `ApiResult`。

- 构造器注入（Lombok `@RequiredArgsConstructor`），禁止 `@Autowired` 字段注入。
- 实体继承 `BaseEntity`，审计字段自动填充（`MyMetaObjectHandler`），业务代码禁止手动 set `createTime/updateTime/createBy/updateBy`。
- 写操作 Service 方法加 `@Transactional(rollbackFor = Exception.class)`。
- 参数校验用 `jakarta.validation` 注解写在 DTO 上；Controller 加 `@Valid`。
- 日志用 `@Slf4j`，禁止 `System.out.println`。
- 所有新增/修改/删除接口都要考虑：租户隔离 → 权限码 → 参数校验 → 事务 → 审计。

## 8. 序列化

- 全局 Jackson 配置在 `common/config/JacksonConfig`，**禁止在实体上散落 `@JsonFormat`**。
- 雪花 ID：只把**包装类型 `Long`** 序列化成字符串（实体 id、tenantId、userId 都是 `Long`），满足 JS 安全整数；`long` 基本类型（分页 `total/current/size/pages`、计数）保持数字，前端不用做类型转换。
- 入参允许字符串形式的 ID（`{"tenantId":"123"}`），Jackson 会自动转成 `Long`。
- 时间统一 `yyyy-MM-dd HH:mm:ss`，日期 `yyyy-MM-dd`，时间 `HH:mm:ss`；反序列化使用相同格式。
- 返回给前端的时间不用时间戳数组（`WRITE_DATES_AS_TIMESTAMPS` 已关闭）。
- 改动序列化规则必须补 `JacksonConfigTest`。

## 9. 异常

- 用户可见文案只写在 `ErrorCode` 和 `@NotNull(message="...")` 这类注解里，代码中不拼中文提示。
- 业务失败统一 `throw new BizException(ErrorCode.XXX)`；需要动态文案用 `new BizException(ErrorCode.XXX, "资产【" + name + "】不存在")`。
- Controller / Service 都不写 `try-catch` 兜异常，交给 `GlobalExceptionHandler`。
- 禁止把 `e.printStackTrace()`、原始 SQL 异常、堆栈信息返回给前端；非预期异常统一返回「系统繁忙，请稍后重试」。
- 参数校验失败（`@Valid` 的 `MethodArgumentNotValidException` / `BindException`、`@Validated` 的 `ConstraintViolationException`、`HandlerMethodValidationException`）由全局处理器聚合成第一条中文提示。

## 10. AI 交付检查清单

提交前逐条确认：

- [ ] 表结构已同步到 `docs/db/schema.sql`，且可重复执行
- [ ] 新实体继承 `BaseEntity`，含审计字段；需要并发控制才加 `@Version`
- [ ] 主键为雪花ID（`ASSIGN_ID`），响应中 `Long` 为字符串
- [ ] 多租户：未手写 `tenant_id`；新表已加入/排除忽略清单的判断过
- [ ] 权限码已在 `sys_permission` 登记（seed 写进 `schema.sql`）并分配给角色
- [ ] 接口上已加 `@SaCheckPermission`
- [ ] DTO 有校验注解，Controller 有 `@Valid`
- [ ] 写操作有 `@Transactional(rollbackFor = Exception.class)`
- [ ] 金额/数量用 `BigDecimal`，没出现 double
- [ ] 枚举存 code 字符串，没用魔法数字
- [ ] 接口返回 `ApiResult<T>` / `ApiResult<PageResult<T>>`，未直接暴露 `IPage`
- [ ] 分页入参用 `PageQuery`，没有把分页字段塞进业务 DTO
- [ ] 业务异常用 `BizException` + `ErrorCode`，Controller 里没有 `try-catch`
- [ ] 平台级接口走 `/api/v1/platform/**`，SQL 显式 `TenantContext.ignore(...)`，权限码用 `platform:*`
- [ ] 新接口用到了 `PageQuery`/`@Valid`，`size` 上限 200 未被绕过
- [ ] 新业务实体继承 `BaseEntity`，审计字段由 `MyMetaObjectHandler` 自动填充，没有手动 set
- [ ] 新增业务表已在 `fms.tenant.ignore-tables` 里判断过（有租户语义就别加）
- [ ] 附件/文件统一走 `StoragePort`，没有在业务代码里直接 new MinIO/OSS 客户端
- [ ] 公共逻辑/鉴权/租户隔离改动补了单元测试或集成测试（见 §12）
- [ ] `mvnw -q compile` 通过；`mvnw test` 通过；涉及 SQL 的改动跑 `mvnw verify`

## 11. 待办（按优先级）

1. ~~Sa-Token 登录 / 切租户 / 权限 / 401·403~~（已完成，Redis 会话 + 失败锁定）
2. ~~MyBatis-Plus 租户隔离 + 审计字段自动填充~~（已完成，含集成测试）
3. Jackson 全局配置：`Long`/`long` → 字符串
4. ~~租户内成员管理（邀请、改角色、移除）+ 角色管理（自定义角色、分配权限点）~~（已完成，含集成测试）
5. ~~邮箱注册 / 找回密码 / 邀请注册~~（已完成，含验证码限额与集成测试）
6. ~~资产 CRUD + 分类/位置树 + 状态流水~~（已完成，含集成测试）
7. ~~`data_scope = SELF` 数据权限落地~~（已完成，含单元测试与实际账号验证）
8. ~~附件上传（MinIO 先行，StoragePort 策略可扩展本地/OSS）~~（已完成，含分片/合并/断点续传/秒传与真实 MinIO 验证）
9. ~~引入 Flyway 管理库版本~~（已完成，V1 baseline + 自动迁移）
10. ~~会员订阅与费用记录（周期、续费、汇率折算、统计）~~（已完成，含集成测试）
11. ~~租户级字典与后台字典管理（服务商/订阅分类/支付渠道）~~（已完成，含集成测试）
12. ~~成员与角色前端：成员、角色权限、邀请链接~~（已完成，已联调）
13. ~~操作日志：业务操作审计 + 登录日志~~（已完成，含自动切面与集成测试）
14. ~~概览看板~~（已完成，聚合资产、订阅、操作）
15. ~~系统设置：修改密码、当前会话、空间信息、后台邮件配置~~（已完成）
16. ~~记事本（Markdown）+ 日程 / 任务（月历视图、完成状态）~~（已完成，含集成测试）
17. ~~到期提醒：资产/订阅检查 + Resend/Gotify 双通道 + 事件勾选~~（已完成）
18. ~~购物/补货清单 + 周期账单/缴费（字典维护缴费方式与账单分类）~~（已完成，含集成测试）
19. ~~订阅汇率与手续费（支付快照、默认 6.7、手续费计入 CNY）~~（已完成，含测试）
20. ~~中转站进货充值台账（支出、到账额度、采购成本）~~（已完成，含单元测试与集成测试）

## 12. 测试规范

完整入门说明见 `docs/testing.md`，CI 说明见 `docs/ci-cd.md`。

- **分层**：`*Test` 由 surefire 跑（单元/契约，无外部依赖，`mvnw test`）；`*IT` 由 failsafe 跑（真实 MySQL/Redis，`mvnw verify`）。
- **单元测试**：只测纯逻辑，依赖用 Mockito 隔离；断言行为（返回值、异常、依赖调用），不测私有实现。
- **契约测试**：MockMvc + 桩 Controller 验证统一响应、参数校验、traceId、异常兜底。
- **集成测试**：`@SpringBootTest + @Tag("integration")`，数据用 `IT-UUID` 前缀，`@AfterEach` 物理删除，保证可重复执行。
- **覆盖率**：JaCoCo 报告在 `target/site/jacoco/`；只统计业务代码，第三方库在 `prepare-agent` 里排除。
- **硬性要求**：新增业务规则（金额、权限、租户隔离、状态机）必须有测试；修 bug 先补一个能复现的测试再修。
- **写法约定**：AAA（准备-执行-断言）、`@DisplayName` 写中文场景、一个测试只断言一件事、断言用 AssertJ。

## 13. 前端规范（web/）

技术栈：Vue 3 + TypeScript + Vite + Element Plus + Pinia + Vue Router，包管理用 pnpm。

- **设计方向**：企业级管理台（Linear / Ant Design Pro / 飞书）——左侧分组的侧边栏 + 顶部导航 + 主内容区；冷灰 `#F8FAFC` + 白卡片 + `#E2E8F0` 细边框；主色科技蓝 `#2563EB`；现代无衬线，无衬线体/英文小标/装饰色；**禁止**文艺模板和撞色侧边栏。
- **密度**：页面标题用业务命名（如"资产台账"）；概览用单条 `summary-strip`，不要再堆 4 张独立指标卡；数据表格含缩略图、规格、分类、位置、状态徽章、金额、日期、操作列，数值用 `tabular-nums`。
- **页面头部**：统一用 `components/ui/PageHeader.vue`，标题、说明、操作按钮位置保持一致。
- **圆角**：只用 `--radius-*` 变量（基准值 ×1.25：7.5 / 10 / 12.5 / 15 / 20）；支持 `corner-shape` 的浏览器启用 squircle。
- **层级**：靠留白和 1px `--line` 分割线，不用重边框、大阴影和装饰渐变。
- **请求只走 `src/api/http.ts`**：它负责 Bearer token、`code !== 0` 提示、401 跳登录、403 提示；组件里不要直接 `axios`。
- **ID 一律当字符串**（雪花 ID 已序列化为字符串），不要 `parseInt`。
- **权限按钮**：用 `auth.hasPermission('asset:item:add')` 控制显隐，不要在前端硬编码角色名。
- **构建门禁**：提交前 `cd web && pnpm build` 必须通过（类型检查 + 打包）；不要提交 `node_modules` / `dist`。
- **页面命名**：`views/{module}/{Page}View.vue`；通用组件放 `components/`，不要复制粘贴样式。
- **品牌图标**：订阅/服务商图标统一走 `components/subscription/ProviderMark.vue`；AI 品牌使用官方 Vue 包 `@lobehub/icons-vue`，未知品牌回退为字母色块。
- **弹窗规范**：新建/编辑/详情统一用 `components/ui/AppDialog.vue`；删除/移除/撤销统一用 `components/ui/useConfirm.ts`，禁止页面里手写 `ElMessageBox.confirm` 或散落 `el-dialog` 样式。
- 当前资产列表用的是 `src/mock/assets.ts` 示例数据，接 `/asset/items` 后删除 mock。
