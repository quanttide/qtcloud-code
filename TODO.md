# qtcloud-code TODO（技术实现分解与预发布节奏）

> **文件分工（2026-12-29）**
> - **[ROADMAP.md](ROADMAP.md)**：业务目标分解、每个**正式版**的业务结果与准入。
> - **本 TODO**：把业务结果翻译成跨端的**技术实现任务、数据/端点契约、预发布版本批次（alpha/beta/rc）节奏与工程闸门**。端内细单：[provider](src/provider/TODO.md) · [runner](src/runner/TODO.md) · [lite](src/lite/TODO.md) · [cli](src/cli/TODO.md) · [studio](src/studio/TODO.md) · [site](src/site/TODO.md)。
>
> **授权边界**：已授权调整各 scope 的 ROADMAP/TODO（规划层）。版本号、版本批次安排是建议；改代码可按任务推进，但改版本字段、打 tag、部署、terraform apply、生产迁移属发布动作：预发布批次本地闸门绿后按既有授权发 alpha/beta 并线上回读，正式 tag 与生产变更需用户发令。

## 0. 当前技术基线（磁盘 + 线上事实）

| 端 | 版本字段 | 最新 tag | 已有技术能力 |
| :-- | :-- | :-- | :-- |
| provider | 无常驻版本文件（CHANGELOG 定版） | `provider/v0.1.0-alpha.5` | `codebase → deliverable → files`、`contract`、`verification`、提交闸门、assistant 会话、身份云服务 JWT、file/OSS 存储 |
| lite | 无版本字段 | `lite/v0.1.0-alpha.8` | 「助手 / 代码」两页、身份云登录、assistant SSE 与写回、单文件 HTML iframe 预览 |
| studio | `pubspec.yaml` = `0.1.0-alpha.3` | `studio/v0.1.0-alpha.3` | 侧边导航「预览」「架构」、身份云登录、架构图 |
| cli | `Cargo.toml` = `0.4.0-alpha.2` | `cli/v0.4.0-alpha.2` | audit / review / reflect / assess / scaffold / refactor / contract |
| site | 无版本字段 | 无 | 旧六项能力介绍页（静态部署链路已有） |
| runner | 未建立 | 无 | 无代码，仅有规划文档 |

线上事实：provider、lite、studio、site 已有预发布部署链路（`deploy-provider.yml`、`deploy-lite.yml`、`release-studio.yml`、`deploy-site.yml`）；runner 尚未建仓/建桶/建域名。

## 1. 目标技术架构（实现锚点）

```text
Lite / CLI / Studio（内部调试）
        │
        ▼
Provider（代码库 Codebase + 应用 Application + assistant 会话 + 发布动作）
        │
        ▼
Runner（运行草稿/发布快照 + manifest + 记录 CRUD + 表单/表格）
```

### 1.1 两个基本概念

- **Codebase（代码库）**：`name`、`title`、`description`、`files`（含根目录 `app.yaml`）；文件直接挂在代码库下，assistant 与 CLI 修改草稿。保留现有 `codebase` 节点，MVP 不恢复交付物维度。
- **Application（应用）**：`name`、`title`、`description`、`codebase`（缺省同名）、`manifest`（读绑定代码库 `app.yaml`）、`status`、`preview_url`、`access_url`、`published`（`{version, published_at, url}`）、时间戳；负责运行、发布与记录归属。

### 1.2 目标契约（provider）

- 代码库：`GET/POST /codebases`、`GET/PATCH/DELETE /codebases/{codebase}`；文件直挂 `GET /codebases/{codebase}/files`、`GET/PUT/DELETE /codebases/{codebase}/files/{path...}`（`If-Match`、16 MiB）。
- 应用：`GET/POST /applications`、`GET/DELETE /applications/{app}`；`POST /applications/{app}/run`；`POST /applications/{app}/publish`。
- assistant：`POST /assistant/sessions/{sessionId}/messages` 请求体 `{message, codebase}`；`GET .../codebase/changes?codebase=`；`POST .../codebase/apply`。
- 发布前检查：`app.yaml` 合法且 `name` 与应用名一致；入口 `index.html` 存在；入口引用的相对路径资源存在（文本匹配，不执行脚本）。
- 鉴权：身份云服务 JWT（`iss` 默认 `https://api.quanttide.com/qtcloud-auth`、`aud: qtcloud-code`、scope `code:provider`）；未配置鉴权不挂业务路由。
- 存储布局：`codebases/<代码库>.json`、`codebases/<代码库>/files/<路径>`、`applications/<应用>.json`、`applications/<应用>/published/<版本>/<路径>`、`applications/<应用>/records/<实体>/<记录>.json`、`assistant/sessions/<会话>.json`。

### 1.3 目标契约（runner）

- 路由：`/preview/{app}/...`（绑定代码库草稿）、`/a/{app}/...`（当前发布快照）、`/api/{app}/schema`、`/api/{app}/records/{entity}[/{id}]`、`/healthz`。
- manifest：`entities.<slug>.fields`（`string/text/number/boolean/date/datetime/reference`、`required`、`target`）、`views`（`form`/`table`）；非法回 `422 invalid_manifest`。
- 记录：`{id, ...fields, created_at, updated_at}`，按应用隔离；未知字段/类型不符/必填缺失/引用目标不存在回 `400 invalid_record`。
- 视图：按 `views` 渲染标准表单/表格，或提供 `/preview/{app}/__sdk.js` 薄 SDK（`schema/records/renderForm/renderTable`）。
- 内容交付协议：借鉴学习云——流式、Range/206、ETag/304、扩展名定 `Content-Type`（HTML 严格 `text/html`）、`nosniff`、`inline`、路径穿越拒绝、元文件不暴露、`/preview` 短缓存/`/a` 长缓存、SPA 回退仅无扩展名路径。
- 内容来源抽象为接口：MVP 读 Provider 草稿/快照；后续可替换为 Gitea ref（方案 B）。

## 2. 预发布版本批次总览（版本号 → 支撑的正式业务版）

> 预发布版本是**实现节奏**，不是正式发版号。一个正式版由若干 alpha/beta 版本累积，业务验收通过后由用户发令切正式。

| 版本批次 | 涉及端与建议版本号 | 技术目标（完成定义） | 支撑的正式业务版 |
| :-- | :-- | :-- | :-- |
| **应用闭环** | provider `v0.1.0-alpha.6` 起；runner `v0.1.0-alpha.1` 起 | provider：代码库文件直挂、applications、assistant 改 `codebase` 上下文、`run`/`publish`、静态依赖检查；runner：多文件静态服务、manifest、记录 CRUD、视图/SDK、端到端 | `v0.1.0` |
| **客户端入口** | lite `v0.1.0-alpha.9` 起；cli `v0.4.0-alpha.3` 起；studio `v0.1.0-alpha.4` 起；site `v0.1.0-alpha.1` 起 | lite 应用列表/详情（对话+预览+发布）；cli `app` 命令组；studio 应用级预览；site 三核心功能改版 | `v0.1.0` |
| **MVP 验收与收口** | 正式 `v0.1.0`（用户发令）；cli `v0.4.0` | class-manager 全链路测试与浏览器验收；文档/README 同步；runner 部署、域名与网关；验收后删除旧面 | 正式 `v0.1.0` |
| **验收后演进**（远景） | 视范围进 `v0.2.0-alpha` | Gitea 作为代码库正本（方案 B）、发布版本回退、破坏性契约收口 | 正式 `v0.2.0`（需发令） |

> 现有版本线：provider、lite、studio 走 `0.1.0-alpha.N`；cli 走 `0.4.0-alpha.N`；site、runner 为新建 `0.1.0-alpha.N`。不续已终止的旧预发布线。

## 3. 各版本批次技术任务（可勾选，明细见各端 TODO）

### provider v0.1.0-alpha.6 / runner v0.1.0-alpha.1：应用闭环

**provider**（详见 [src/provider/TODO.md](src/provider/TODO.md)）
- [ ] `/codebases/{codebase}/files` 直挂文件路由（列表/读/写/删，ETag/`If-Match`/16 MiB）
- [ ] `applications` 集合与 CRUD、缺省同名 codebase 绑定、`manifest` 解析与 `422 invalid_manifest`
- [ ] assistant 会话与写回改 `codebase` 上下文（`codebase/changes`、`codebase/apply`）
- [ ] `run` / `publish` 动作实现（快照冻结、入口与相对依赖检查、`QTCLOUD_CODE_RUNNER_BASE_URL`）
- [ ] 测试：新面 handler 与端到端覆盖；旧面测试保留至验收后

**runner**（详见 [src/runner/TODO.md](src/runner/TODO.md)）
- [ ] Go 工程骨架、配置与 Provider 只读内容来源
- [ ] `/preview/{app}/` 与 `/a/{app}/` 多文件静态服务、SPA 回退与内容交付协议
- [ ] `app.yaml` manifest 解析与校验
- [ ] 记录存储与 CRUD（按应用隔离、字段校验、引用检查）
- [ ] 表单/表格视图协议与薄 SDK 最小集合
- [ ] 测试与 class-manager 端到端

### lite v0.1.0-alpha.9 / cli v0.4.0-alpha.3 / studio v0.1.0-alpha.4 / site v0.1.0-alpha.1：客户端入口

**lite**（详见 [src/lite/TODO.md](src/lite/TODO.md)）
- [ ] 应用列表页、创建应用流程
- [ ] 应用详情三块：对话（`{message, codebase}` + 变更写回）、Runner 多文件预览、发布区
- [ ] API 客户端迁移与错误提示本地化；一级「代码」页退出 MVP 主流程

**cli**（详见 [src/cli/TODO.md](src/cli/TODO.md)）
- [ ] `app` 命令组：`create / list / pull / push / validate / run / publish`
- [ ] Provider 客户端（基址、Bearer、`--json`、可读错误）与 mock/集成测试

**studio**（详见 [src/studio/TODO.md](src/studio/TODO.md)）
- [ ] 预览页改为选择应用并渲染 `preview_url`；保留「架构」页与侧边导航
- [ ] 测试与文档同步

**site**（详见 [src/site/TODO.md](src/site/TODO.md)）
- [ ] 首屏定位与三个核心功能、底层说明、入口链接改版；移除旧六项能力文案

### 正式 v0.1.0（需用户发令）：MVP 验收与收口

**客观验收**
- [ ] provider 集成测试：代码库文件、applications、assistant 写回、publish 快照与检查、鉴权矩阵、路径安全
- [ ] runner 集成测试：静态服务协议、manifest 校验、记录 CRUD 隔离、视图/SDK
- [ ] lite/studio/cli 流程测试：应用列表/创建/对话写回/预览/发布；cli app 闭环
- [ ] 浏览器验收：`class-manager` 创建 → AI 生成 → 修改 → 预览 → 发布 → 另一浏览器访问并持久化记录
- [ ] 用户指南与四分区文档与真实实现一致；README 同步 MVP 定位与 `src/runner`

**发布与平台**
- [ ] runner 部署资源（FC/镜像/OSS 桶/访问域名）与 CI 工作流
- [ ] provider 新路由网关登记；`QTCLOUD_CODE_RUNNER_BASE_URL` 注入
- [ ] 各端版本字段/CHANGELOG/文档对齐；正式 tag 由用户发令
- [ ] 验收后删除旧 `deliverable` / `contract` / `verification` / `submit` 面与对应测试，README/CHANGELOG/ROADMAP 收口

### v0.2.0-alpha 及以后（另立，不阻塞 MVP）

- [ ] Gitea 代码库正本方案 B：`qtcloud-gitea` 网关、写入机器人与独立组织就绪后，代码库绑定 `repo` 与分支、发布为不可变 ref
- [ ] 发布版本回退与历史

## 4. 预发布节奏与工程闸门

1. **alpha**：契约/字段/端点/页面在真实代码中迭代，允许连发与修正；每个 alpha 必须本地闸门绿、可部署到预发布并线上回读核心路径；不承诺稳定。
2. **beta**：契约冻结，只修缺陷与体验；用验收场景与真实数据验证闭环；补齐正式版业务验收证据。
3. **rc（可选）**：只修阻塞、冻结回归；是否设置由发布时风险与用户决定。
4. **正式**：满足 ROADMAP §5 准入且用户发令；改版本字段 + CHANGELOG + tag，盯 CI/部署，线上回读。
5. **每端闸门命令**：

| 端 | 门禁 |
| :-- | :-- |
| provider | `cd src/provider && gofmt -l . && go vet ./... && go test ./...` |
| runner | `cd src/runner && gofmt -l . && go vet ./... && go test ./...` |
| lite | `cd src/lite && npm ci && npm test && npm run lint && npm run build` |
| studio | `cd src/studio && dart format --set-exit-if-changed lib test && flutter analyze && flutter test` |
| cli | `cd src/cli && cargo test`（新增 app 命令后补 `cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`） |
| site | `cd src/site && npm ci && npm run lint && npm run build` |

## 5. 阻塞缺陷（命中即不得切对应正式版）

1. 发布链接运行的是草稿或错误应用；跨应用读取/修改代码或记录成立。
2. 发布缺少或未冻结 `app.yaml` / `index.html`；发布后修改草稿仍影响线上快照。
3. 记录丢失、跨应用混写或刷新后不持久化；引用校验可被绕过写入脏数据。
4. 路径穿越、元文件（`README.md`、`SOURCE.txt`）暴露，或管理凭据/服务令牌进入浏览器或生成的应用。
5. AI 写回丢文件却返回成功，或 `app.yaml` 不合法时仍写回/发布。
6. 发布前依赖检查失效，入口引用的静态资源缺失仍发布成功。
7. provider / runner 未配置鉴权时业务路由仍可访问；未配置 `QTCLOUD_PI_BASE_URL` 时 assistant 误报可用。
8. 旧 `deliverable` / `contract` / `verification` / `submit` 面在验收后被继续扩展，或重新成为主链路。

## 6. 发布与平台事项

- 预发布 tag 触发真实部署：发布后必须线上回读（FC/OSS/CDN bundle）；冷启动 502 按既有重试判断，不把一次 504 当故障。
- provider 新增路由需在网关登记并回读；生产网关与 terraform 变更需用户发令。
- runner 为新增端位：需新增部署资源、私有存储桶/前缀、访问域名与 CI tag 触发；正式发布前完成。
- 存储纪律：状态与发布快照进 Provider 桶；记录进 Runner 存储；`app.yaml` 与草稿不进镜像；环境隔离按既有平台约定。
- 文档四分区（`intro / user-guide / dev-guide / api-references`）与实现同步；未实现协议标注「MVP 目标」。
