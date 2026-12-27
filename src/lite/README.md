# qtcloud-code lite（编程云轻量入口）

编程云的轻量客户端，提供「助手」与「代码」两个页面：

- 助手（`#assistant`，默认）：带代码库/交付物上下文的对话，走 provider 的 `/assistant/sessions/{sessionId}/messages`（SSE）；可查看并确认写回 Agent 沙箱中的交付物变更；
- 代码（`#code`）：按代码库 → 交付物 → 文件逐级浏览，HTML 文件用 iframe（`srcdoc` + `sandbox="allow-scripts"`）渲染，其余文件按文本展示。

顶部「连接」只保存服务地址（本地键 `qtcloud-code-lite.connection`）；访问凭据走身份云登录（`react-quanttide-auth` / `quanttide-auth`，账号密码换 `Authorization: Bearer` 令牌，令牌由身份云客户端保存在 `quanttide-auth-jwt`）。原根路径的系统架构图已迁到 Studio 的「架构」页；旧 HTML 预览页已下线，能力并入「代码」页。

- 域名：`lite.code.cloud.quanttide.com`（CDN → OSS 桶 `qtcloud-code-lite`）
- 部署：`.github/workflows/deploy-lite.yml`，推 `lite/*` tag 触发；基础设施见 `manifests/terraform/lite.tf`

## 目录

- `src/App.tsx`：两个页面的导航与连接配置
- `src/api/codeClient.ts`：provider 代码库/交付物/文件与 assistant 接口客户端
- `src/pages/AssistantPage.tsx`：助手页（SSE 对话、变更检查与写回）
- `src/pages/CodePage.tsx`：代码页（文件浏览、HTML 预览与文本查看）

## 开发与验收

```bash
npm ci
npm run dev
npm test && npm run lint && npm run build
```
