# 2lnk API

Go 微服务（独立 `go.mod`），位于 API Gateway 之后，为应用端提供链接管理能力。

当前为 Gin + pgx 服务骨架，暂未实现业务接口。需要 Go >= 1.26。

## 目录

```text
services/api/
├── cmd/api/main.go              # 入口：配置加载、数据库连接、HTTP 服务与优雅退出
├── internal/config/             # 环境变量配置（自动尝试读取仓库根目录 .env）
├── internal/database/           # pgxpool 连接池初始化
└── internal/httpapi/            # Gin 路由、中间件、健康检查与测试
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

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/healthz` | 存活检查，返回 `{"status":"ok"}` |
| `GET` | `/readyz` | 就绪检查，ping 数据库成功返回 200，否则 503 |

## 测试与构建

```bash
go test ./...
go build -o bin/api ./cmd/api
```
