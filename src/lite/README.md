# qtcloud-code lite（编程云一览）

编程云的只读展示站：一屏一张四层架构图——谁在用 → 从哪进 → 谁在干活 → 背后靠谁。层序即依赖方向，层内不画连线；同一层里量潮课堂与量潮数据用虚线框分区。

- 域名：`lite.code.cloud.quanttide.com`（CDN → OSS 桶 `qtcloud-code-lite`）
- 部署：`.github/workflows/deploy-lite.yml`，推 `lite/*` tag 触发；基础设施见 `manifests/terraform/lite.tf`

## 契约

- 形状：`src/models/architecture.ts`——`Diagram.columns` 定分层、`groups` 定层内虚线分区、`Node` 定 name（中文名 + 括号真名）/ detail（一句通俗解释）/ meta（技术标识）
- 内容：`data/architecture/qtclass.ts`，一个文件一张图
- 文案口径以用户定义为准：服务端 / 小程序 / 工作台 / 命令行工具 / 账号系统；每个节点三行上屏（中文名、括号真名、一句通俗解释），域名与接口等技术标识只进悬停（SVG `<title>`），不占正行

## 事实守卫

`tests/architecture-source.test.ts` 把图上事实钉回源仓：端位域名在 qtclass 仓的 deploy workflow 里逐字命中，接口路径与桶名在 provider README 命中，qtdata 侧事实回 qtcloud-data 仓核对；源仓工作副本不在时整组跳过。`src/models/architecture.test.ts` 锁契约：四层、每节点必须有通俗解释、不得出现自造组件名。

## 开发与验收

```bash
npm ci
npm run dev
npm test && npm run lint && npm run build
```
