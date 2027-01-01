# 2lnk 项目概要

> 本文档记录当前已确认的项目目标、架构边界与技术决策，作为后续重构与实现的依据。

## 1. 项目定位

2lnk 是一个短链平台，代码采用 **monorepo** 管理，但运行时拆分为两个独立服务、独立容器部署：

- **Web**：面向短链访问者的全栈应用，使用 **React Router** 重写当前 Next.js 项目。
- **API**：面向应用端/开发者程序化创建和管理链接的 **Go 微服务**。

> 这里的「Web 与 API 分开」不是传统的前端 SPA + 后端 API 分离，而是两个职责不同的服务，后续通过统一入口/API Gateway 收敛对外端口与入口管理。

## 2. 服务职责

### Web（React Router 全栈应用）

- 短链跳转：按 `slug` 查找链接并重定向
- 密码保护链接验证：密码表单、reCAPTCHA 校验、`argon2` 验密后跳转
- 有效期校验：链接不存在 / 已过期 / 受密码保护的页面状态
- 客户端访问统计：记录 UA、客户端类型、IP 地址及其他访问信息
- 对应现有代码：`apps/web/app/routes/link.tsx`、`apps/web/app/components/PasswordForm.tsx`、`apps/web/app/lib/recaptcha.server.ts`、`apps/web/app/lib/visit.server.ts`

### API（Go 微服务）

- 给通过应用程序接入的用户提供链接添加/管理能力
- 位于 **API Gateway** 后面，不直接暴露公网
- 当前阶段只做 Go 微服务本身；网关和开发者门户后续再定

## 3. 部署与仓库形态

- 代码放在同一个仓库（monorepo），Go 与 JS 各用原生工具链，互不干扰
- **两个服务独立构建镜像、独立容器部署、独立扩缩容**，不共享容器、文件系统、进程或环境变量文件
- 本地开发可用 `docker compose` 起 PostgreSQL 及两个服务方便调试；生产分别构建部署
- CI 可按目录路径过滤，仅构建变更的服务

### 计划中的目录结构

```text
2lnk/
├── apps/
│   └── web/                  # React Router 全栈应用
├── services/
│   └── api/                  # Go 微服务（独立 go.mod）
├── prisma/                   # 共享数据库 schema 与 migrations
├── packages/                 # 可选：共享 OpenAPI 定义、生成的 TS client 等
├── deploy/                   # Dockerfile、docker-compose、后续 APISIX 配置
├── scripts/
├── package.json              # 根级脚本 / npm workspaces（仅 JS 侧）
├── Makefile 或 Taskfile.yml  # 跨语言统一命令入口
├── .env                      # 本地环境变量（gitignored，不提交）
└── PROJECT_OVERVIEW.md
```

### 技术选型约定

- Go 模块独立放在 `services/api/go.mod`
- JS 侧沿用 npm（npm workspaces，沿用现有 `package-lock.json`）
- 不引入 Nx/Turborepo 等重型 monorepo 工具，使用根 `Makefile`/`Taskfile` 即可
- 数据库 schema 与迁移先由 **Prisma** 统一管理，Go 侧后续使用 `pgx` / `sqlc` 等访问同一数据库
- Web 使用 **HeroUI v3**（`@heroui/react` / `@heroui/styles`）

## 4. 数据库

- 使用 PostgreSQL
- 本地连接串已写入项目根目录 `.env` 的 `DATABASE_URL`（不入库、不写入文档）
- 现有 Prisma 模型：`User`、`Link`、`Log`、`Key`
  - `Link`：`url`、`slug`、`password`、`expiresAt` 等
  - `Log`：`ipAddress`、`userAgent`、`country`、`city`、`clientType`、`deviceType`、`os`、`browser` 等访问记录
  - `User` / `Key`：用户与应用密钥相关结构
- 如果 Web 与 Go API 共用数据库，需要保持迁移来源单一，避免两边各自改表结构

## 5. 暂缓 / 后续再定

- **开发者门户**
- **API Gateway**（可能使用 APISIX，目前未定）
- **统一 token / 认证体系**：设想是由开发者门户统一签发 token，网关统一校验，下游服务不各自持有 token；具体方案后续再设计
- **Logto**：已确认不会使用，相关 SDK 已移除
- 网关鉴权方式（如 APISIX `key-auth` / JWT / forward-auth）后续再确定

## 6. 当前项目状态

- Web 已从 Next.js 迁移为 React Router v7 全栈应用（Vite、HeroUI v3、Tailwind CSS v4）
- 访问统计已补齐 `clientType`、`deviceType`、`os`、`browser` 字段，并支持 MaxMind `.mmdb` 本地 GeoIP 解析（自动下载 + 每日定时更新）
- Go API 已实现链接管理（Gin + pgx）：提供 `/healthz`、`/readyz`、链接 CRUD 与访问日志查询，当前信任网关注入的 `X-User-Id` 请求头
- Prisma 7 + `@prisma/adapter-pg`，Prisma Client 生成到 `apps/web/app/lib/prisma`
- 已安装的 OpenCode skills：`heroui-react`、`heroui-theming`、`react-router`、`prisma-cli`、`prisma-client-api`、`prisma-orm-setup`、`prisma-driver-adapter-implementation`
- HeroUI v3 / 迁移文档已拉取到 `.heroui-docs/`
- `.env` 已配置 `DATABASE_URL`、reCAPTCHA 相关变量（gitignored）

## 7. 下一步

1. ~~按上述结构重构仓库目录~~（已完成）
2. ~~将 Web 从 Next.js 重写为 React Router（全栈模式）~~（已完成）
3. ~~搭建 Go API 微服务骨架~~（已完成）
4. 后续再推进开发者门户、API Gateway 与统一 token 方案、更多业务接口实现
