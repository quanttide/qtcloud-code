# Changelog

本 scope 为 `lite`（编程云只读展示站），版本号与 tag 由用户定；发布走 `lite/*` tag 触发 `deploy-lite.yml`。

## [Unreleased]

### Added

- 初始化展示站：能力、检测规则（含阈值）、支持语言、需求对照四节，契约 `src/models/product.ts`
- 「文案不改写」守卫测试：页面条目须在产品档案 YAML 里逐字命中
- `manifests/terraform/lite.tf`：OSS 桶 `qtcloud-code-lite` + CDN `lite.code.cloud.quanttide.com` + DNS
