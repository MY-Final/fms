# 旧仓库契约基线

此目录保存迁移时从 `D:\SelfSpace\fms` 复制的只读参考文件，便于审阅 1:1 兼容性：

- `AGENTS.md`：旧项目开发规范
- `schema.sql`：v0.17.0 全量结构 + 种子数据
- `migrations/V1-V10`：Flyway 迁移脚本（新仓库 `migrations/` 使用同一份文件）
- `java/controllers`：旧 Controller（路径、方法、权限码来源）
- `java/dto`、`java/vo`、`java/enums`：请求/响应字段与枚举 code
- `web-api/`、`web-types/`：旧前端实际依赖的接口和类型

## 关于 openapi.json

迁移开始时旧 Spring Boot 后端未运行（`localhost:8080` 不可达），因此**未能抓取 `GET /v3/api-docs`**。接口契约由上述 Controller / DTO / VO、`ErrorCode.java`、`schema.sql` 与前端类型交叉核对，逐接口清单见 `docs/compatibility.md`。
