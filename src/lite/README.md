# qtcloud-code lite（编程云一览）

编程云的只读展示端：一屏四分——能力、检测规则、支持语言、它替谁解决什么。

- 域名：`lite.code.cloud.quanttide.com`（CDN → OSS 桶 `qtcloud-code-lite`）
- 内容正本：`.quanttide/product/product-profile.yaml` 与 `product-features.yaml`
- 部署：`.github/workflows/deploy-lite.yml`，推 `lite/*` tag 触发；基础设施见 `manifests/terraform/lite.tf`

## 契约

`src/models/product.ts` 定形状（能力 / 规则 / 语言 / 需求），内容在 `data/product/` 一文件一对象。
文案不改写：`tests/product-source.test.ts` 逐句在 YAML 正本里做包含比对，正本不在时整组跳过。

## 开发与验收

```bash
npm ci
npm run dev
npm run build
npm run lint
npm test
```
