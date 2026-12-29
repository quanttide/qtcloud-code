# lite 开发指南

`src/lite` 是编程云 Lite（Vite + React + TypeScript）：面向日常使用的轻量客户端，只有「助手」与「代码」两页。页面参考见 [lite 页面参考](../api-references/lite.md)。

## 定位与边界

- 用身份云账号登录，请求带 `Authorization: Bearer <访问令牌>`；顶部只配置服务地址；
- 助手页带代码库/交付物上下文调用 assistant SSE 会话，查看并确认写回交付物变更；
- 代码页按代码库 → 交付物 → 文件浏览，HTML 用 iframe（`srcdoc` + `sandbox="allow-scripts"`）渲染，其余文件按文本展示；
- 不做代码编辑表单、提交装配与登录注册；不直连 OSS；凭据不进入 URL；
- 原根路径系统架构图已迁到 Studio 的「架构」页，旧 `#preview` 预览页已下线并入「代码」页。

## 页面与路由

- `src/App.tsx`：外壳与状态。两个一级按钮「助手」「代码」；hash 路由 `#assistant`（默认）与 `#code`；顶部「连接配置」输入服务地址并保存；登录区未登录时输入身份云账号/密码，已登录显示昵称或用户名与「退出登录」。
- 登录使用 `react-quanttide-auth` 的 `useAuth`：`auth.login(username, password)` 换取令牌，`auth.token` 供接口客户端使用，`auth.logout()` 退出。
- 服务地址本地键 `qtcloud-code-lite.connection`（`saveConfig` 只保存 `baseUrl`）；令牌由身份云客户端保存（`quanttide-auth-jwt`）。

## 接口客户端

`src/api/codeClient.ts` 收敛所有 provider 请求：

| 动作 | 接口 |
|:-----|:-----|
| 列代码库 | `GET /codebases` |
| 列交付物 | `GET /codebases/{codebase}/deliverables` |
| 列文件 | `GET /codebases/{codebase}/deliverables/{deliverable}/files` |
| 读文件 | `GET /codebases/{codebase}/deliverables/{deliverable}/files/{path}` |
| 发送消息 | `POST /assistant/sessions/{sessionId}/messages`（SSE） |
| 查变更 | `GET /assistant/sessions/{sessionId}/deliverable/changes?codebase=&deliverable=` |
| 写回 | `POST /assistant/sessions/{sessionId}/deliverable/apply` |
| 释放会话 | `DELETE /assistant/sessions/{sessionId}` |

- 基址默认 `https://api.quanttide.com/qtcloud-code`，`normalizeBaseUrl` 去尾斜杠；
- 请求头带 `Accept` 与 `Authorization: Bearer ${token}`；
- 错误统一为 `ApiError`（`status`、`code`、`message`），SSE `event: error` 也转为 `ApiError`；
- SSE 解析按空行切块，取 `event` 与多行 `data:`；支持 `token` 事件的 `text`（或 `delta` / `content` / `message` / `output`），`done` 结束；有 `ReadableStream` 时逐块读取，否则回退整体文本解析；
- `newSessionId()` 生成 `s` + 时间 base36 + 随机串，满足服务端 `^[A-Za-z0-9][A-Za-z0-9_-]*$`。

## 助手页

`src/pages/AssistantPage.tsx`：

- 进入或配置变化时拉代码库，默认选中第一个代码库与第一个交付物；支持选「不指定」；
- 发送消息时把当前代码库/交付物写入请求体，文本逐段追加到当前助手消息；发送中禁用发送按钮；
- 发送完成后若两侧都已选，自动拉一次变更；也可手动点「检查变更」；
- 待写回变更按新增/修改/删除列出，点「应用到交付物」调用 apply 并清空列表、显示已写回数量；
- 「新会话」释放旧会话（失败不阻塞）并清空消息、变更与提示；
- 空态文案指向输入框；聊天区自动滚动到底部。

## 代码页

`src/pages/CodePage.tsx`：

- 进入或配置变化时按 `listCodebases → listDeliverables → listFiles → fetchFileText` 链式加载并默认选中第一项；
- 切换代码库会重置交付物与文件；切换交付物会重载文件；切换文件重读正文；
- HTML 文件（`.html` / `.htm`）放入 `iframe` 的 `srcdoc`，`sandbox="allow-scripts"`；其他文件放入 `<pre>`；
- 「刷新」重新走整条加载链；
- 当前单文件 HTML 预览，跨文件相对资源留待 provider 预览增强。

## 测试

```bash
cd src/lite
npm ci
npm test && npm run lint && npm run build
```

- `src/App.test.tsx`：导航切换与连接配置保存；
- `src/pages/AssistantPage.test.tsx`：mock fetch 走通代码库/交付物加载、SSE 流式回复、变更检查与写回；
- `src/pages/CodePage.test.tsx`：mock fetch 走通三级选择、HTML iframe 渲染与文本展示；
- 测试环境 `jsdom`（`vitest.config.ts`），静态检查 `oxlint`。

## 构建与部署

- 产物 `dist/` 不入库，由 `.github/workflows/deploy-lite.yml` 在推 `lite/*` tag 时 `npm ci && npm test && npm run build`，上传 OSS 桶 `qtcloud-code-lite`（产物长缓存、入口 no-cache）并刷新 CDN；
- 域名 `lite.code.cloud.quanttide.com`，基础设施见 `manifests/terraform/lite.tf`；
- 访问凭据走身份云登录，令牌由身份云客户端管理；连接配置只存服务地址。
