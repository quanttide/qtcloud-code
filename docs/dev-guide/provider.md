# provider 开发指南

`src/provider` 是编程云服务端（Go）：代码生产域 API 与代码对话。入口 `cmd/server/main.go`，业务接口与 assistant 会话都挂在这里；接口细节见 [provider 接口参考](../api-references/provider.md)。

## 定位与边界

- 管理代码库（codebase）、交付物（deliverable）、交付物文件、系统级契约与云上自查结果；
- 经 qtcloud-pi 执行 assistant 会话：同步交付物文件到 Agent 沙箱、注入代码库清单、透传 SSE、列出并写回变更；
- 不依赖 git：`base` 与 `target` 只是不透明字符串，提交、分支、历史与发布归 qtcloud-devops；
- 只读写自己的存储（开发用本地目录，生产用 OSS 桶 `qtcloud-code-provider`），跨服务只走 API 与令牌；
- 不保存对话消息历史，只保存会话对应的 pi Agent 与同步摘要。

## 模块

| 包 | 职责 |
|:---|:-----|
| `cmd/server` | 进程入口：环境变量、存储、鉴权、路由挂载 |
| `internal/codebase` | 代码库、交付物、文件、自查结果与提交闸门 |
| `internal/contract` | 系统级契约 `GET/PUT/DELETE /contract`（YAML 正本） |
| `internal/assistant` | assistant 会话消息、删除会话、变更列出与写回 |
| `internal/codecontext` | 代码库快照、资料清单拼装与沙箱路径约定 |
| `internal/pi` | qtcloud-pi HTTP 客户端（Agent 创建/删除、文件读写、消息 SSE） |
| `internal/auth` | 身份云服务 JWT 本地验签（`iss`、`aud`、scope） |
| `internal/store` | 存储驱动：`file` 与 `oss`，支持 ETag / `If-Match` |

## 配置

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_CODE_STORE_DRIVER` | `file` | 存储驱动：`file` 或 `oss` |
| `QTCLOUD_CODE_STORE_PATH` | `data`（file）/ 必填（oss） | file 是本地目录，oss 是桶名 |
| `QTCLOUD_CODE_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | OSS 端点 |
| `QTCLOUD_CODE_OSS_ACCESS_KEY_ID` / `_SECRET` | 无 | OSS 凭据 |
| `QTCLOUD_CODE_AUTH_JWKS_URL` | 无（生产由 terraform 注入） | 身份云 JWKS 地址 |
| `QTCLOUD_CODE_AUTH_PUBLIC_KEY` / `_FILE` | 无 | 静态公钥，与 JWKS 二选一 |
| `QTCLOUD_CODE_AUTH_ISSUER` | `https://api.quanttide.com/qtcloud-auth` | 服务令牌 `iss` |
| `QTCLOUD_CODE_AUTH_AUDIENCE` | `qtcloud-code` | 服务令牌 `aud` |
| `QTCLOUD_CODE_AUTH_SCOPE` | `code:provider` | 服务令牌必含 scope |
| `QTCLOUD_PI_BASE_URL` | 无 | qtcloud-pi 内网基址；为空时 assistant 不启用 |
| `QTCLOUD_PI_CREATE_TIMEOUT_SECONDS` | `180` | 创建 Agent 超时 |
| `QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS` | `30` | 普通 Pi 请求超时（SSE 不受限） |

## 鉴权

- `/healthz` 公开；其余接口经 `auth.Require` 校验 `Authorization: Bearer <身份云服务令牌>`；
- 本地验签，校验 `iss`、`aud` 与 scope（支持字符串或数组形式的 `scope` 声明）；
- 凭据缺失/无效/过期回 `401`（`unauthorized` / `token_expired`），scope 不足回 `403 forbidden`；
- 未配置公钥与 JWKS 地址时不挂载代码库、契约与 assistant 路由（失败关闭）。

## 存储布局

```text
<数据根目录或桶>/
├── metadata.json                                    结构清单，只登记本服务的代码库
├── contract.yaml                                    系统级契约（YAML 正本，全服务一份）
├── codebases/<代码库>.json                           代码库
├── codebases/<代码库>/deliverables/<交付物>.json      交付物（含过闸判定 check）
├── codebases/<代码库>/deliverables/<交付物>/verification.json  云上自查结果
├── codebases/<代码库>/deliverables/<交付物>/files/<路径>        交付物文件正文
└── assistant/sessions/<会话>.json                    会话对应的 pi Agent 与同步状态
```

文件路径按 `/` 分段，拒绝空段、`.`、`..` 与反斜杠；单文件上限 16 MiB；命名 `^[a-z0-9][a-z0-9-]*$`。写入文件支持 `If-Match` 乐观锁，冲突回 `409 etag_mismatch`。

## 提交闸门

- 契约读取云上 `contract.yaml` 的 `quality` 段：`coverage_min`（下限）、`tests`（scope → 命令）、`blocked_on_fail`（默认按拦）。
- 自查结果写在 `verification.json`，字段 `tests: [{command, status}]` 与可选 `coverage_percent`（0–100，至少给一项），不进交付物文件树。
- 判定：覆盖率低于下限、契约要求的命令未出现在 `tests` 或状态不是 `passed`、自查结果缺失，均算不合格；不合格且按拦回 `422 contract_violation` 并带 `findings`；否则写 `check`（`verdict`、`findings`、`checked_at`）进入 `submitted`。
- 契约不存在或没有 `quality` 段时不设闸。
- 改文件、改或删自查结果（含 assistant 写回）会让已 `submitted` 的交付物退回 `draft`、清 `check` 并删除自查结果。
- 本服务不执行测试命令；命令是否真跑过由装配方核验。

## assistant 会话

- 会话由调用方生成 `sessionId`（`^[A-Za-z0-9][A-Za-z0-9_-]*$`）；服务端保存 `assistant/sessions/<sessionId>.json`；
- 带 `codebase`（可选 `deliverable`）的消息会读取代码库/交付物快照，把文件同步到 Agent 沙箱 `codebases/<代码库>/deliverables/<交付物>/files/`，并在快照变化时注入代码库清单（不含正文）；
- 上游 SSE 原样透传；Agent 过期（`404`）时重建并重试一次；
- `deliverable/changes` 对比沙箱与交付物文件列出 `create` / `update` / `delete`；`deliverable/apply` 把变更写回交付物，已装配回 `409 conflict`；
- `DELETE /assistant/sessions/{sessionId}` 释放 Agent 并删除会话状态，会话不存在也回 `204`。

## 校验与部署

```bash
cd src/provider
gofmt -l . && go vet ./... && go test ./...
```

生产资源见 `manifests/terraform/provider.tf`：FC 3.0 容器函数、私有桶 `qtcloud-code-provider`、平台 VPC 内访问 qtcloud-pi；`.github/workflows/deploy-provider.yml` 在推 `provider/*` tag 后执行测试、构建镜像推 ACR、`terraform apply -target` 并回读 `/healthz`。
