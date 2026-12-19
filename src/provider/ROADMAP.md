# provider ROADMAP

qtcloud-code provider（`src/provider/`，Go）。代码生产域服务端：生产待装配的代码（`codebase → deliverable`），git 的提交、分支、历史与构建发布由 qtcloud-devops 管理，本服务不依赖 git。当前状态：初始化骨架已落地（代码库与交付物 API、交付物文件读写、file/oss 存储驱动、`metadata.json` 与 FC 部署配置），尚未发布版本。

接口与模块见 [provider 说明](README.md)。下一版为 `v0.1.0`：把骨架收口成首个可用版本并发布预发布版本验证链路。

## v0.1.0：代码生产域 API 与装配交接

模型固定为 `codebase`（生产单元）→ `deliverable`（一次待装配输出：文件树、目标与基线，都不透明）→ 状态 `draft → submitted → assembled / rejected`。`base` 与 `target` 只是字符串，本服务不解析 commit、不持有仓库历史；装配由 qtcloud-devops 执行。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 代码库 | `/codebases`、`/codebases/{codebase}` | `name` 为 slug 且唯一，`title` 必填；`PATCH` 可改 `title`/`description`/`target`，`name` 不可改；`DELETE` 递归删除交付物与文件 |
| 交付物 | `/codebases/{codebase}/deliverables`、`/deliverables/{deliverable}` | 新建状态 `draft`，`target` 缺省继承代码库；`POST .../submit` 置 `submitted`（幂等）；`PATCH` 只允许 `submitted → assembled / rejected`，其余回 `409` |
| 交付物文件 | `.../deliverables/{deliverable}/files/{path...}` | 列表 / 读 / 写 / 删；单文件上限 16 MiB，超限回 `413 payload_too_large`；写支持 `If-Match`，不符回 `409 etag_mismatch`；已装配后禁止写删，回 `409 conflict`；路径拒绝空段、`.`、`..` 与反斜杠 |
| 结构清单与鉴权 | `metadata.json`、`GET /metadata`、`X-Qtcloud-Code-Token` | `schema` 为 `qtcloud.code/1`，只登记本服务的代码库；令牌缺失或不符回 `403 forbidden`，未配置令牌时不挂载业务路由 |
| 存储与部署 | `internal/store`、`manifests/terraform/provider.tf`、`deploy-provider.yml` | file（开发）与 oss（生产）驱动行为一致；FC 挂私有桶 `qtcloud-code-provider`；推 `provider/**` tag 后构建镜像、terraform apply、回读 `/healthz` |
| 文档与发布 | `README.md`、`CHANGELOG.md`、`ROADMAP.md` | 接口表、数据布局与环境变量与实现一致；先发 pre-release 验证链路，正式版由人类确认 |

### 不做

- 不做 git 语义：没有提交、分支、合并、diff 历史与评审；历史与并发协作由 qtcloud-devops 负责；
- 不做构建、测试流水线与发布；
- 不调用 qtcloud-pi，不提供 assistant 会话与对话接口（留给 `v0.2.0`）；
- 不接身份云 JWT 与租户，不写审计对象；
- 不提供文件版本历史与在线编辑。

### 约束

- 分层：qtcloud 是应用层，qtcloud-code 是领域层，qtcloud-pi 是基础设施层；依赖方向只能是应用层 → 领域层 → 基础设施层；
- 本服务只读写自己的桶 `qtcloud-code-provider`，不直连 qtcloud-devops 或其他 provider 的存储；跨服务只走 API 与共享令牌；
- git 凭据、仓库地址与发布权限不进入本服务，`target` 与 `base` 对 qtcloud-code 是不透明标识；
- 交付物一旦 `assembled` 不可再改文件；修改需新建交付物；
- 版本节奏：`provider/v0.1.0` 先走 pre-release 验证，正式版由人类确认；tag 是发布事实，禁止临时 tag 与手动触发流水线。

## v0.2.0：对话生产与 qtcloud 接入

把代码生产放进对话：qtcloud-code 承接 assistant 会话，内部调用 qtcloud-pi，在沙箱内读写交付物文件，产出落成 `deliverable`；qtcloud 应用层在 `/chat` 增加 codebase 上下文并委托本服务。提交 devops 装配的交接协议在本版实现。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| assistant 会话接口 | `/assistant/sessions/{sessionId}/messages`、`DELETE /assistant/sessions/{sessionId}` | `X-Qtcloud-Code-Token` 鉴权；请求体可带 `codebase` 与 `deliverable`，把交付物文件同步到 pi 沙箱并注入代码库资料清单（不含正文），透传 SSE；会话状态落桶，只存 Agent 标识与同步摘要；Agent 过期重建并重试一次 |
| 交付物写回 | 变更列表与写回接口 | 检出沙箱文件与交付物文件的增删改，列出待确认变更；确认后写回交付物（受 16 MiB 上限与已装配保护）；写回结果进入 `draft` 交付物 |
| qtcloud 应用层接入 | qtcloud provider 的 `/chat` 与 `internal/codeprovider` | 对话上下文支持 codebase；qtcloud provider 经 `QTCLOUD_CODE_BASE_URL` / `QTCLOUD_CODE_TOKEN` 调本服务，不直连 pi、不持有 pi 与 git 凭据 |
| 装配交接 | 交付物提交到 qtcloud-devops | `POST .../submit` 触发或交由 qtcloud-devops 拉取交付物；devops 入库、构建与发布后回写 `assembled` / `rejected` 与结果标识（不透明） |

### 不做

- 不接管 git 仓库、分支与合并；
- 不在本服务执行构建、测试与发布；
- 不保存对话消息历史（对话与消息归 qtcloud 应用层）；
- 不直连 devops 的存储或 git 凭据。

### 约束

- 依赖方向保持应用层 → 领域层 → 基础设施层：qtcloud-code 在领域层内部调用 qtcloud-pi，pi 不反向依赖应用层；
- pi 私网入口与流量令牌只留在 qtcloud-code，不扩散到 qtcloud provider 或沙箱；
- 版本节奏：先发 qtcloud-code `v0.2.0` 预发布，再由 qtcloud provider 接入；正式版由人类确认。

## 验证

```bash
cd src/provider && gofmt -l . && go vet ./... && go test ./...
qtcloud-devops release audit --scope provider
```

线上验收（`provider/v0.1.0` 之后）：

- 带 `X-Qtcloud-Code-Token` 走通「建代码库 → 建交付物 → 写文件 → 提交 → 置 `assembled`」全链路；缺令牌回 `403`；
- `metadata.json` 只登记本服务的代码库；已装配交付物写文件回 `409 conflict`；`If-Match` 不符回 `409 etag_mismatch`；
- `/healthz` 回 `{"status":"ok","driver":"oss"}`，桶 `qtcloud-code-provider` 私有。

线上验收（`provider/v0.2.0` 之后）：

- 带 `codebase` 与 `deliverable` 的 assistant 消息回 SSE，沙箱能读到交付物文件；变更可列出并写回交付物；
- qtcloud `/chat` 带 codebase 上下文经本服务转发，会话与消息历史仍落 qtcloud provider；
- 交付物提交后由 qtcloud-devops 装配并回写 `assembled` 状态。
