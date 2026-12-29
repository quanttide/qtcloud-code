# lite 开发指南

`src/lite` 是编程云 Lite（Vite + React + TypeScript）。MVP 目标下，它是用户的应用工作台：**应用列表 → 应用详情（对话 + 预览 + 发布）**。页面参考见 [lite 页面参考](../api-references/lite.md)。

> **迁移状态**：`0.1.0-alpha.10` 已升级为应用工作台：应用列表（`#/apps`）→ 应用详情（`#/apps/{app}`：对话与写回、Runner 多文件预览 iframe、发布与链接）；旧「助手」「代码」页已下线，旧接口函数与单文件 `srcdoc` 预览已移除。
>
> **已知接缝（待 `provider/v0.1.0-alpha.10`）**：Provider 当前只验身份云服务 JWT，Lite 提交的用户登录令牌会被 `401`；用户令牌接入后需重跑全链路。

## 目标定位

- 普通用户只看到「应用」：新建应用、继续对话修改、预览、发布拿链接；
- 不向普通用户暴露代码库、交付物、文件树、契约、校验结果等开发者概念；代码库仅在后台承载代码，通过应用对象里的 `codebase` 字段间接定位；
- 保留身份云账号登录（`react-quanttide-auth` / `quanttide-auth`），请求带 `Authorization: Bearer`；
- 令牌由身份云客户端管理；本地只保存服务地址（键 `qtcloud-code-lite.connection`）。

## 目标页面

### 应用列表

- 进入默认页，列出当前账号可见的应用（`GET /applications`）；
- 空态显示引导与「创建应用」按钮；
- 每张卡片显示标题、说明、状态（草稿 / 已发布）与最近更新时间；有访问链接时提供打开入口；
- 支持从卡片直接进入应用详情。

### 创建应用

- 输入名称（slug，小写字母/数字/连字符）、标题、可选说明与需求描述；
- 调 `POST /applications` 创建应用（缺省同时建立同名代码库），再通过 assistant 会话发送首条需求消息；
- 第一轮生成完成后自动进入预览；失败保留输入并显示可理解的错误。

### 应用详情

三块内容：

1. **对话区**：复用现有 `AssistantPage` 的流式消息、会话标识与新会话逻辑；从 `GET /applications/{app}` 取得 `codebase`，请求体改为 `{message, codebase}`；回复结束后拉 `codebase/changes`，展示待写回变更，确认后调 `codebase/apply` 写回草稿；
2. **预览区**：读取 `preview_url`，渲染当前草稿；优先嵌入 Runner 多文件预览（iframe），不再只限单文件 `srcdoc`；
3. **发布区**：显示发布状态与访问链接；点「发布」调 `POST /applications/{app}/publish`，成功后展示/复制链接；再次发布覆盖快照并更新链接指向。

## 复用与改造现有代码

| 现有文件 | 迁移做法 |
|:---------|:---------|
| `src/App.tsx` | 已改为应用列表与应用详情路由（`#/apps` / `#/apps/{app}`）；保留连接配置与身份云登录区 |
| `src/pages/AssistantPage.tsx` | 已删除；对话与写回逻辑并入 `ApplicationDetailPage.tsx` |
| `src/pages/CodePage.tsx` | 已删除，退出 MVP 主流程 |
| `src/api/codeClient.ts` | 保留请求封装、`ApiError`、SSE 解析；接口已改为 `/applications*`、`/codebases/{codebase}/files*`、`/assistant/sessions/{id}/codebase/*`、`run`、`publish`，并补 `userFacingError` 本地化错误 |
| 旧架构图/文件预览 | 架构图已移到 Studio；文件列表不再作为一级页面 |

## SSE 与错误

- 沿用现有 SSE 解析：按空行切块，读取 `event` 与 `data`，支持 `token` 文本与 `done` 结束；`event: error` 转为可读错误；
- 常见提示：未登录跳转登录；`401` 提示重新登录；`404` 提示应用不存在；`409`（发布冲突/旧状态）提示刷新重试；`422`（manifest 校验失败）展示具体结构错误；
- 不把 HTTP 状态码与堆栈直接展示给普通用户。

## 校验

```bash
cd src/lite
npm ci
npm test && npm run lint && npm run build
```

现有测试覆盖导航与连接配置、assistant 流式与写回、代码浏览与 iframe；升级后改为覆盖：应用列表、创建应用、应用详情对话写回、预览地址展示、发布并展示链接。

## 构建与部署

- 产物 `dist/` 不入库，`.github/workflows/deploy-lite.yml` 在 `lite/*` tag 时构建、测试并上传 OSS 桶 `qtcloud-code-lite`，刷新 CDN；
- 域名 `lite.code.cloud.quanttide.com`，基础设施见 `manifests/terraform/lite.tf`。
