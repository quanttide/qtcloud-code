# qtcloud-code lite（编程云轻量入口）

编程云的用户应用工作台：**应用列表 → 应用详情（对话 + 预览 + 发布）**。

- 应用列表（`#/apps`，默认）：`GET /applications` 展示应用卡片（标题、状态、更新时间、访问链接）；空态引导创建；创建表单（应用标识、标题、说明、首条需求）调 `POST /applications` 后进入详情并自动发送首条需求；
- 应用详情（`#/apps/{app}`）：对话走 `/assistant/sessions/{id}/messages`（SSE）并可在 `codebase/changes` / `codebase/apply` 写回；预览按 `POST /applications/{app}/run` 的 `preview_url` 嵌入 Runner 多文件 iframe；发布调 `POST /applications/{app}/publish` 并展示/复制访问链接。

顶部「连接」只保存服务地址（本地键 `qtcloud-code-lite.connection`）；访问凭据走身份云登录（`react-quanttide-auth` / `quanttide-auth`，账号密码换 `Authorization: Bearer` 令牌，令牌由身份云客户端保存在 `quanttide-auth-jwt`）。旧「助手」「代码」页已下线。

- 域名：`lite.code.cloud.quanttide.com`（CDN → OSS 桶 `qtcloud-code-lite`）
- 部署：`.github/workflows/deploy-lite.yml`，推 `lite/*` tag 触发；基础设施见 `manifests/terraform/lite.tf`

## 目录

- `src/App.tsx`：应用列表/详情路由（`#/apps` / `#/apps/{app}`）与连接配置、身份云登录
- `src/api/codeClient.ts`：应用、代码库文件、assistant `codebase/*`、run/publish 与错误本地化
- `src/pages/ApplicationListPage.tsx`：应用列表与创建应用
- `src/pages/ApplicationDetailPage.tsx`：应用详情（对话写回、预览 iframe、发布）

## 开发与验收

```bash
npm ci
npm run dev
npm test && npm run lint && npm run build
```
