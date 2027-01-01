# 2lnk

短链平台，代码以 monorepo 管理，运行时拆分为两个独立部署的服务：

- `apps/web/`：面向短链访问者的全栈应用（React Router v7 框架模式 + HeroUI v3 + Tailwind CSS v4）
- `services/api/`：Go 微服务（独立 `go.mod`，Gin + pgx，位于 API Gateway 之后，提供链接管理与访问日志查询接口）
- `prisma/`：共享数据库 schema 与 migrations（PostgreSQL）
- `deploy/`：Web / API 的 Dockerfile 与 `docker-compose.yml`
- `Makefile`：跨语言统一命令入口

## 本地开发

Web 与 Prisma 需要 Node.js >= 20.9 与 npm；Go API 需要 Go >= 1.26。

```bash
npm install
cp .env.example .env   # 填写 DATABASE_URL、RECAPTCHA_KEY、RECAPTCHA_SECRET
npm run prisma:generate
npm run prisma:deploy
npm run dev
```

打开 <http://localhost:3000>。
如需本地运行 Go API（需本机已安装 Go）：

```bash
cd services/api
go run ./cmd/api
```

API 会自动读取仓库根目录 `.env` 中的 `DATABASE_URL`，默认监听 `http://localhost:8080`。除 `GET /healthz`、`GET /readyz` 外，提供 `/links` 链接 CRUD 与 `/links/{id}/logs` 访问日志查询（对外由 API Gateway 映射为 `/api/v1/links`）；接口当前信任 `X-User-Id` 请求头（API Gateway 尚未接入，可先在专网 / 内网直接使用，但禁止公网暴露，详见 `services/api/README.md`）。

GeoIP 位置解析使用 MaxMind `.mmdb` 本地库：默认在服务启动阶段（React Router 开始监听之前）自动下载到仓库根目录 `data/`（Docker 镜像为 `/app/.cache/geoip` 命名卷 `geoip_cache`），最长等待 3 分钟，超时或网络失败时继续在后台下载并先启动服务；同时每天在 `GEOIP_UPDATE_HOUR`（默认 4 点，本地时区）自动更新，无需手动放置文件。也可以设置 `GEOIP_DB_PATH` 手动指定已有 `.mmdb` 文件（设置后不再自动下载/更新），或用 `GEOIP_CACHE_DIR` 修改自动管理目录；保留旧库直到新库校验通过。

## 常用命令

| 命令 | 说明 |
| --- | --- |
| `npm run dev` | 启动 Web 开发服务器 |
| `npm run build` / `npm run start` | 构建 / 启动 Web 生产版本 |
| `npm run lint` / `npm run typecheck -w @2lnk/web` | 代码检查 / 类型检查 |
| `npm run prisma:generate` | 生成 Prisma Client 到 `apps/web/app/lib/prisma` |
| `npm run prisma:migrate` | 开发环境创建 / 应用迁移 |
| `npm run prisma:deploy` | 应用已有迁移 |
| `npm run compose:up` | 用 Docker Compose 启动 PostgreSQL、API 与 Web |
| `npm run compose:down` | 停止并移除 Compose 服务 |
| `make api-dev` | 启动 Go API 开发服务 |
| `make api-build` | 构建 Go API 二进制到 `services/api/bin/api` |
| `make api-test` | 运行 Go API 测试 |
| `make api-tidy` | 整理 Go 模块依赖 |

也可以使用 `Makefile` 中的对应目标（需要本机安装 `make`）。

## 目录结构

```text
2lnk/
├── apps/
│   └── web/                  # React Router 全栈应用
├── services/
│   └── api/                  # Go 微服务（独立 go.mod，Gin + pgx）
├── prisma/                   # 共享数据库 schema 与 migrations
├── deploy/                   # Dockerfile、docker-compose.yml
├── Makefile
├── package.json              # 根级脚本 / npm workspaces
├── prisma.config.ts
└── .env                      # 本地环境变量（不提交）
```

数据库 schema 与迁移统一由 Prisma 管理，Go 侧通过 `pgx` 访问同一数据库。
