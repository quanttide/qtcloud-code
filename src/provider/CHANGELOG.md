# CHANGELOG

## [Unreleased]

### Added

- 初始化 provider 骨架：文件与 OSS 存储驱动、`GET /healthz`、共享令牌 `X-Qtcloud-Code-Token`
- 代码生产域 API：代码库（`/codebases`）与交付物（`/codebases/{codebase}/deliverables`）读写，交付物状态 `draft → submitted → assembled / rejected`，`POST .../submit` 提交装配
- 交付物文件读写（`.../files/{path...}`）：16 MiB 上限、`If-Match` 乐观锁、已装配后禁止修改
- `metadata.json`（schema `qtcloud.code/1`）登记本服务自己的代码库
- 部署配置：`manifests/terraform/provider.tf`（FC + 私有桶 `qtcloud-code-provider`）与 `.github/workflows/deploy-provider.yml`
