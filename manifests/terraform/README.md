# qtcloud-code 基础设施（Terraform）

管理编程云两个前端端位的云上资源：

| 端位 | OSS 桶 | CDN 域名 | 发布触发 |
|------|--------|----------|----------|
| site（介绍页） | `qtcloud-code-site` | `code.cloud.quanttide.com` | `site/*` tag |
| lite（只读展示） | `qtcloud-code-lite` | `lite.code.cloud.quanttide.com` | `lite/*` tag |

## 远程状态

```bash
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-code/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
```

## 证书

- `code.cloud.quanttide.com`：复用 `*.cloud.quanttide.com` 泛域名证书
- `lite.code.cloud.quanttide.com`：四层子域，acme.sh 单域名证书，续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-lite.sh`

## 首次上线说明

2026-12-07 首次上线时 terraform provider 从 GitHub 下载被限流，本清单的资源由 aliyun CLI / ossutil
按同一配置手工创建；待 provider 可装后 `terraform import` 收敛 state。
