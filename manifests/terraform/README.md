# qtcloud-code 基础设施（Terraform）

管理编程云四个端位的云上资源：

| 端位 | 资源 | 域名 / 地址 | 发布触发 |
|------|------|-------------|----------|
| site（介绍页） | OSS 桶 `qtcloud-code-site` + CDN | `code.cloud.quanttide.com` | `site/*` tag |
| lite（只读展示） | OSS 桶 `qtcloud-code-lite` + CDN | `lite.code.cloud.quanttide.com` | `lite/*` tag |
| studio（工作台） | OSS 桶 `qtcloud-code-studio` + CDN | `studio.code.cloud.quanttide.com` | `studio/*` tag |
| provider（服务端） | FC 3.0 容器函数 `qtcloud-code-prod` + 私有桶 `qtcloud-code-provider` | API 网关接入前的 FC HTTP 触发器 | `provider/*` tag |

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

## 证书

- `code.cloud.quanttide.com`：复用 `*.cloud.quanttide.com` 泛域名证书
- `lite.code.cloud.quanttide.com`：四层子域，acme.sh 单域名证书，续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-lite.sh`
- `studio.code.cloud.quanttide.com`：四层子域，acme.sh 单域名证书，续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-studio.sh`

## 首次上线说明

2026-12-07 首次上线时 terraform provider 从 GitHub 下载被限流，本清单的资源由 aliyun CLI / ossutil
按同一配置手工创建；待 provider 可装后 `terraform import` 收敛 state。
