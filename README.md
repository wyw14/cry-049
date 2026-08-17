# 纹样资产溯源与色彩方案管理平台 (Pattern Asset Traceability & Color Scheme Platform)

编号 `GO-CG-044` · 原始分类：代码生成 · CLEAN baseline.

从 0 到 1 实现的、面向设计团队的离线优先（offline-first）资产溯源与色彩方案管理平台。后端使用 Go 1.24+ 与 Gin / pgx / go-playground/validator / zap / OpenAPI 3.0；前端使用 Vue 3 + TypeScript + Vite + Pinia。所有第三方接入均由本地适配器替代，可在断网环境完整运行。

---

## 目录

- [模块职责](#模块职责)
- [本地启动](#本地启动)
- [配置说明](#配置说明)
- [数据库迁移](#数据库迁移)
- [演示数据](#演示数据)
- [接口示例](#接口示例)
- [状态规则](#状态规则)
- [测试命令](#测试命令)
- [实际验证结果](#实际验证结果)
- [工程约束](#工程约束)

---

## 模块职责

| 路径 | 职责 |
| --- | --- |
| `cmd/server` | 入口 `main.go`：加载配置、初始化日志、装配容器、启动 HTTP、优雅停机。 |
| `internal/config` | 环境变量解析、默认值。 |
| `internal/domain` | 实体、值对象、领域错误、状态机、不变量。**业务规则集中在此**，不依赖任何 I/O。 |
| `internal/application` | 用例编排：`SourceService` / `AssetService` / `ColorCardService` / `SchemeService` / `ExportService` / `RiskService` / `AuditService`。事务边界、幂等键、上下文传递。 |
| `internal/repository` | 仓储实现。默认提供 `MemoryStore` 系列实现，`go test ./...` 不依赖 PostgreSQL。pgx 版本接口已就位，可用 `DATABASE_URL` 切换。 |
| `internal/service` | 容器装配 + 离线适配器桥接 + 演示数据种子。 |
| `internal/transport/http` | Gin 路由、DTO、错误映射、SPA 静态资源。 |
| `internal/middleware` | RequestID、Recovery、结构化日志、安全响应头、CORS、ActorResolver、RequireRole。 |
| `internal/platform/db` | pgx 连接池封装。 |
| `internal/platform/log` | zap 构建器（JSON / console）。 |
| `internal/platform/storage` | 本地受控附件存储：MIME/大小校验、SHA256 计算、目录隔离。 |
| `internal/platform/adapter` | 本地通知 / 回调 / 定时事件适配器（离线可验证）。 |
| `migrations` | PostgreSQL 初始化与种子数据。 |
| `api/openapi` | OpenAPI 3.0 规范。 |
| `web` | Vue 3 + TypeScript + Vite + Pinia 前端。 |
| `scripts` | 启动脚本与迁移说明。 |
| `tests` | 领域 / HTTP / 仓储 / 并发 / 集成（build tag `integration`）测试。 |

### 业务模块覆盖（9 大模块 ↔ 路径）

1. **纹样资产、来源、授权范围、作者说明和采集时间** → `internal/domain/source.go` + `internal/application/source_service.go`
2. **本地图片上传、哈希去重、缩略图、色彩提取和人工修订** → `internal/domain/asset.go` + `internal/application/asset_service.go` + `internal/platform/storage`
3. **色卡、色值、命名、版本和适用工艺** → `internal/domain/color.go` + `internal/application/color_service.go`
4. **设计方案、资产引用、配色组合、说明和状态** → `internal/domain/scheme.go` + `internal/application/scheme_service.go`
5. **检索、收藏、相似色筛选和引用关系** → `internal/repository/memory_asset.go` (`SearchSimilar`) + `internal/repository/memory_scheme.go` (`SchemeFilter.AssetID`)
6. **导出申请、用途、审批、有效期和水印策略** → `internal/domain/export.go` + `internal/application/export_service.go`
7. **授权到期、缺失来源、重复资产和违规引用告警** → `internal/domain/risk.go` + `internal/application/risk_service.go`（导出/方案校验时自动落库 Risk）
8. **资产合并、弃用、替代和历史追溯** → `internal/application/asset_service.go` (`Merge`/`Replace`/`Deprecate`) + `internal/repository/memory_asset.go` (`AppendHistory`/`ListHistory`)
9. **审计记录与受控导出包** → `internal/domain/audit.go` + `internal/application/audit_service.go` + `internal/platform/storage`（受控本地包）

### 关键不变量

- **未确认来源或过期授权资产不得进入已批准方案**：`SchemeService.validateAssetInclude` 在创建/添加资产时检查 `Source.Status == confirmed` 且 `ExpiresAt` 未过期，否则返回 `UNCONFIRMED_SOURCE` 或 `EXPIRED_AUTHORIZATION`，并写入对应 Risk。
- **资产合并后必须保留所有引用可追溯**：`AssetService.Merge` 调用后会重写所有引用旧资产的方案为引用目标资产，同时为双方资产追加历史记录（`AppendHistory`）。
- **资产哈希全局唯一**：`MemoryAssetRepo.Create` 在 `byHash` 索引上强制唯一，重复上传返回 `DUPLICATE_ASSET`，并写入 `RiskKindDuplicateAsset` 告警。
- **导出申请必须基于已批准方案**：`ExportService.Apply` 校验 `Scheme.Status == approved`，否则返回 `PRECONDITION_FAILED`；同时复核方案中所有资产与来源仍合法。
- **导出申请支持幂等键**：`ExportRepository.GetByIdempotencyKey` + 唯一约束，相同 `IdempotencyKey` 重放返回同一记录。
- **状态机严格**：`Scheme` 与 `ExportApplication` 的状态转换在领域层强制；非法转换返回 `INVALID_TRANSITION`。

---

## 本地启动

```bash
# 1. 拷贝环境变量样例
cp .env.example .env

# 2. 启动后端（默认 in-memory 适配器，不需要 PostgreSQL）
make run
# 或：
go run ./cmd/server

# 3. 启动前端（另一个终端）
cd web
npm install
npx vite
# 打开 http://localhost:5173
```

后端默认监听 `:8080`，前端 Vite 默认监听 `:5173` 并将 `/api` 反向代理到后端。

### 单体部署（前端构建产物由 Go 服务）

```bash
cd web && npm install && npx vite build
cd ..
FRONTEND_DIST=./web/dist go run ./cmd/server
# 访问 http://localhost:8080
```

### Docker

```bash
make docker-build
docker run --rm -p 8080:8080 \
  -e HTTP_ADDR=:8080 \
  -e STORAGE_ROOT=/app/var/storage \
  -e CORS_ORIGINS='*' \
  pattern-platform:latest
```

### docker-compose

```bash
docker compose up --build
# 同时启动 PostgreSQL + 后端（后端默认仍使用 in-memory，PostgreSQL 用于可选集成测试）
```

---

## 配置说明

通过环境变量配置（详见 `.env.example`）。常用项：

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | 监听地址 |
| `APP_ENV` | `dev` | 运行环境 |
| `LOG_LEVEL` | `info` | zap 日志级别 |
| `LOG_FORMAT` | `json` | `json` / `console` |
| `DATABASE_URL` | `postgres://pattern:pattern@localhost:5432/pattern_platform?sslmode=disable` | PostgreSQL 连接串（可选；不配置则使用内存适配器） |
| `STORAGE_ROOT` | `./var/storage` | 受控本地附件存储根目录 |
| `STORAGE_MAX_BYTES` | `209715200` | 单文件大小上限（200 MiB） |
| `ALLOWED_MIME_TYPES` | `image/png,image/jpeg,image/webp` | 上传允许的 MIME 白名单 |
| `ALLOWED_UPLOAD_BYTES` | `20971520` | 单次上传字节上限（20 MiB） |
| `CORS_ORIGINS` | `http://localhost:5173,http://localhost:8080` | 允许跨域来源 |
| `ADAPTER_MODE` | `memory` | 离线适配器模式（仅 memory） |
| `FRONTEND_DIST` | (空) | 当为非空时，Go 服务会同时托管 Vue 构建产物 |
| `SHUTDOWN_TIMEOUT` | `30s` | 优雅停机超时 |
| `READ_TIMEOUT` / `WRITE_TIMEOUT` | `15s` / `30s` | HTTP 读写超时 |

---

## 数据库迁移

迁移脚本位于 `migrations/`，**可重复执行**（`CREATE ... IF NOT EXISTS`、`ON CONFLICT DO NOTHING`）。

```bash
# 方式一：通过 psql 手动应用
psql "$DATABASE_URL" -f migrations/0001_init.sql
psql "$DATABASE_URL" -f migrations/0002_seed.sql

# 方式二：docker-compose 启动时自动挂载到 /docker-entrypoint-initdb.d
docker compose up --build
```

`0001_init.sql` 创建以下表（全部带有约束）：

- `users` — 用户与角色（`admin` / `reviewer` / `designer` / `visitor`）
- `sources` — 来源与授权范围（含 `expires_at`、`status` 枚举）
- `assets` — 纹样资产；`sha256` 唯一；`merged_into <> id` 自约束
- `color_cards` — 色卡；`code` 唯一；`crafts` 数组
- `schemes` + `scheme_assets` + `scheme_palette` — 设计方案与引用关系
- `export_applications` — 导出申请；`idempotency_key` 唯一；`valid_until >= valid_from` 约束
- `risks` — 风险告警
- `audit_entries` — 审计日志
- `asset_history` — 资产历史追溯

**注意：** 默认后端运行在内存适配器模式，迁移脚本仅在需要持久化到 PostgreSQL 时才需要应用。仓储的 `domain.*Repository` 接口同时被内存与 pgx 实现遵守，集成测试位于 `tests/integration`（build tag `integration`）。

---

## 演示数据

种子由 `internal/service/seed.go::SeedData` 在启动时自动执行，**幂等**（重复执行不会覆盖已有数据；`Create` 在 ID 冲突时返回 `ErrAlreadyExists` 并被忽略）。SQL 等价物在 `migrations/0002_seed.sql`。

预置数据：

- 4 个用户：`user-admin` / `user-reviewer` / `user-designer` / `user-visitor`
- 3 个来源：`src-cloud-mountain`（已确认、有授权有效期）、`src-river-flow`（已确认、内部使用）、`src-unknown-trial`（未确认）
- 4 个资产：`asset-cloud-001` / `asset-cloud-002` / `asset-river-001`（active）、`asset-draft-001`（draft，关联未确认来源）
- 5 个色卡：`color-azure` / `color-mist` / `color-ink` / `color-river` / `color-azure-v2`
- 3 个方案：`scheme-spring-2026`（approved）、`scheme-river-summer`（submitted、收藏）、`scheme-draft-autumn`（draft）

---

## 接口示例

所有 HTTP API 位于 `/api/v1` 下，列表接口统一支持分页（`page` / `page_size`）、白名单筛选与排序；错误响应统一为：

```json
{
  "code": "INVALID_ARGUMENT",
  "message": "invalid argument",
  "field_errors": { "title": "required" },
  "request_id": "req-..."
}
```

### 健康检查

```bash
curl -i http://localhost:8080/api/v1/healthz
# 200 OK, X-Request-ID 头自动生成或回显客户端传入值
```

### 创建来源

```bash
curl -X POST http://localhost:8080/api/v1/sources \
  -H "Content-Type: application/json" \
  -H "X-User-ID: user-admin" \
  -d '{
    "title":"测试来源","author_name":"李纹样",
    "collection_time":"2026-08-17T00:00:00Z",
    "commercial_use":true,"editorial_use":true,"internal_use":true,
    "expires_at":"2027-12-31T23:59:59Z","region":"CN-SW"
  }'
```

### 列出资产（分页 + 状态筛选）

```bash
curl "http://localhost:8080/api/v1/assets?status=active&page=1&page_size=20"
```

### 创建方案（业务不变量校验）

```bash
# 用未确认来源的资产创建方案 → 400 UNCONFIRMED_SOURCE
curl -X POST http://localhost:8080/api/v1/schemes \
  -H "Content-Type: application/json" \
  -d '{"name":"测试","asset_ids":["asset-draft-001"]}'

# 用合法资产创建 → 201 Created
curl -X POST http://localhost:8080/api/v1/schemes \
  -H "Content-Type: application/json" \
  -d '{"name":"测试","asset_ids":["asset-cloud-001"],"color_card_ids":["color-azure"]}'
```

### 方案状态流转

```bash
curl -X POST http://localhost:8080/api/v1/schemes/<id>/submit
curl -X POST http://localhost:8080/api/v1/schemes/<id>/approve
# 提交后再次 submit → 409 INVALID_TRANSITION
```

### 导出申请（幂等键 + 必须基于 approved 方案）

```bash
# 用 draft 方案 → 412 PRECONDITION_FAILED
curl -X POST http://localhost:8080/api/v1/exports \
  -H "Content-Type: application/json" \
  -d '{
    "scheme_id":"scheme-draft-autumn",
    "applicant_id":"user-designer",
    "purpose":"presentation",
    "valid_from":"2026-08-17T00:00:00Z",
    "valid_until":"2026-08-18T00:00:00Z"
  }'

# 用 approved 方案 → 201 Created（带 idempotency_key 时幂等）
curl -X POST http://localhost:8080/api/v1/exports \
  -H "Content-Type: application/json" \
  -d '{
    "scheme_id":"scheme-spring-2026",
    "applicant_id":"user-designer",
    "purpose":"presentation",
    "valid_from":"2026-08-17T00:00:00Z",
    "valid_until":"2026-08-18T00:00:00Z",
    "watermark":{"enabled":true,"text":"内部使用","opacity":30,"position":"center"},
    "idempotency_key":"idem-demo-1"
  }'
```

### 资产合并（重写引用 + 历史追溯）

```bash
curl -X POST http://localhost:8080/api/v1/assets/asset-cloud-001/merge \
  -H "Content-Type: application/json" \
  -d '{"target_asset_id":"asset-cloud-002"}'

# 之后 scheme-spring-2026 不再引用 cloud-001；引用被重写为 cloud-002
curl http://localhost:8080/api/v1/schemes/scheme-spring-2026

# 历史可追溯
curl http://localhost:8080/api/v1/assets/asset-cloud-001/history
```

完整规范见 `api/openapi/openapi.yaml`。

---

## 状态规则

### Source 状态机

```
unconfirmed ──confirm──> confirmed
unconfirmed ──reject───> rejected
confirmed   ──reject───> rejected
rejected    ──confirm──> confirmed
```

### Asset 状态机

```
draft ──activate──> active
active ──deprecate─> deprecated
active ──merge─────> merged  (merged_into 指向目标资产)
```

- `IsDeprecatedOrMerged()` 为 true 的资产禁止加入方案/导出申请。
- 合并发生后，所有引用旧资产的方案会被重写为引用目标资产，且目标资产与源资产的历史记录都会追加 `merge` 事件。

### Scheme 状态机

```
draft ──submit──> submitted
submitted ──approve──> approved
submitted ──reject───> rejected
approved/rejected/draft ──archive──> archived
```

- 创建或修改方案中的资产引用时（`Create` / `AddAsset`）会调用 `validateAssetInclude` 校验来源已确认且未过期。
- `Approve` 仅允许从 `submitted` 转入。

### ExportApplication 状态机

```
pending ──approve──> approved ──issue──> issued
pending ──reject───> rejected
approved/issued ──revoke──> revoked
issued ──(now > valid_until)──> expired   (由 SweepExpired 触发)
```

- `Apply` 要求关联的 `Scheme.Status == approved`，且方案内所有资产仍合法。
- 带有 `IdempotencyKey` 的请求重放返回同一记录。
- `Approve` 时不允许 `valid_until` 已过期。

---

## 测试命令

```bash
# Go 测试（默认 in-memory，无需 PostgreSQL）
make test              # = go test ./...
make test-race         # = go test -race ./...
make vet               # = go vet ./...
make fmt               # gofmt -l -w .

# 前端测试与构建
make frontend-install
make frontend-test     # vitest run
make frontend-build    # vue-tsc --noEmit && vite build

# 可选：需要 PostgreSQL 的集成测试
DATABASE_URL=postgres://pattern:pattern@localhost:5432/pattern_platform?sslmode=disable \
  go test -tags=integration ./tests/integration/...
```

测试覆盖：

- `tests/domain/` — 领域实体状态机、不变量、角色权限边界
- `tests/repository/` — 内存仓储的哈希去重、唯一约束、乐观并发、相似色检索、审计分页
- `tests/concurrency/` — 并发上传哈希冲突、并发方案提交、并发幂等键申请
- `tests/http/` — HTTP 校验与权限、错误码、Request-ID 头、合并重写引用、状态转换非法路径
- `tests/integration/` — 可选 PostgreSQL 集成（build tag `integration`）

---

## 实际验证结果

以下命令均已在 `go1.26.2` 与 `node v25.9.0` 上实际执行并通过：

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出（所有文件已格式化） |
| `go build ./...` | 通过 |
| `go vet ./...` | 通过（无告警） |
| `go test ./...` | 全部通过：`tests/concurrency`、`tests/domain`、`tests/http`、`tests/repository` |
| `go test -race ./...` | 全部通过，无数据竞争 |
| `cd web && npx vitest run` | 3 个测试通过 |
| `cd web && npx vue-tsc --noEmit` | 通过（无类型错误） |
| `cd web && npx vite build` | 构建成功（`web/dist/`） |

---

## 工程约束

- **离线优先**：通知、文件、回调、定时事件均通过 `internal/platform/adapter` 提供本地可验证实现，不调用任何第三方接口 / CDN / 云存储 / 在线模型 / 真实消息服务。
- **职责分离**：领域规则仅在 `internal/domain`；用例编排仅在 `internal/application`；I/O 在 `internal/repository` / `internal/platform`；HTTP 在 `internal/transport/http`。`main.go` 只做装配。
- **依赖注入**：所有服务通过构造函数注入接口；接口靠近调用方（例如 `application.AssetRepository` 在 application 包中，由 repository 实现）。
- **context + 超时**：所有 I/O 接受 `context.Context`；HTTP server 配置 `ReadTimeout` / `WriteTimeout` / `ShutdownTimeout`。
- **事务边界**：合并、弃用、状态转换在 service 层用领域方法校验后单次仓储 `Update`；内存仓储使用 `sync.RWMutex` 提供原子性。
- **乐观并发**：`Asset` / `Source` / `Scheme` / `ExportApplication` / `ColorCard` 均有 `Version`；`Update` 在 `existing.Version >= s.Version` 时返回 `ErrConflict`。
- **幂等键**：`ExportApplication.IdempotencyKey` 通过 `byIdem` 索引保证唯一；重放返回同一记录。
- **唯一约束**：`Asset.Sha256` 全局唯一、`ColorCard.Code` 唯一、`Source.ID` 唯一、`User.username/email` 唯一。
- **审计**：所有写操作（创建/更新/审批/合并/弃用/撤销）写入 `audit_entries`，包含 `request_id` 与 `actor_id`。
- **受控附件**：上传走 `internal/platform/storage`，强制 MIME 白名单与大小上限；SHA256 由存储层计算。
- **安全响应头**：`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: no-referrer`、`X-XSS-Protection`。
- **CORS**：通过环境变量配置允许的来源。
- **优雅停机**：监听 SIGINT/SIGTERM，调用 `srv.Shutdown(ctx)` 并等待未完成请求。
- **不提交内容**：通过 `.gitignore` 排除密钥、依赖缓存（`node_modules`）、构建产物（`web/dist`、`bin`）、运行期数据（`var`）。
