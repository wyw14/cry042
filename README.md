# 内容排期与模板化生产协同平台

面向品牌团队的离线内容生产闭环：计划和渠道窗口 → 模板批量生成 → 单日受控覆盖 → 校对审核 → 素材授权校验 → 定稿/发布 → 本地导出 → 版本恢复。它不是通用图形编辑器。

## 目录职责

- `internal/domain`：内容状态、不可变定稿快照、模板锁、素材许可/裁切、导出和风险模型。
- `internal/application`：批量草稿、模板传播、独立覆盖、发布冲突、恢复和导出用例。
- `internal/repository`：并发安全内存实现与 pgx/PostgreSQL 实现，含幂等键和乐观版本。
- `internal/service`：受控本地 ZIP 文件包生成；不连接第三方接口、CDN、云存储或真实消息服务。
- `internal/transport/http`、`internal/middleware`：`/api/v1`、角色校验、request_id、稳定错误码、超时、安全头和 panic 恢复。
- `migrations`、`api/openapi`：可重复迁移、演示数据和 OpenAPI 3.0。
- `web`：Vue 3 + TypeScript + Vite + Pinia 的内容日历、模板库、草稿编辑、差异、审核、导出与素材页。

## 运行与配置

需要 Go 1.24、Node 22 和 PostgreSQL 17。环境变量见 `.env.example`。

```sh
docker compose up -d db
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/001_init.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/002_seed.sql
go run ./cmd/server
cd web && npm ci && npm run dev
```

也可直接 `docker compose up --build`。`/healthz` 检查进程，`/readyz` 检查 PostgreSQL。

## 业务规则和演示

种子数据包含品牌日更模板与有效授权素材。`demo-editor`、`demo-reviewer`、`demo-publisher` 通过 `X-Actor-ID`/`X-Actor-Role` 演示批量排期、单日改文案、校对退回、定稿、发布、导出和恢复。

- 模板新版本只传播到 `draft`/`returned`，定稿内容必须 `NewRevision`。
- 同一渠道同一发布时间窗口只能有一个 `published` 内容；发布检查在持久化事务与唯一索引前完成。
- 定稿和发布前校验证书/授权有效期；缺素材、重复主题和窗口冲突进入风险提示。
- 导出只接受定稿/已发布内容，预设名防目录穿越，结果写入本地受控目录并记录 SHA-256。
- 状态链为 `draft → proofreading → review → final → published`，退回、撤回有显式回路，非法跳转被拒绝。

创建草稿示例：

```sh
curl -X POST http://localhost:8080/api/v1/drafts/generate -H 'Content-Type: application/json' -H 'Idempotency-Key: launch-week' -H 'X-Actor-ID: demo-editor' -d '{"PlanID":"launch","ChannelID":"wechat","Title":"新品日更","TemplateID":"brand","TemplateVersion":1,"Dates":["2026-08-18T10:00:00Z"],"WindowMinutes":60,"Unit":{"text":"首发","image_asset_id":"asset-demo"}}'
```

列表接口限制页大小、排序与筛选白名单。错误响应包含 `code`、`message`、`field_errors`、`request_id`。审计不记录原始附件或敏感值，迁移和种子使用 `IF NOT EXISTS`/`ON CONFLICT DO NOTHING`，不会覆盖用户数据。

## 验证

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
cd web && npm ci && npm test && npm run build
```

2026-08-17 的基线验证覆盖领域表驱动测试、窗口冲突、模板传播、素材过期、并发安全内存仓储、HTTP 权限/校验入口与可选 PostgreSQL 集成测试。
