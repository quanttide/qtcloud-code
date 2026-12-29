# provider 开发指南

`src/provider` 是编程云服务端（Go）。MVP 目标下，它维护**代码库（Codebase）**与**应用（Application）**两个基本概念：代码库保存源码与 `app.yaml`，应用引用一个代码库并承接运行、发布与数据归属；接口细节见 [provider 接口参考](../api-references/provider.md)。

> **迁移状态**：MVP 目标面已在 `v0.1.0-alpha.6` 落地：`codebase` 与代码库文件直挂 `/codebases/{codebase}/files`（`app.yaml` 写入按 `internal/manifest` 校验）、`applications`（`manifest` 投影、`run` / `publish`、发布前静态依赖检查与内部只读内容接口）、assistant `codebase` 上下文（`codebase/changes`、`codebase/apply`）。旧的 `codebase → deliverable → files`、`contract` / `verification` / 提交闸门与 assistant `deliverable` 上下文冻结，不再扩展，验收后删除。
>
> **已知接缝（待 `v0.1.0-alpha.10`）**：鉴权只认身份云服务 JWT（`aud: qtcloud-code`、scope `code:provider`），Lite/Studio 的用户登录令牌会被 `401`；需在 `internal/auth` 增加用户令牌验签分支或改由 BFF 统一换取。assistant 线上链路（provider → pi）尚未回读。

## 目标定位

- **代码库**是一个 `name`（slug）+ `title` / `description` + `files`（含根目录 `app.yaml`），是 AI 与开发者写代码的地方；
- **应用**引用一个代码库（`codebase`），有 `status`、`preview_url` / `access_url` 与发布指针 `published`，是运行、发布与记录归属的单元；
- 草稿文件在代码库下，发布快照在应用下：`codebases/<代码库>/files/` 是草稿，`applications/<应用>/published/<version>/` 是发布快照；
- `run` 返回 Runner 预览地址，`publish` 冻结代码库当前草稿并返回访问链接；
- 通过 assistant 会话让 AI 基于代码库文件与 `app.yaml` 生成/修改，变更写回代码库草稿；
- 不依赖 git，不执行构建/测试流水线，不依赖办公云。

## 目标数据模型

```text
Codebase
├── name / title / description
└── files（草稿代码与根目录 app.yaml）

Application
├── name / title / description
├── codebase                 引用的代码库（缺省与 name 同名）
├── manifest                 代码库 app.yaml 的解析结果
├── status                   draft | published
├── preview_url / access_url 由 Runner 提供
├── created_at / updated_at
└── published                 {version, published_at, url}
```

目标存储布局：

```text
<数据根目录或桶>/
├── codebases/<代码库>.json                        代码库元数据
├── codebases/<代码库>/files/<路径>                 草稿代码与 app.yaml
├── applications/<应用>.json                        应用元数据、codebase 引用与发布指针
├── applications/<应用>/published/<版本>/<路径>      发布快照（代码 + manifest）
├── applications/<应用>/records/<实体>/<记录>.json   记录（Runner 写入）
└── assistant/sessions/<会话>.json                  会话对应的 pi Agent 与同步状态
```

## 目标接口

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET / POST | `/codebases` | 列出、创建代码库 |
| GET / PATCH / DELETE | `/codebases/{codebase}` | 读取、更新、删除代码库 |
| GET | `/codebases/{codebase}/files` | 列出代码库文件元信息 |
| GET / PUT / DELETE | `/codebases/{codebase}/files/{path...}` | 读写代码库文件（写支持 `If-Match`） |
| GET / POST | `/applications` | 列出、创建应用 |
| GET / DELETE | `/applications/{app}` | 读取、删除应用 |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息（SSE），请求体 `{message, codebase}` |
| GET | `/assistant/sessions/{sessionId}/codebase/changes?codebase=` | 列出沙箱与代码库的差异 |
| POST | `/assistant/sessions/{sessionId}/codebase/apply` | 把沙箱变更写回代码库草稿 |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应 Agent |
| POST | `/applications/{app}/run` | 启动/返回 Runner 预览地址 |
| POST | `/applications/{app}/publish` | 冻结发布快照并返回访问链接 |

详细请求/响应见 [provider 接口参考](../api-references/provider.md)。

## 与现有模块的关系

| 现有模块 | 迁移做法 |
|:---------|:---------|
| `internal/store` | 复用 file/oss 与 ETag / `If-Match`；保留 `codebases/` 前缀，新增 `applications/` 前缀 |
| `internal/pi` | 复用 Agent 创建/删除、沙箱文件读写与 SSE |
| `internal/codecontext` | 保留代码库快照，去掉交付物维度：代码库 + `app.yaml` + 文件清单 |
| `internal/assistant` | 已改为 `codebase` 上下文；同步路径 `codebases/<codebase>/files/`；变更与写回为 `codebase/changes`、`codebase/apply`（旧 `deliverable` 路由冻结保留） |
| `internal/codebase` | 保留代码库 CRUD 与 `files` 直挂路由（已实现，写 `app.yaml` 校验 manifest）；`deliverables` 及 `submit` / `verification` 冻结，不再出现在新文档与 CLI 主流程 |
| `internal/manifest`（新增） | `app.yaml` 解析与校验（实体、字段类型、引用目标、视图）；供代码库文件写入、应用与发布复用 |
| `internal/contract` | 不属于 MVP 主链路，冻结；不再出现在新文档与 CLI 主流程 |
| `internal/application`（新增） | 应用 CRUD、`codebase` 绑定与删除保护、`manifest` 读取、`run` / `publish`（快照冻结与静态依赖检查）、内部只读内容接口 |
| `internal/auth` | 沿用身份云服务 JWT 本地验签（`aud: qtcloud-code`、scope `code:provider`） |

## assistant 改造要点

- 进入会话时把 `codebases/<codebase>/files/` 同步到 Agent 沙箱对应目录，并注入代码库说明、`app.yaml` 与文件清单；
- 消息请求 `{message, codebase}`；流式透传 SSE（`token` / `done` / `error` 等）；
- 用户确认后 `codebase/apply` 把沙箱 `create / update / delete` 写回代码库草稿；写回不自动发布；
- Agent 过期（`404`）时重建并重试一次；服务端只存 Agent 标识与同步摘要，不存对话消息历史；
- 会话标识由调用方生成，`^[A-Za-z0-9][A-Za-z0-9_-]*$`。

## 应用与代码库的绑定

- `POST /applications` 的 `codebase` 可选，缺省等于应用 `name`；代码库不存在时一并创建；
- 一个应用只绑定一个代码库；MVP 不做代码库复用到多个应用；
- 应用对象返回 `manifest`（读取所绑定代码库根目录 `app.yaml` 的结果）；`app.yaml` 不合法时返回 `422 invalid_manifest` 供调用方修正；
- 删除应用不删除代码库；删除代码库前需先解除应用绑定（或由调用方先删应用），避免悬空引用。

## 运行与发布

- Provider 不直接执行应用；`POST /applications/{app}/run` 返回 Runner 预览地址（读取应用绑定代码库的当前草稿），可带访问参数或短期票据；
- `POST /applications/{app}/publish`：把应用绑定代码库的当前草稿（含 `app.yaml` 与全部文件）复制到 `applications/<app>/published/<version>/`，更新应用发布指针，返回 `{version, url, published_at}`；
- 发布前校验 `app.yaml` 结构与入口 `index.html`；`app.yaml` 的 `name` 应与应用 `name` 一致；
- 发布快照不可变；再次发布生成新版本并切换 Runner 的 `access_url`；
- Runner 读取代码库草稿与发布快照可通过 Provider 内部只读接口或共享桶前缀，二选一在实现阶段定稿；用户侧只接触公开访问链接。

## 内容交付协议与 Gitea 位置

决策（2026-12-29）：MVP 阶段**不把 Gitea 设为发布链路的硬依赖**。学习云「按请求从 Gitea 读取源码并返回内容」的方案，值得借鉴的是内容交付协议，而不是立刻让线上访问依赖自托管 Gitea。

### MVP 做法

- 草稿仍存 Provider（`codebases/<代码库>/files/`），发布仍冻结为本服务的不可变快照（`applications/<应用>/published/<版本>/`）；
- 快照与草稿的对外读路径对齐学习云的内容端点约定（见 [runner 开发指南](runner.md) 与 [runner 接口参考](../api-references/runner.md)）：流式输出、扩展名定 `Content-Type`、`nosniff`、Range/206、ETag/304、按版本控制缓存、拒绝路径穿越、不暴露元文件；
- 发布前做静态依赖检查：入口 `index.html` 存在，入口引用的相对路径资源在草稿中存在（只做文本匹配，不执行脚本）；
- 把「内容来源」抽象为接口（快照目录是一个实现），Runner 的预览/发布路由不依赖具体存储。

### 后续：Gitea 作为代码库正本（方案 B）

- 触发条件：`qtcloud-gitea` 网关与写入机器人、独立组织就绪，且确有 git 历史/评审/回退需求；
- 形态：代码库绑定 `repo` 与分支，草稿是分支，发布是不可变 tag 或 commit ref，`Application.published` 记录 `{version, ref, url}`，Provider 不再保存发布快照文件；
- 不做方案 A（Provider 存草稿、发布时再推到 Gitea）：两套正本会增加同步与排障面，收益有限；
- 记录存储不受影响，仍在 Runner 的 `applications/<应用>/records/`。

### 要提前避开的坑（学习云经验）

- FC 默认域名会强制 `Content-Disposition: attachment`，正式访问链接需自定义域名或经网关，不能长期靠响应头兜底；
- 预览短缓存或不缓存，发布版本带版本或不可变 ref 才能长缓存；
- 学习云只读场景可接受 Gitea 不可用即内容不可用；编程云发布给真实用户，若将来接 Gitea 需评估可用性降级与发布镜像后路。

## 配置与运行

沿用现有环境变量（`LISTEN_ADDR`、`QTCLOUD_CODE_STORE_*`、`QTCLOUD_CODE_OSS_*`、`QTCLOUD_CODE_AUTH_*`、`QTCLOUD_PI_*`），并新增 `QTCLOUD_CODE_RUNNER_BASE_URL`（Runner 基址，用于 `run` / `publish` 生成预览与访问链接；未配置时两者回 `502 upstream_unavailable`）。未配置鉴权时不挂载业务路由；未配置 `QTCLOUD_PI_BASE_URL` 时 assistant 不启用。

## 校验

```bash
cd src/provider
gofmt -l . && go vet ./... && go test ./...
```

新增 `codebase files`、`applications`、`run`、`publish` 与 `codebase/apply` 后需补对应 handler 与端到端测试；迁移期保留旧接口测试，删除旧面时同步清理。
