# provider ROADMAP

qtcloud-code provider（`src/provider/`，Go）。代码生产域服务端：生产待装配的代码（`codebase → deliverable`），并承接代码对话（`assistant` 会话同步交付物文件到 Agent 沙箱、注入代码库清单、列出并写回变更）。git 的提交、分支、历史与构建发布由 qtcloud-devops 管理，本服务不依赖 git。

当前版本 `0.1.0-alpha.5`：完成代码库/交付物 API、交付物文件读写、系统级契约 API、qtcloud-pi 接入与部署链路。接口与模块见 [provider 说明](README.md)。

## v0.1.0：代码生产域 API、代码对话与 HTML 预览

首个可用版本。模型固定为 `codebase`（生产单元）→ `deliverable`（一次待装配输出：文件树、目标与基线，都不透明）→ 状态 `draft → submitted → assembled / rejected`；`base` 与 `target` 只是字符串，本服务不解析 commit、不持有仓库历史；装配由 qtcloud-devops 执行。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 代码库 | `/codebases`、`/codebases/{codebase}` | `name` 为 slug 且唯一，`title` 必填；`PATCH` 可改 `title`/`description`/`target`，`name` 不可改；`DELETE` 递归删除交付物与文件 |
| 交付物 | `/codebases/{codebase}/deliverables`、`/deliverables/{deliverable}` | 新建状态 `draft`，`target` 缺省继承代码库；`POST .../submit` 置 `submitted`（幂等）；`PATCH` 只允许 `submitted → assembled / rejected`，其余回 `409` |
| 交付物文件 | `.../deliverables/{deliverable}/files/{path...}` | 列表 / 读 / 写 / 删；单文件上限 16 MiB，超限回 `413 payload_too_large`；写支持 `If-Match`，不符回 `409 etag_mismatch`；已装配后禁止写删，回 `409 conflict`；路径拒绝空段、`.`、`..` 与反斜杠 |
| 结构清单与鉴权 | `metadata.json`、`GET /metadata`、`internal/auth` | `schema` 为 `qtcloud.code/1`，只登记本服务的代码库；业务接口带 `Authorization: Bearer <身份云服务令牌>`（`aud` `qtcloud-code`，scope `code:provider`），本地验签；凭据缺失或无效回 `401`，scope 不足回 `403`；未配置 `QTCLOUD_CODE_AUTH_*` 时不挂载业务路由 |
| 接入 qtcloud-pi | `/assistant/sessions/{sessionId}/messages`、`DELETE ...`、`.../deliverable/changes`、`.../deliverable/apply` | 带 `codebase`/`deliverable` 的消息把交付物文件同步到 pi 沙箱 `codebases/<代码库>/deliverables/<交付物>/files/` 并注入代码库与交付物清单（不含正文），透传 SSE；变更列出 `create`/`update`/`delete`，确认后写回交付物文件；已装配回 `409 conflict`；会话状态落桶只存 Agent 标识与同步摘要，Agent 过期重建并重试一次 |
| HTML 渲染配合 | Lite 与 Studio 通过文件接口读取交付物 HTML | 客户端取 `.html` 文件正文后在 iframe 中渲染（沙箱限制脚本来源），可切换交付物与 HTML 文件；不新增公开预览路由，凭据不进入 URL |
| 存储与部署 | `internal/store`、`manifests/terraform/provider.tf`、`deploy-provider.yml` | file（开发）与 oss（生产）驱动行为一致；FC 挂平台 VPC 访问 qtcloud-pi 内网触发器并注入 `QTCLOUD_PI_BASE_URL`；私有桶 `qtcloud-code-provider`；推 `provider/**` tag 后构建镜像、terraform apply、回读 `/healthz` |
| 文档与发布 | `README.md`、`CHANGELOG.md`、`ROADMAP.md` | 接口表、数据布局与环境变量与实现一致；先发 pre-release 验证链路，正式版由人类确认 |
| 系统级契约 | `/contract`（GET / PUT / DELETE）与对象键 `contract.yaml` | GET 回 YAML 原文并带 `ETag`、`Last-Modified`，未写 404；PUT 原样存、空正文与非法 YAML 400、超 1 MiB 413、`If-Match` 冲突 409 `etag_mismatch`；DELETE 幂等 204 |
| 提交闸门 | `POST .../submit`、`/codebases/{codebase}/deliverables/{deliverable}/verification` 与对象键 `verification.json` | `submit` 读系统契约 `quality`（`coverage_min`、`tests`、`blocked_on_fail` 缺省按拦）与云上自查结果判定：缺结果、覆盖率不足、命令未 `passed` 均不合格，按拦回 `422 contract_violation` 带 `findings`，否则落 `check` 进 `submitted`；改文件或改自查结果退回 `draft`、清 `check` 并删自查结果；`verification` 为 JSON（`tests`、`coverage_percent`），已装配回 409 |

### 不做

- 不做 git 语义：没有提交、分支、合并、diff 历史与评审；历史与并发协作由 qtcloud-devops 负责；
- 不做构建、测试流水线与发布；
- 不保存对话消息历史与对话列表（由 qtcloud 应用层维护）；
- 服务间鉴权接身份云服务账号 JWT（scope `code:provider`），用户 JWT、租户与角色不接，不写审计对象；
- 不提供文件版本历史、在线编辑与跨文件相对资源解析。

### 约束

- 分层：qtcloud 是应用层，qtcloud-code 是领域层，qtcloud-pi 是基础设施层；依赖方向只能是应用层 → 领域层 → 基础设施层；
- 本服务只读写自己的桶 `qtcloud-code-provider`，不直连 qtcloud-devops 或其他 provider 的存储；跨服务只走 API 与身份云服务令牌；
- pi 私网入口与凭据只留在本服务，不扩散到客户端或沙箱；
- git 凭据、仓库地址与发布权限不进入本服务，`target` 与 `base` 对 qtcloud-code 是不透明标识；
- 交付物一旦 `assembled` 不可再改文件；修改需新建交付物；
- 版本节奏：`provider/v0.1.0` 先走 pre-release 验证，正式版由人类确认；tag 是发布事实，禁止临时 tag 与手动触发流水线。

## v0.2.0：qtcloud 接入与 devops 装配交接

qtcloud 应用层在 `/chat` 增加 codebase 上下文与 `internal/codeprovider` 客户端，经本服务转发对话；提交 qtcloud-devops 装配的交接协议在本版实现。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| qtcloud 应用层接入 | qtcloud provider 的 `/chat` 与 `internal/codeprovider` | 对话上下文支持 codebase/deliverable；qtcloud provider 经 `QTCLOUD_CODE_BASE_URL` 与身份云服务账号（`client_credentials`，scope `code:provider`）调本服务，不直连 pi、不持有 pi 与 git 凭据 |
| 装配交接 | 交付物提交到 qtcloud-devops | `POST .../submit` 触发或交由 qtcloud-devops 拉取交付物；devops 入库、构建与发布后回写 `assembled` / `rejected` 与结果标识（不透明） |
| 预览增强 | Lite 与 Studio 预览 | 交付物内多文件引用（HTML/CSS/JS/图片）可在 iframe 中正确解析，仍不开放公开预览路由 |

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

线上验收（`provider/v0.1.0-alpha.1` 之后）：

- 带身份云服务令牌（`Authorization: Bearer`，`aud` `qtcloud-code`，scope `code:provider`）走通「建代码库 → 建交付物 → 写文件 → 提交 → 置 `assembled`」全链路；缺凭据或无效回 `401`，scope 不足回 `403`，旧的 `X-Qtcloud-Code-Token` 不再被接受；
- 契约 API：写契约后 GET 回原文并带 `ETag`，未写回 `404`；非法 YAML 回 `400`，`If-Match` 冲突回 `409 etag_mismatch`，删契约幂等 `204`；
- 提交闸门：未写自查结果或覆盖率不足的交付物 `submit` 回 `422 contract_violation` 带 `findings`；补足后 `submit` 回 `200` 且交付物带 `check.verdict=passed`；提交后改文件退回 `draft` 并清 `check`；
- 带 `codebase`/`deliverable` 的 assistant 消息回 SSE，沙箱能读到交付物文件；变更可列出并写回交付物；已装配回 `409 conflict`；
- 删除会话释放 Agent 并清理会话状态；Agent 过期时下一次消息重建并重试一次；
- Lite 与 Studio 取交付物 HTML 文件后在 iframe 中渲染，切换交付物与 HTML 文件正常；
- `/healthz` 回 `{"status":"ok","driver":"oss"}`，桶 `qtcloud-code-provider` 私有。

线上验收（`provider/v0.2.0` 之后）：

- qtcloud `/chat` 带 codebase 上下文经本服务转发，会话与消息历史仍落 qtcloud provider；
- 交付物提交后由 qtcloud-devops 装配并回写 `assembled` 状态。
