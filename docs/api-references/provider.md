# provider 接口参考

`src/provider` 的 HTTP 接口：代码库（codebase）、交付物（deliverable）、交付物文件、系统级契约、自查结果与 assistant 会话。服务端不依赖 git，`base` 与 `target` 是不透明字符串。

## 基础信息

| 项 | 值 |
|:---|:---|
| 线上基址 | `https://api.quanttide.com/qtcloud-code` |
| 本地地址 | `http://127.0.0.1:8080`（`LISTEN_ADDR` 可改） |
| 响应格式 | `application/json; charset=utf-8`；契约与文件读取为 YAML / 原文 |
| 鉴权 | `Authorization: Bearer <身份云服务令牌>`；`/healthz` 公开 |
| 健康检查 | `GET /healthz` → `{"status":"ok","driver":"file\|oss"}` |

调用方用身份云登记的服务账号换取短期服务 JWT：`iss` 默认 `https://api.quanttide.com/qtcloud-auth`、`aud` 为 `qtcloud-code`、scope 须含 `code:provider`。服务端本地验签（JWKS 或静态公钥），不认静态共享密钥；未配置鉴权时不挂载业务路由。

## 错误

统一形状：

```json
{
  "error": {
    "code": "not_found",
    "message": "代码库不存在"
  }
}
```

提交闸门不通过时 `findings` 挂在 `error` 内：

```json
{
  "error": {
    "code": "contract_violation",
    "message": "交付物未过契约闸门",
    "findings": [
      { "rule": "coverage_min", "expected": ">= 80", "actual": "62", "message": "覆盖率低于下限" }
    ]
  }
}
```

| HTTP | code | 场景 |
|:-----|:-----|:-----|
| 400 | `invalid_request` | 参数、路径或请求体校验失败（slug 非法、JSON/YAML 非法、空正文等） |
| 401 | `unauthorized` | 缺少 Bearer 凭据、令牌无效、签发方或 `aud` 不匹配 |
| 401 | `token_expired` | 服务令牌过期 |
| 403 | `forbidden` | 服务令牌缺少 `code:provider` scope |
| 404 | `not_found` | 代码库、交付物、文件、契约、自查结果或会话对象不存在 |
| 405 | `method_not_allowed` | `/contract` 只支持 GET / PUT / DELETE |
| 409 | `conflict` | 重名、状态转换非法、已装配的交付物不可修改 |
| 409 | `etag_mismatch` | `If-Match` 与当前文件/契约 ETag 不符 |
| 413 | `payload_too_large` | 文件超 16 MiB、契约或自查结果超 1 MiB、assistant 请求体超 1 MiB |
| 422 | `contract_violation` | 交付物提交未过契约闸门（带 `findings`） |
| 500 | `internal_error` | 存储或服务端内部错误 |
| 502 | `upstream_unavailable` | qtcloud-pi 调用失败 |
| 503 | `service_unavailable` | 鉴权未启用 |

## 资源模型

### Codebase

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `id` | string | 服务端生成 |
| `name` | string | slug，`^[a-z0-9][a-z0-9-]*$`，创建后不可改 |
| `title` | string | 必填 |
| `description` | string | 可选 |
| `target` | string | 不透明目标字符串，可选 |
| `created_at` / `updated_at` | string | ISO 8601 |

### Deliverable

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `id` | string | 服务端生成 `dl-<hex>` |
| `codebase` | string | 所属代码库名 |
| `title` | string | 必填 |
| `summary` | string | 说明 |
| `base` / `target` | string | 不透明字符串；`target` 缺省继承代码库 |
| `status` | string | `draft` / `submitted` / `assembled` / `rejected` |
| `check` | object \| 缺省 | 过闸判定 `{verdict, findings, checked_at}` |
| `created_at` / `updated_at` | string | ISO 8601 |

### Verification（云上自查结果）

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `tests` | array | `[{command, status}]`，`status` 取 `passed` / `failed` |
| `coverage_percent` | number | 可选，0–100；`tests` 与 `coverage_percent` 至少给一项 |

自查结果存对象 `codebases/<代码库>/deliverables/<交付物>/verification.json`，不进交付物文件树。

### File

列表项字段 `{name, size, etag, updated_at}`，按 `name` 升序；正文通过读取接口返回，响应头带 `ETag` 与 `Last-Modified`。路径按 `/` 分段，拒绝空段、`.`、`..` 与反斜杠。

### Contract

系统级契约是 YAML 原文（对象键 `contract.yaml`，全服务一份）。提交闸门读取 `quality` 段：

```yaml
quality:
  coverage_min: 80
  blocked_on_fail: true
  tests:
    provider: go test ./...
```

`blocked_on_fail` 缺省按拦（`true`）；契约不存在或没有 `quality` 段时不设闸。

## 端点总览

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查（公开） |
| GET | `/metadata` | 结构清单：`schema` 为 `qtcloud.code/1`，含 `path_rule` 与 `codebases` |
| GET | `/codebases` | 列代码库，按 `name` 升序 |
| POST | `/codebases` | 创建代码库；重名回 `409` |
| GET | `/codebases/{codebase}` | 读取代码库 |
| PATCH | `/codebases/{codebase}` | 更新 `title` / `description` / `target`；`name` 不可改 |
| DELETE | `/codebases/{codebase}` | 删除代码库及其交付物与文件 |
| GET | `/contract` | 读取系统契约（YAML 原文，带 `ETag`、`Last-Modified`）；未写回 `404` |
| PUT | `/contract` | 写入系统契约（YAML 原文，≤1 MiB） |
| DELETE | `/contract` | 删除系统契约（幂等 `204`） |
| GET | `/codebases/{codebase}/deliverables` | 列交付物，按创建时间升序 |
| POST | `/codebases/{codebase}/deliverables` | 创建交付物（初始 `draft`） |
| GET | `/codebases/{codebase}/deliverables/{deliverable}` | 读取交付物 |
| PATCH | `/codebases/{codebase}/deliverables/{deliverable}` | 更新字段；`status` 只允许 `submitted → assembled / rejected` |
| DELETE | `/codebases/{codebase}/deliverables/{deliverable}` | 删除交付物及文件 |
| POST | `/codebases/{codebase}/deliverables/{deliverable}/submit` | 提交装配（过契约闸门） |
| GET | `/codebases/{codebase}/deliverables/{deliverable}/verification` | 读自查结果 |
| PUT | `/codebases/{codebase}/deliverables/{deliverable}/verification` | 写自查结果 |
| DELETE | `/codebases/{codebase}/deliverables/{deliverable}/verification` | 删自查结果（幂等 `204`） |
| GET | `/codebases/{codebase}/deliverables/{deliverable}/files` | 列文件元信息 |
| GET | `/codebases/{codebase}/deliverables/{deliverable}/files/{path...}` | 读文件正文 |
| PUT | `/codebases/{codebase}/deliverables/{deliverable}/files/{path...}` | 写文件正文（≤16 MiB，支持 `If-Match`） |
| DELETE | `/codebases/{codebase}/deliverables/{deliverable}/files/{path...}` | 删文件（幂等 `204`） |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息（SSE） |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应 Agent 并删除状态（幂等 `204`） |
| GET | `/assistant/sessions/{sessionId}/deliverable/changes` | 列出沙箱与交付物文件差异 |
| POST | `/assistant/sessions/{sessionId}/deliverable/apply` | 把沙箱变更写回交付物 |

## 代码库与交付物

### 创建代码库

```http
POST /codebases
Content-Type: application/json

{"name": "web", "title": "网页生成", "description": "页面产物", "target": "devops/web"}
```

响应 `201` 返回 Codebase 对象；`name` 须匹配 slug 正则，`title` 必填，重名回 `409 conflict`。

### 列表与读取

- `GET /codebases` 返回 `{"codebases":[...]}`，按 `name` 升序；
- `GET /codebases/{codebase}/deliverables` 返回 `{"deliverables":[...]}`，按创建时间升序；
- `GET /codebases/{codebase}/deliverables/{deliverable}/files` 返回 `{"files":[...]}`。

### 更新与删除

- 代码库 `PATCH` 可改 `title`、`description`、`target`，传 `name` 回 `400`；`DELETE` 递归删交付物与文件；
- 交付物 `PATCH` 可改 `title`、`summary`、`base`、`status`；`status` 只接受 `submitted → assembled` 或 `submitted → rejected`，其余转换回 `409`；
- 交付物 `id` 与 `codebase` 不可改。

## 系统契约

- `GET /contract`：返回 YAML 原文，`Content-Type: application/yaml; charset=utf-8`，带 `ETag` 与 `Last-Modified`；不存在回 `404 not_found`。
- `PUT /contract`：请求体为 YAML 原文；空正文或非法 YAML 回 `400`，超 1 MiB 回 `413`；支持 `If-Match`，不符回 `409 etag_mismatch`；响应 `{size, etag, updated_at}`。
- `DELETE /contract`：删除契约，幂等回 `204`。
- 契约每次请求从存储读取，不编进二进制。

## 交付物文件

- **读**：`GET .../files/{path...}` 返回正文原文，带 `ETag` 与 `Last-Modified`。
- **写**：`PUT .../files/{path...}` 正文最大 16 MiB；支持 `If-Match` 乐观锁，冲突回 `409 etag_mismatch`；已装配的交付物回 `409 conflict`。
- **删**：`DELETE .../files/{path...}` 幂等回 `204`；已装配的交付物回 `409 conflict`。
- 已 `submitted` 的交付物在改文件时退回 `draft`、清 `check` 并删除自查结果。

## 自查结果

- `PUT .../verification`：请求体 JSON，`tests` 与 `coverage_percent` 至少给一项；`tests[].command` 必填、`status` 取 `passed` / `failed`；`coverage_percent` 在 0–100；超 1 MiB 回 `413`；已装配回 `409 conflict`；写入后已 `submitted` 的交付物退回 `draft`。
- `GET .../verification`：不存在回 `404 not_found`。
- `DELETE .../verification`：幂等；会退回 `draft`。

## 提交闸门

`POST /codebases/{codebase}/deliverables/{deliverable}/submit`

- 已在 `submitted`：幂等返回当前交付物；
- 非 `draft` 且非 `submitted`：回 `409 conflict`；
- `draft`：读取系统契约 `quality` 段与 `verification.json`，逐项判定：
  - `coverage_percent` 低于 `coverage_min`；
  - 契约要求的测试命令未出现在 `tests` 或状态不是 `passed`；
  - 自查结果缺失或非法；
- 有 `findings` 且 `blocked_on_fail` 为真：回 `422 contract_violation` 并附 `findings`，交付物留在 `draft`；
- 通过或不拦：写入 `check`（`verdict`、`findings`、`checked_at`）并置为 `submitted`，返回交付物对象。

## assistant 会话

### 发送消息（SSE）

`POST /assistant/sessions/{sessionId}/messages`

请求体：

```json
{"message": "把首页标题改短", "codebase": "web", "deliverable": "dl-xxxx"}
```

- `message` 必填；`codebase` 与 `deliverable` 可选，指定 `deliverable` 时必须同时指定 `codebase`；
- `sessionId` 须匹配 `^[A-Za-z0-9][A-Za-z0-9_-]*$`；
- 带 `codebase` 时把交付物文件同步到 Agent 沙箱 `codebases/<代码库>/deliverables/<交付物>/files/`，并在快照变化时注入代码库资料清单（不含正文）；
- 成功响应 `200`，`Content-Type: text/event-stream`，事件透传 qtcloud-pi（常见 `token`、`done`、`error`）；
- 错误：`400 invalid_request`、`404 not_found`（代码库/交付物不存在）、`409 conflict`（已装配）、`413 payload_too_large`（请求体超 1 MiB）、`502 upstream_unavailable`。

### 删除会话

`DELETE /assistant/sessions/{sessionId}`：释放 Agent 并删除会话状态；会话不存在也回 `204`。

### 列出变更

`GET /assistant/sessions/{sessionId}/deliverable/changes?codebase={codebase}&deliverable={deliverable}`

响应：

```json
{
  "codebase": "web",
  "deliverable": "dl-xxxx",
  "changes": [
    {"action": "create", "path": "index.html", "size": 120},
    {"action": "update", "path": "styles.css", "size": 80},
    {"action": "delete", "path": "old.html"}
  ]
}
```

`action` 取 `create` / `update` / `delete`；`delete` 只针对最近一次同步到沙箱的文件在沙箱中缺失的情况。Agent 过期回 `404 not_found` 并清理会话里的 Agent 标识。

### 写回变更

`POST /assistant/sessions/{sessionId}/deliverable/apply`

请求体 `{"codebase":"web","deliverable":"dl-xxxx"}`；把沙箱变更写回交付物文件（单文件 ≤16 MiB）。响应：

```json
{"codebase":"web","deliverable":"dl-xxxx","applied":2,"changes":[...]}
```

已装配回 `409 conflict`；上游失败 `502`。

## 数据布局

```text
<数据根目录或桶>/
├── metadata.json                                             结构清单（qtcloud.code/1）
├── contract.yaml                                             系统级契约（YAML 正本）
├── codebases/<代码库>.json                                    代码库
├── codebases/<代码库>/deliverables/<交付物>.json                交付物（含过闸判定 check）
├── codebases/<代码库>/deliverables/<交付物>/verification.json  云上自查结果
├── codebases/<代码库>/deliverables/<交付物>/files/<路径>        交付物文件正文
└── assistant/sessions/<会话>.json                             会话对应的 pi Agent 与同步状态
```

## 边界

- 不保存对话消息历史与对话列表；
- 不执行测试命令，不执行构建、发布与 git 操作；
- 装配交接协议（提交给 qtcloud-devops 并回写 `assembled` / `rejected`）尚未实现；
- 鉴权只认身份云服务账号令牌（`code:provider`），用户 JWT、租户与角色尚未接入；
- 文件版本历史与差异比较、`Idempotency-Key` 尚未实现；
- 预览按单文件 HTML 渲染，跨文件相对资源尚未统一处理。
