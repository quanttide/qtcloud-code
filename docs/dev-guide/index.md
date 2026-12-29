# 开发指南

面向维护 qtcloud-code 的开发者。本文以 MVP 目标面为主线：**创建应用、修改应用、运行应用**；同时标明当前实现与目标面的差距，避免把旧模型继续当主线扩展。

## 目标架构

```text
Lite / CLI / Studio（内部调试）
        │
        ▼
Provider（应用、代码、manifest、发布快照、assistant 会话）
        │
        ▼
Runtime（运行草稿/发布快照 + 最小表单/表格 + 记录存储）
```

- **Provider**：维护两个基本概念 `Codebase` 与 `Application`；代码库保存源码与 `app.yaml`，应用引用代码库并保存发布快照；承接 assistant 会话的 AI 修改；提供 `run` / `publish` 动作。
- **Runtime**：自包含运行应用；提供 manifest 校验、记录 CRUD 与表单/表格渲染/SDK；不依赖办公云。
- **CLI**：供 AI Agent 创建、拉取、修改、校验、运行、发布应用；原有 audit/review/reflect/assess 保留为开发辅助。
- **Lite**：用户入口，应用列表 → 应用详情（对话 + 预览 + 发布）。
- **Studio**：内部预览/调试工具，保留「预览」「架构」；不占 MVP 主链路。
- **Site**：介绍页，对外说明三个核心功能。

## 当前实现与目标面的差距

| 领域 | 当前实现（迁移期） | MVP 目标 |
|:-----|:-------------------|:---------|
| Provider 模型 | `codebase → deliverable → files`，带 `contract` / `verification` / 提交闸门 | 保留 `codebase`，新增 `application`（引用 codebase）；代码库直挂文件 + 应用发布快照；旧 `deliverable` 面冻结 |
| Provider 能力 | 代码库/交付物/文件/契约/自查与 assistant | 增加代码库 `files`、`applications`、`run`、`publish`，assistant 上下文改为 `codebase` |
| Runtime | 无独立运行环境；Lite/Studio 仅单文件 HTML `srcdoc` 预览 | 新增 `src/runtime`：多文件草稿/发布运行、记录 CRUD、表单/表格 |
| CLI | audit / review / reflect / assess / scaffold / refactor | 新增 `app create/pull/push/validate/run/publish` |
| Lite | 「助手」「代码」两页，按代码库/交付物/文件浏览 | 「应用」列表与详情，对话修改、预览、发布 |
| 身份与存储 | 身份云服务 JWT；file/OSS 存储；assistant 经 qtcloud-pi | 继续复用；新增 Runtime 记录存储 |

迁移原则：

1. **先建新面，再删旧面**：先上线 `codebase files`、`applications`、Runtime 与 `app` 命令，旧接口暂时保留；验收后统一删除，避免长期两套模型。
2. **冻结而非继续投资**：不再给 contract / verification / submit gate / assembled 状态加功能，也不在 Lite 暴露代码库与交付物概念。
3. **复用成熟件**：现有 `internal/store`、`internal/pi`、`internal/auth`、assistant SSE 与 Lite 流式解析直接复用，只改上下文对象与写回路径。

## 仓库结构

```text
qtcloud-code/
├── src/provider/     Go：代码库/应用/文件/manifest/发布快照、assistant、鉴权
├── src/runtime/      Go（新增）：应用运行、表单/表格、记录存储
├── src/lite/         Vite + React：应用列表与应用详情
├── src/cli/          Rust：app 生命周期命令 + 既有质量工具
├── src/studio/       Flutter Web：内部预览/调试与架构页
├── src/site/         Vite + React：介绍页
├── manifests/terraform/  阿里云资源
├── docs/             本文档站（四分区）
└── .github/workflows/    构建、门禁与部署
```

## MVP 核心流程

### 创建应用

1. Lite 或 CLI 调 `POST /applications` 创建应用（`name`、`title`、`description`；缺省同时创建同名代码库）。
2. AI 生成 `app.yaml`（实体、字段、视图）与页面/逻辑代码；写回代码库草稿。
3. Provider `POST /applications/{app}/run` 返回预览地址；Runtime 读取绑定代码库的草稿文件并运行。

### 修改应用

1. 用户在 Lite 对话中提反馈；Provider assistant 把绑定代码库的草稿文件与 `app.yaml` 同步到 Agent 沙箱，流式返回修改。
2. 变更对比后写回代码库草稿；草稿更新不影响已发布快照。
3. 预览立即反映草稿；确认后重新发布。

### 运行与发布

1. Runtime 用同一套记录存储承载草稿与发布应用的读写，按 app 隔离（`applications/<app>/records/`）。
2. `POST /applications/{app}/publish` 把绑定代码库的当前草稿冻结为 `applications/<app>/published/<version>/` 快照（含代码与 manifest）。
3. Runtime 在 `/a/{app}/` 提供发布访问地址，在 `/preview/{app}/` 提供草稿预览。
4. 发布返回 `access_url` 与版本号；访问链接默认可分享，MVP 不做账号/角色权限。

## 自包含的最小结构

- **manifest**：显式声明实体、字段、类型、引用与表单/表格视图；AI 先写结构再写页面。
- **记录存储**：每个实体按记录存 JSON（如 `applications/<app>/records/<entity>/<id>.json`），提供列表、创建、更新、查询的最小 API。
- **表单/表格**：Runtime 按 manifest 的 `views` 渲染标准表单/表格，或向生成的应用提供薄 JS SDK。
- **不依赖办公云**：不调用 qtcloud-work 或任何外部表单/表格服务。
- **不做**：低代码编辑器、组件市场、工作流引擎、复杂权限系统。

## 各端位文档

| 文档 | 内容 |
|:-----|:-----|
| [provider](provider.md) | Codebase / Application 模型、目标接口、assistant 改造与旧面冻结 |
| [runtime](runtime.md) | 运行环境职责、记录存储、manifest、表单/表格与部署 |
| [lite](lite.md) | 应用工作台页面与对现有助手/预览代码的复用 |
| [cli](cli.md) | `app` 命令组与既有质量工具 |
| [studio](studio.md) | 内部预览/调试与架构页维护 |
| [site](site.md) | 介绍页更新方向 |

## 验收

MVP 验收脚本：

1. 创建 `class-manager` 应用，输入「做一个班级管理应用」；
2. AI 生成 manifest（班级、学员、记录）与前端代码；
3. 预览创建班级、登记学员、查询记录；
4. 发布后拿到访问链接；
5. 另一浏览器打开链接，重复一次操作，刷新后数据仍在。

本地校验（现有端位）：

| 端位 | 校验命令 |
|:-----|:---------|
| provider | `cd src/provider && gofmt -l . && go vet ./... && go test ./...` |
| lite | `cd src/lite && npm ci && npm test && npm run lint && npm run build` |
| studio | `cd src/studio && dart format --set-exit-if-changed lib test && flutter analyze && flutter test` |
| cli | `cd src/cli && cargo test` |
| site | `cd src/site && npm ci && npm run lint && npm run build` |
| runtime | 新增后采用 Go 测试与启动冒烟：`go test ./...` + 预览/发布/记录 CRUD 端到端 |

## 文档写作

- 本目录按四分区组织：`intro/` 介绍、`user-guide/` 用户指南、`dev-guide/` 开发指南、`api-references/` 接口与页面参考。
- 中文引号使用「」；网址写全为 `<https://...>`；代码块标注语言。
- 未实现的协议在文档中标明「MVP 目标」；已实现但准备下线的旧面在 dev-guide 中说明迁移状态。
