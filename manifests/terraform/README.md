# qtcloud-code 基础设施（Terraform）

管理编程云五个端位的云上资源：

| 端位 | 资源 | 域名 / 地址 | 发布触发 |
|------|------|-------------|----------|
| site（介绍页） | OSS 桶 `qtcloud-code-site` + CDN | `code.cloud.quanttide.com` | `site/*` tag |
| lite（只读展示） | OSS 桶 `qtcloud-code-lite` + CDN | `lite.code.cloud.quanttide.com` | `lite/*` tag |
| studio（工作台） | OSS 桶 `qtcloud-code-studio` + CDN | `studio.code.cloud.quanttide.com` | `studio/*` tag |
| provider（服务端） | FC 3.0 容器函数 `qtcloud-code-prod` + 私有桶 `qtcloud-code-provider` | API 网关 `/qtcloud-code` | `provider/*` tag |
| runner（运行环境） | FC 3.0 容器函数 `qtcloud-code-runner-prod` + 私有桶 `qtcloud-code-runner` + CDN | `run.code.cloud.quanttide.com` | `runner/*` tag |

## 远程状态

```bash
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-code/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
```

## provider 发布

- 基础设施：`terraform apply`（`provider.tf`，与 site/lite 共用状态 key `qtcloud-code/terraform.tfstate`）
- 构建上传：`.github/workflows/deploy-provider.yml`（推送 tag `provider/*` 触发 → go vet/test → 构建镜像推 ACR → terraform apply -target → 回读 `/healthz`）
- 环境变量：`QTCLOUD_CODE_STORE_DRIVER=oss`、`QTCLOUD_CODE_STORE_PATH=qtcloud-code-provider`、`QTCLOUD_CODE_OSS_*`（AK/SK 由 workflow 从 org secrets 注入，明文落 tfstate）、`QTCLOUD_CODE_AUTH_JWKS_URL`（默认 `https://api.quanttide.com/qtcloud-auth/jwks`，用于验身份云服务 JWT）
- 当前骨架不调用 qtcloud-pi、未挂 VPC；接入 assistant 与 pi 时再读取 `quanttide-platform/terraform.tfstate` 的 VPC、交换机与安全组

## runner 发布

- 基础设施：`runner.tf`（私有桶 `qtcloud-code-runner`、FC 函数 `qtcloud-code-runner-prod`、CDN 加速域名 `run.code.cloud.quanttide.com` 回源到 FC HTTP 触发器、DNS CNAME）
- 入口：FC 自定义域名要求域名备案到阿里云账号（`InvalidICPLicense`），当前 quanttide.com 不满足；改用 CDN 回源 FC 触发器域名，源站 Host 指向触发器（`fcapp.run`），CDN 缓存统一关（`path_based_ttl_set` `ttl=0`）避免草稿/记录响应滞留
- 构建上传：`.github/workflows/deploy-runner.yml`（推送 tag `runner/*` 触发 → go vet/test → 构建镜像推 ACR → terraform apply -target → 回读 `/healthz`）
- 环境变量：`QTCLOUD_CODE_STORE_DRIVER=oss`、`QTCLOUD_CODE_STORE_PATH=qtcloud-code-runner`、`QTCLOUD_CODE_OSS_*`、`QTCLOUD_CODE_PROVIDER_BASE_URL=https://api.quanttide.com/qtcloud-code`、`QTCLOUD_CODE_AUTH_CLIENT_ID/SECRET`（服务账号，scope `code:provider`，按 `client_credentials` 换短期令牌；由 workflow 从仓库 secrets `QTCLOUD_CODE_RUNNER_CLIENT_ID` / `_SECRET` 注入）
- 证书：acme.sh 单域名证书（`~/.acme.sh/run.code.cloud.quanttide.com_ecc`），续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-run.sh` 调 `SetCdnDomainSSLCertificate` 绑定 CDN

## API 网关路由（手工维护，不在 terraform state）

线上 `api.quanttide.com` 为阿里云 API 网关共享实例（分组 `qtcloud`，ID `34c138c4bec1405d942a57d9bb5ede37`），路由按「方法 + 路径」逐条手工维护并 `DeployApi` 到 `RELEASE`。

`provider/v0.1.0-alpha.6` 起已登记（均透传 `Authorization`；`PUT` 另透传 `If-Match`；`internal` 透传查询参数 `source`，`assistant codebase/changes` 透传 `codebase`）：

- `GET`/`POST /qtcloud-code/applications`、`GET`/`DELETE /qtcloud-code/applications/{app}`、`POST /qtcloud-code/applications/{app}/run`、`POST /qtcloud-code/applications/{app}/publish`
- `GET /qtcloud-code/codebases/{codebase}/files`、`GET`/`PUT`/`DELETE /qtcloud-code/codebases/{codebase}/files/{path}`
- `GET /qtcloud-code/internal/applications/{app}/manifest`、`GET /qtcloud-code/internal/applications/{app}/files`、`GET /qtcloud-code/internal/applications/{app}/files/{path}`
- `GET /qtcloud-code/assistant/sessions/{sessionId}/codebase/changes`、`POST /qtcloud-code/assistant/sessions/{sessionId}/codebase/apply`

注意：网关路径参数 `{path}` 只匹配单段；多段文件路径须在 URL 中以 `%2F` 编码（Provider 侧按解码后的相对路径处理）。

## 证书

- `code.cloud.quanttide.com`：复用 `*.cloud.quanttide.com` 泛域名证书
- `lite.code.cloud.quanttide.com`：四层子域，acme.sh 单域名证书，续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-lite.sh`
- `studio.code.cloud.quanttide.com`：四层子域，acme.sh 单域名证书，续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-studio.sh`
- `run.code.cloud.quanttide.com`：四层子域，acme.sh 单域名证书（`~/.acme.sh/run.code.cloud.quanttide.com_ecc`），续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-run.sh`

## 首次上线说明

2026-12-07 首次上线时 terraform provider 从 GitHub 下载被限流，本清单的资源由 aliyun CLI / ossutil
按同一配置手工创建；待 provider 可装后 `terraform import` 收敛 state。
