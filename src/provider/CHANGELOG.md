# CHANGELOG

## [0.1.0-alpha.4] - 2026-12-27

### Changed

- **破坏性**：鉴权从静态共享令牌改为身份云服务 JWT：业务接口须带 `Authorization: Bearer <服务令牌>`，本地验签（`internal/auth`，依赖 `quanttide-auth-toolkit` 的 `tokenverify`），校验 `iss`（默认 `https://api.quanttide.com/qtcloud-auth`）、`aud`（`qtcloud-code`）与 scope（`code:provider`）；凭据缺失或无效回 `401`，scope 不足回 `403`
- 移除 `QTCLOUD_CODE_TOKEN`、`X-Qtcloud-Code-Token` 与代码库／契约／assistant 三处共享令牌校验；改配 `QTCLOUD_CODE_AUTH_JWKS_URL`／`_PUBLIC_KEY`／`_PUBLIC_KEY_FILE`／`_ISSUER`／`_AUDIENCE`／`_SCOPE`，未配置时不挂载业务路由

## [0.1.0-alpha.3] - 2026-12-27

### Changed

- **破坏性**：契约 API 改为系统级独立接口 `GET`/`PUT`/`DELETE` `/contract`（不再挂 `/codebases/{codebase}/contract`）；契约正本从 `codebases/<代码库>/contract.yaml` 移到对象键 `contract.yaml`（桶根，全服务一份），`PUT` 响应去 `codebase` 字段

## [0.1.0-alpha.2] - 2026-12-27

### Added

- 代码库契约 API：`GET`/`PUT`/`DELETE` `/codebases/{codebase}/contract`，契约正本存对象键 `codebases/<代码库>/contract.yaml`；GET 回 YAML 原文并带 `ETag`、`Last-Modified`（未写 404）；PUT 原样存（上限 1 MiB，空正文或非合法 YAML 回 400，支持 `If-Match` 乐观锁、冲突 409 `etag_mismatch`）；DELETE 幂等 204；删代码库连带删契约

## [0.1.0-alpha.1] - 2026-12-19

### Added

- 初始化 provider：文件与 OSS 存储驱动、`GET /healthz`、共享令牌 `X-Qtcloud-Code-Token`
- 代码生产域 API：代码库（`/codebases`）与交付物（`/codebases/{codebase}/deliverables`）读写，交付物状态 `draft → submitted → assembled / rejected`，`POST .../submit` 提交装配
- 交付物文件读写（`.../files/{path...}`）：16 MiB 上限、`If-Match` 乐观锁、已装配后禁止修改
- `metadata.json`（schema `qtcloud.code/1`）登记本服务自己的代码库
- 接入 qtcloud-pi：assistant 会话接口（`/assistant/sessions/{sessionId}/messages`、删除会话、`deliverable/changes`、`deliverable/apply`），带 `codebase`/`deliverable` 的消息同步交付物文件到 Agent 沙箱并注入代码库资料清单，透传 SSE，支持变更列出与确认写回，Agent 过期重建并重试一次
- 部署配置：`manifests/terraform/provider.tf`（FC 挂平台 VPC + 私有桶 `qtcloud-code-provider`，注入 pi 基址）与 `.github/workflows/deploy-provider.yml`
- 交付物文件可由 Lite 与 Studio 读取 HTML 后在 iframe 中渲染
