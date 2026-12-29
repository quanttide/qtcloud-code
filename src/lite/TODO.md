# lite TODO（技术实现与预发布任务）

> **分工（2026-12-29）**：本文件承载 Lite **技术实现与预发布任务**；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局版本批次见根 [TODO.md](../../TODO.md)。

## 当前基线

- 版本：无版本字段（CHANGELOG 定版 `0.1.0-alpha.10`）；最新 tag `lite/v0.1.0-alpha.10`（已部署并线上回读）。
- 已有：应用列表、创建应用（含首条需求）、应用详情（对话与写回 + Runner 多文件预览 iframe + 发布与链接复制）、身份云登录、连接配置（仅服务地址）；旧「助手 / 代码」页已下线。
- 目标面：应用列表 → 应用详情（对话 + 预览 + 发布）。

## 目标契约与页面

- API：`GET/POST /applications`、`GET /applications/{app}`、`POST /applications/{app}/run`、`POST /applications/{app}/publish`；对话 `POST /assistant/sessions/{sessionId}/messages` 请求体 `{message, codebase}`；`GET .../codebase/changes?codebase=`；`POST .../codebase/apply`；调试读文件 `GET /codebases/{codebase}/files/{path}`。
- 页面：应用列表（空态、创建入口、状态与访问链接）；创建应用（slug/标题/说明/需求，创建后发送首条需求）；应用详情三块（对话与待写回变更、Runner 多文件预览 iframe、发布状态与链接）；错误提示本地化（401/404/409/422）。

## 预发布任务

### `v0.1.0-alpha.9`：应用列表与客户端

- [x] 应用列表页：`GET /applications`、空态与创建入口、卡片展示状态/更新时间/访问链接
- [x] 创建应用流程：`POST /applications`（从应用详情取得 `codebase`）并发送 assistant 首条需求消息
- [x] API 客户端迁移到 `/applications*`、`/codebases/{codebase}/files*`、`/assistant/sessions/{id}/codebase/*`、`run`、`publish`
- [x] 保留连接配置与身份云登录区；`src/App.tsx` 改为应用列表/详情路由

### `v0.1.0-alpha.10`：应用详情闭环

- [x] 对话区复用现有助手流式逻辑，请求体改 `{message, codebase}`；变更展示与写回 `codebase/changes` / `codebase/apply`
- [x] 预览区嵌入 Runner 多文件预览（读取 `preview_url`，iframe），不再仅单文件 `srcdoc`
- [x] 发布区：`POST /applications/{app}/publish`，展示/复制访问链接；再次发布更新链接指向
- [x] 一级「代码」页退出 MVP 主流程（已删除旧页）
- [x] 测试：应用列表、创建应用、对话写回、预览地址展示、发布并展示链接；错误提示本地化
- [x] 闸门：`cd src/lite && npm test && npm run lint && npm run build`（oxlint 仅保留 2 条 effect setState 提示性 warning，0 error）

### `v0.1.0-alpha.11`：真实登录与全链路

- [ ] 适配 Provider `v0.1.0-alpha.10` 的用户令牌接入（或 BFF 定案）；确认登录后无需手工输入服务令牌即可工作
- [ ] 入口文案清理：`src/lite/index.html` 的 title / meta 从旧「系统构成」改为编程云 MVP 定位
- [ ] 与 Provider 联调真实链路：登录 → 创建应用 → 发送需求（assistant SSE）→ 写回变更 → 预览 → 发布 → 访问链接
- [ ] 未登录/令牌过期/错误码提示复核；测试补用户令牌路径
- [ ] 闸门与部署回读（`lite/*` tag）

### 发布与收口

- [x] CHANGELOG 定版；tag 触发 `deploy-lite.yml` 并线上回读（`lite/v0.1.0-alpha.10`）
- [ ] 文档 `docs/dev-guide/lite.md`、`docs/api-references/lite.md` 与实现对齐

## 阻塞缺陷（Lite 侧）

- 普通用户界面暴露代码库/交付物/文件树/契约等不应出现的概念或内部错误堆栈。
- 写回后预览不更新；发布动作自动触发或发布后不显示链接。
- 身份云令牌被保存到本地配置或拼进 URL；未登录仍可操作。
