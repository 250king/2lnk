# 2lnk API

Go 微服务（独立 `go.mod`），位于 API Gateway 之后，为应用端提供链接管理能力。需要 Go >= 1.26。

当前已实现：链接创建 / 列表 / 详情 / 更新 / 删除，以及单个链接的访问日志查询。

## 鉴权约定

API 不直接暴露公网，信任 API Gateway 注入的 `X-User-Id` 请求头（必填）：

- Gateway 必须先移除客户端传入的 `X-User-Id`，再写入已认证用户 ID
- 服务内部路由不带版本前缀，资源接口为 `/links`；对外由 Gateway 映射到 `/api/v1/links`（转发时剥离 `/api/v1` 前缀）
- 所有 `/links` 接口要求 `X-User-Id` 非空，否则返回 `401`
- 资源查询、更新、删除都会校验链接归属当前用户；非本人链接返回 `404`
- 暂不使用 `Key` 表，统一 token 与开发者门户后续再设计

### 网络暴露要求

当前尚未接入 API Gateway，API 可直接在专网 / 内网使用，但必须保证服务不暴露公网：任何能访问该服务的人都可以伪造 `X-User-Id` 冒充任意用户。

- `docker-compose.yml` 默认将 API 映射到宿主机 `127.0.0.1:8080`，同 compose 网络内的服务可直接访问 `http://api:8080`；从内网其他主机访问时显式设置 `API_BIND_HOST` 并用防火墙限制来源
- 云服务器 / 公网主机上不要将 `8080` 或 `API_BIND_HOST=0.0.0.0` 直接开放到公网；后续 API Gateway 作为唯一公网入口，API 保持内网可达
- 直接使用 `go run ./cmd/api` 或部署二进制时，同样通过监听地址、内网网卡或防火墙限制访问范围

## 目录

```text
services/api/
├── cmd/api/main.go              # 入口：配置加载、数据库连接、HTTP 服务与优雅退出
├── internal/config/             # 环境变量配置（自动尝试读取仓库根目录 .env）
├── internal/database/           # pgxpool 连接池初始化
├── internal/httpapi/            # Gin 路由、中间件、健康检查、链接与日志接口
├── internal/links/              # 链接 / 日志 PostgreSQL 存储层
└── internal/password/           # Argon2id 密码哈希（与 Web argon2 兼容）
```

## 本地运行

```bash
cd services/api
go run ./cmd/api
```

需要环境变量 `DATABASE_URL`（本地会自动从仓库根目录 `.env` 读取）：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DATABASE_URL` | 无（必填） | PostgreSQL 连接串 |
| `API_HOST` | `0.0.0.0` | 监听地址 |
| `API_PORT` | `8080` | 监听端口 |
| `GIN_MODE` | `release` | Gin 运行模式（`debug` / `release` / `test`） |

## 接口

### 健康检查

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/healthz` | 存活检查，返回 `{"status":"ok"}` |
| `GET` | `/readyz` | 就绪检查，ping 数据库成功返回 200，否则 503 |

### 链接与日志

除健康检查外，以下接口均需 `X-User-Id` 请求头。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/links` | 创建链接，成功返回 `201` |
| `GET` | `/links` | 当前用户的链接列表，支持 `limit` / `offset` |
| `GET` | `/links/{id}` | 链接详情 |
| `PATCH` | `/links/{id}` | 部分更新链接 |
| `DELETE` | `/links/{id}` | 删除链接及其访问日志，成功返回 `204` |
| `GET` | `/links/{id}/logs` | 链接访问日志列表，支持 `limit` / `offset` |

> 对外访问地址由 API Gateway 决定，例如映射为 `https://api.250king.top/api/v1/links`；API 服务本身不包含 `/api/v1` 前缀。

分页参数：`limit` 默认 `20`，范围 `1-100`；`offset` 默认 `0`，不能为负。

### 创建链接

```bash
curl -X POST http://localhost:8080/links \
  -H 'Content-Type: application/json' \
  -H 'X-User-Id: your-user-id' \
  -d '{
    "url": "https://example.com",
    "slug": "custom-slug",
    "password": "secret",
    "expiresAt": "2030-01-01T00:00:00Z"
  }'
```

请求字段：

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `url` | 是 | `http` / `https` 地址，最长 2048 字符 |
| `slug` | 否 | 自定义短码；不传时自动生成 8 位字母数字短码；格式 `[A-Za-z0-9_-]{1,64}` |
| `password` | 否 | 访问密码；非空，最长 256 字符，使用 Argon2id 哈希后存储 |
| `expiresAt` | 否 | RFC3339 时间，传 `null` 或省略表示永不过期 |

响应示例：

```json
{
  "id": "kuh6tdn3ok9hwdgpd4tg4yny",
  "userId": "your-user-id",
  "url": "https://example.com",
  "slug": "custom-slug",
  "hasPassword": true,
  "expiresAt": "2030-01-01T00:00:00Z",
  "createdAt": "2027-01-01T16:00:00Z",
  "updatedAt": "2027-01-01T16:00:00Z"
}
```

响应不会返回密码哈希，只返回 `hasPassword`。

### 更新链接

`PATCH /links/{id}` 支持部分更新：只传需要修改的字段，至少传一个字段。`password: null` 清除密码，`expiresAt: null` 清除过期时间；`url` 和 `slug` 不允许传 `null`。

```json
{
  "url": "https://new.example.com",
  "password": null,
  "expiresAt": "2031-06-01T12:00:00Z"
}
```

### 列表响应

链接列表和日志列表统一返回：

```json
{
  "items": [],
  "total": 0,
  "limit": 20,
  "offset": 0
}
```

访问日志项包含 `id`、`linkId`、`country`、`city`、`ipAddress`、`userAgent`、`clientType`、`deviceType`、`os`、`browser`、`createdAt`，未记录到的字段为 `null`。

### 错误响应

错误统一返回：

```json
{
  "error": "invalid_request",
  "message": "human readable message"
}
```

| 状态码 | `error` | 场景 |
| --- | --- | --- |
| `400` | `invalid_request` | JSON、字段或分页参数不合法 |
| `401` | `unauthorized` | 缺少 `X-User-Id`，或用户不存在 |
| `404` | `not_found` | 链接不存在或不属于当前用户 |
| `409` | `slug_taken` | 短码已被占用 |
| `413` | `payload_too_large` | 请求体超过 1 MiB |
| `500` | `internal_error` | 服务内部错误 |

## 测试与构建

```bash
go test ./...
go vet ./...
go build -o bin/api ./cmd/api
```

存储层集成测试默认跳过；指向已执行 Prisma migrations 的一次性测试库即可运行，测试会使用唯一临时标识并在清理阶段删除测试数据：

```bash
TEST_DATABASE_URL=postgresql://user:pass@127.0.0.1:5432/test go test ./internal/links -run TestStoreIntegration -v
```
