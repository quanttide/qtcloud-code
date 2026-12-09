# Changelog

本 scope 为 `lite`（编程云只读展示站），版本号与 tag 由用户定；发布走 `lite/*` tag 触发 `deploy-lite.yml`。

## [Unreleased]

### Fixed

- 删掉 Site → 内容桶那条并不存在的依赖：Site 的招生文案是仓内 `data/*.md`，构建期打进包，运行时不发任何请求；OSS 只作为它的部署目标桶（`qtclass-site`），与内容桶 `qtclass-provider` 是两回事。内容桶节点相应改名并收短元信息

### Changed

- 重写为只有架构图：删掉能力、检测规则、支持语言、需求对照四节与「谁调谁」清单，页面上除图内标签外没有别的文字；节点放大（236×66），访问面顺序改为 Lite / Studio / Site / CLI 以消除连线交叉
- 产品档案数据（`data/product/`、`models/product.ts` 及其守卫）随文字一并移除，只留 `data/architecture/`

### Added

- 新增「系统构成 · 量潮课堂」一节：分层构图（访问面 / 数据面 / 支撑）画四个端位、系统级网关、数据面、OSS 内容与报名字典、身份与教程仓；图下按「谁调谁」逐条给调用关系，再逐件交代职责、入口、接口、输入与部署触发
- 事实取自 qtclass 仓的端位 README、deploy workflow 与 Terraform（FC / OSS），并加守卫测试：域名须在 workflow 逐字命中、接口路径与桶名须在 provider README 命中

### Added

- 初始化展示站：能力、检测规则（含阈值）、支持语言、需求对照四节，契约 `src/models/product.ts`
- 「文案不改写」守卫测试：页面条目须在产品档案 YAML 里逐字命中
- `manifests/terraform/lite.tf`：OSS 桶 `qtcloud-code-lite` + CDN `lite.code.cloud.quanttide.com` + DNS
