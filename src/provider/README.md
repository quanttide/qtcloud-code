# provider · 编程云服务端

量潮编程云的服务端（Go），代码生产域与代码对话的 HTTP 接口。当前提供代码库（codebase）、交付物（deliverable）、交付物文件读写，以及经 qtcloud-pi 执行的 assistant 会话（同步交付物文件到 Agent 沙箱、注入代码库清单、列出并写回文件变更）。qtcloud-code 负责生产待装配的代码；git 的提交、分支、历史与构建发布由 qtcloud-devops 管理，本服务不依赖 git，`base` 与 `target` 只作为不透明字符串保存与返回。数据落本地文件或 OSS，只依赖标准库与阿里云 OSS SDK。

## 运行

```bash
# 开发：file 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_CODE_STORE_DRIVER=file \
QTCLOUD_CODE_STORE_PATH=data \
QTCLOUD_CODE_TOKEN=dev-code-token \
QTCLOUD_PI_BASE_URL=https://<qtcloud-pi-fc-intranet-url> \
go run ./cmd/server

# 生产：oss 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_CODE_STORE_DRIVER=oss \
QTCLOUD_CODE_STORE_PATH=qtcloud-code-provider \
QTCLOUD_CODE_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTCLOUD_CODE_OSS_ACCESS_KEY_ID=... \
QTCLOUD_CODE_OSS_ACCESS_KEY_SECRET=... \
QTCLOUD_CODE_TOKEN=... \
QTCLOUD_PI_BASE_URL=... \
go run ./cmd/server
```

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_CODE_STORE_DRIVER` | `file` | 存储驱动：`file` 或 `oss` |
| `QTCLOUD_CODE_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_CODE_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_CODE_OSS_ACCESS_KEY_ID` / `_SECRET` | 无 | oss 驱动凭据 |
| `QTCLOUD_CODE_TOKEN` | 无 | 业务接口令牌，调用方放在 `X-Qtcloud-Code-Token` 头；未配置时不挂载业务路由 |
| `QTCLOUD_PI_BASE_URL` | 无 | qtcloud-pi 服务内网基址（FC 内网 HTTP 触发器）；为空时只挂载代码库接口，assistant 接口不启用 |
| `QTCLOUD_PI_CREATE_TIMEOUT_SECONDS` | `180` | 创建 Agent 超时（秒） |
| `QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS` | `30` | 普通 Pi 请求超时（秒），SSE 消息不受此限制 |

## 接口

`/healthz` 公开；其余接口须带 `X-Qtcloud-Code-Token` 头。

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查：`{"status":"ok","driver":"file\|oss"}` |
| GET | `/metadata` | 结构清单：`schema` 为 `qtcloud.code/1`，`path_rule` 与 `codebases` 列表 |
| GET | `/codebases` | 列出代码库，按 `name` 升序 |
| POST | `/codebases` | 创建代码库：请求体 `name`、`title`（必填）、`description`、`target`（可选）；重名回 `409` |
| GET | `/codebases/{codebase}` | 读取代码库 |
| PATCH | `/codebases/{codebase}` | 更新 `title`、`description` 或 `target`；`name` 不可改 |
| DELETE | `/codebases/{codebase}` | 删除代码库及其下全部交付物与文件（连带契约） |
| GET | `/codebases/{codebase}/contract` | 读取代码库契约（YAML 原文）；响应头带 `ETag` 与 `Last-Modified`；未写契约回 `404 not_found` |
| PUT | `/codebases/{codebase}/contract` | 写入代码库契约（YAML 原文，最大 1 MiB）；空正文或非法 YAML 回 `400 invalid_request`，超限回 `413 payload_too_large`；支持 `If-Match` 乐观锁，冲突回 `409 etag_mismatch`；返回 `{codebase, size, etag, updated_at}` |
| DELETE | `/codebases/{codebase}/contract` | 删除代码库契约（幂等，回 `204`） |
| GET | `/codebases/{codebase}/deliverables` | 列出交付物，按创建时间升序 |
| POST | `/codebases/{codebase}/deliverables` | 创建交付物：请求体 `title`（必填）、`summary`、`base`、`target`（可选，target 缺省继承代码库）；新建状态为 `draft` |
| GET | `/codebases/{codebase}/deliverables/{deliverable}` | 读取交付物 |
| PATCH | `/codebases/{codebase}/deliverables/{deliverable}` | 更新 `title`、`summary`、`base`；`status` 只允许 `submitted → assembled` 或 `submitted → rejected`，其余回 `409` |
| DELETE | `/codebases/{codebase}/deliverables/{deliverable}` | 删除交付物及其文件 |
| POST | `/codebases/{codebase}/deliverables/{deliverable}/submit` | 提交装配：`draft → submitted`；已在 `submitted` 幂等返回当前对象 |
| GET | `/codebases/{codebase}/deliverables/{deliverable}/files` | 列出文件元信息 `{name, size, etag, updated_at}`，按 `name` 升序 |
| GET | `/codebases/{codebase}/deliverables/{deliverable}/files/{path...}` | 读取文件正文；响应头带 `ETag` 与 `Last-Modified`；Lite 与 Studio 取 HTML 文件后在 iframe 中渲染 |
| PUT | `/codebases/{codebase}/deliverables/{deliverable}/files/{path...}` | 写入文件正文（最大 16 MiB），支持 `If-Match` 乐观锁；冲突回 `409 etag_mismatch`；已装配的交付物回 `409 conflict` |
| DELETE | `/codebases/{codebase}/deliverables/{deliverable}/files/{path...}` | 删除文件（幂等，回 `204`）；已装配的交付物回 `409 conflict` |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息（SSE）：请求体 `message`（必填）与可选 `codebase`、`deliverable`；把交付物文件同步到 Agent 沙箱并注入代码库资料清单（不含正文），成功透传 SSE |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应的 Agent 并删除会话状态；会话不存在也回 `204` |
| GET | `/assistant/sessions/{sessionId}/deliverable/changes?codebase={codebase}&deliverable={deliverable}` | 对比 Agent 沙箱文件与交付物文件，列出 `create` / `update` / `delete` 变更；Agent 过期返回 `404 not_found` 并清理会话里的 Agent 标识 |
| POST | `/assistant/sessions/{sessionId}/deliverable/apply` | 请求体 `{"codebase":"…","deliverable":"…"}`，把沙箱变更写回交付物文件（单文件上限 16 MiB），返回 `{codebase, deliverable, applied, changes}`；已装配的交付物回 `409 conflict` |

代码库字段：`id`、`name`、`title`、`description`、`target`、`created_at`、`updated_at`；`name` 为 slug，须匹配 `^[a-z0-9][a-z0-9-]*$`。交付物字段：`id`、`codebase`、`title`、`summary`、`base`、`target`、`status`、`created_at`、`updated_at`；`id` 由服务端生成，`status` 取 `draft` / `submitted` / `assembled` / `rejected`。文件路径按 `/` 分段，拒绝空段、`.`、`..` 与反斜杠。`sessionId` 由调用方生成，须匹配 `^[A-Za-z0-9][A-Za-z0-9_-]*$`；本服务只保存会话对应的 Agent 标识与同步摘要，不保存对话消息历史。

## 数据布局

```
<数据根目录或桶>/
├── metadata.json                                                     只登记本 provider 的代码库
├── codebases/<代码库>.json                                            代码库
├── codebases/<代码库>/contract.yaml                                   代码库契约（YAML 正本，每代码库一份）
├── codebases/<代码库>/deliverables/<交付物>.json                        交付物
├── codebases/<代码库>/deliverables/<交付物>/files/<路径>                交付物文件正文
└── assistant/sessions/<会话>.json                                    会话对应的 pi Agent 与同步状态
```

`metadata.json` 记录 `schema`（`qtcloud.code/1`）、`path_rule` 与 `codebases` 列表（名称、标题、更新时间），随代码库创建、更新、删除重写。桶只归 qtcloud-code 使用；不直连 qtcloud-devops 或其他 provider 的存储。

## 待补

- 提交 qtcloud-devops 装配：交付物交给 devops 入库、构建与发布，结果回写 `assembled` / `rejected` 的交接协议尚未实现；
- 鉴权目前只有共享令牌 `X-Qtcloud-Code-Token`，未接身份云 JWT 与租户；
- `Idempotency-Key` 尚未实现；
- 文件版本历史与差异比较尚未实现（历史以 devops 的 git 为准）；
- Lite 与 Studio 预览暂按单文件 HTML 渲染，跨文件相对资源尚未统一处理。

## 校验

```bash
gofmt -l . && go vet ./... && go test ./...
```
