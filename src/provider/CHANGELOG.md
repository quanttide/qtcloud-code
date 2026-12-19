# CHANGELOG

## [0.1.0-alpha.1] - 2026-12-19

### Added

- 初始化 provider：文件与 OSS 存储驱动、`GET /healthz`、共享令牌 `X-Qtcloud-Code-Token`
- 代码生产域 API：代码库（`/codebases`）与交付物（`/codebases/{codebase}/deliverables`）读写，交付物状态 `draft → submitted → assembled / rejected`，`POST .../submit` 提交装配
- 交付物文件读写（`.../files/{path...}`）：16 MiB 上限、`If-Match` 乐观锁、已装配后禁止修改
- `metadata.json`（schema `qtcloud.code/1`）登记本服务自己的代码库
- 接入 qtcloud-pi：assistant 会话接口（`/assistant/sessions/{sessionId}/messages`、删除会话、`deliverable/changes`、`deliverable/apply`），带 `codebase`/`deliverable` 的消息同步交付物文件到 Agent 沙箱并注入代码库资料清单，透传 SSE，支持变更列出与确认写回，Agent 过期重建并重试一次
- 部署配置：`manifests/terraform/provider.tf`（FC 挂平台 VPC + 私有桶 `qtcloud-code-provider`，注入 pi 基址）与 `.github/workflows/deploy-provider.yml`
- 交付物文件可由 Lite 与 Studio 读取 HTML 后在 iframe 中渲染
