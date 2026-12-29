# provider 开发指南

`src/provider` 是编程云服务端（Go）。MVP 目标下，它只保存 **应用（App）**、应用代码与 manifest、发布快照，承接 assistant 会话与运行/发布动作；接口细节见 [provider 接口参考](../api-references/provider.md)。

> **迁移状态**：当前实现仍是 `codebase → deliverable → files` + `contract` / `verification` / 提交闸门 + assistant。`apps` 接口与 assistant 的 `app` 上下文是 MVP 目标面，待实现；旧接口冻结，不再扩展，验收后删除。

## 目标定位

- 一个应用一个 `name`（slug）+ `title` / `description` + `manifest` + `files`；
- 草稿文件与已发布快照分离：`files/` 是当前草稿，`published/<version>/` 是发布快照；
- `run` 返回 Runtime 预览地址，`publish` 冻结快照并返回访问链接；
- 通过 assistant 会话让 AI 基于当前应用代码与 manifest 生成/修改，变更写回草稿；
- 不依赖 git，不执行构建/测试流水线，不依赖办公云。

## 目标数据模型

```text
App
├── name / title / description
├── manifest                 应用结构声明（app.yaml）
├── status                   draft | published
├── preview_url / access_url 由 Runtime 提供
├── created_at / updated_at
└── published                 {version, published_at, url}
```

目标存储布局：

```text
<数据根目录或桶>/
├── apps/<应用>.json                         应用元数据、manifest 与发布指针
├── apps/<应用>/files/<路径>                  草稿代码与 app.yaml
├── apps/<应用>/published/<版本>/<路径>        发布快照（代码 + manifest）
└── assistant/sessions/<会话>.json            会话对应的 pi Agent 与同步状态
```

## 目标接口

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET / POST | `/apps` | 列出、创建应用 |
| GET / DELETE | `/apps/{app}` | 读取、删除应用 |
| GET | `/apps/{app}/files` | 列出草稿文件元信息 |
| GET / PUT / DELETE | `/apps/{app}/files/{path...}` | 读写草稿文件（写支持 `If-Match`） |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息（SSE），请求体 `{message, app}` |
| GET | `/assistant/sessions/{sessionId}/app/changes?app=` | 列出沙箱与原应用的差异 |
| POST | `/assistant/sessions/{sessionId}/app/apply` | 把沙箱变更写回应用草稿 |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应 Agent |
| POST | `/apps/{app}/run` | 启动/返回 Runtime 预览地址 |
| POST | `/apps/{app}/publish` | 冻结发布快照并返回访问链接 |

详细请求/响应见 [provider 接口参考](../api-references/provider.md)。

## 复用与改造现有模块

| 现有模块 | 迁移做法 |
|:---------|:---------|
| `internal/store` | 复用 file/oss 与 ETag / `If-Match`；键前缀从 `codebases/` 换成 `apps/` |
| `internal/pi` | 复用 Agent 创建/删除、沙箱文件读写与 SSE |
| `internal/codecontext` | 从「代码库 + 交付物」快照改为「应用 + manifest + 草稿文件」快照 |
| `internal/assistant` | 会话参数从 `codebase/deliverable` 改为 `app`；同步路径 `apps/<app>/files/`；变更与写回改名 `app/changes`、`app/apply` |
| `internal/auth` | 沿用身份云服务 JWT 本地验签（`aud: qtcloud-code`、scope `code:provider`） |
| `internal/codebase` | 冻结为旧面；后续删除或仅在迁移期内保留兼容 |
| `internal/contract` | 不属于 MVP 主链路，冻结；不再出现在新文档与 CLI 主流程 |

## assistant 改造要点

- 进入会话时把 `apps/<app>/files/` 同步到 Agent 沙箱对应目录，并注入应用说明、manifest 与文件清单；
- 消息请求 `{message, app}`；流式透传 SSE（`token` / `done` / `error` 等）；
- 用户确认后 `app/apply` 把沙箱 `create / update / delete` 写回草稿；写回不自动发布；
- Agent 过期（`404`）时重建并重试一次；服务端只存 Agent 标识与同步摘要，不存对话消息历史；
- 会话标识由调用方生成，`^[A-Za-z0-9][A-Za-z0-9_-]*$`。

## 运行与发布

- Provider 不直接执行应用；`POST /apps/{app}/run` 返回 Runtime 预览地址（草稿），可带访问参数或短期票据；
- `POST /apps/{app}/publish`：把当前草稿文件与 manifest 复制到 `published/<version>/`，更新应用发布指针，返回 `{version, url, published_at}`；
- 发布快照不可变；再次发布生成新版本并切换 Runtime 的 `access_url`；
- Runtime 读取发布快照可通过 Provider 内部只读接口或共享桶前缀，二选一在实现阶段定稿；用户侧只接触公开访问链接。

## 配置与运行

沿用现有环境变量（`LISTEN_ADDR`、`QTCLOUD_CODE_STORE_*`、`QTCLOUD_CODE_OSS_*`、`QTCLOUD_CODE_AUTH_*`、`QTCLOUD_PI_*`），新增与 Runtime 对接的基址（建议 `QTCLOUD_CODE_RUNTIME_BASE_URL`、公开访问域名配置）在实现时补充。未配置鉴权时不挂载业务路由；未配置 `QTCLOUD_PI_BASE_URL` 时 assistant 不启用。

## 校验

```bash
cd src/provider
gofmt -l . && go vet ./... && go test ./...
```

新增 `/apps`、`run`、`publish` 与 `app/apply` 后需补对应 handler 与端到端测试；迁移期保留旧接口测试，删除旧面时同步清理。
