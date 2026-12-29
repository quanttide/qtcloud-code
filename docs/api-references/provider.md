# provider 接口参考

`src/provider` 是编程云服务端（Go）。MVP 目标面暴露两个基本概念：**代码库（Codebase）**保存源码与 `app.yaml`，**应用（Application）**引用代码库并承接运行、发布；另外提供 assistant 会话与运行/发布动作。接口实现状态见 [provider 开发指南](../dev-guide/provider.md)。

> **状态**：`codebases`、代码库文件（`/codebases/{codebase}/files`，含 `app.yaml` manifest 校验）、`applications`、`run`、`publish` 与内部只读内容接口已在 `v0.1.0-alpha.6` 落地；assistant 的 `codebase/changes`、`codebase/apply` 与任务体 `{message, codebase}` 尚待落地。旧 `codebase → deliverable → files`、`contract` / `verification` / `submit` 与 assistant（`codebase/deliverable`）冻结，迁移完成前两套并存，验收后删除。

## 基础信息

| 项 | 值 |
|:---|:---|
| 线上基址 | `https://api.quanttide.com/qtcloud-code` |
| 本地地址 | `http://127.0.0.1:8080`（`LISTEN_ADDR` 可改） |
| 响应格式 | `application/json; charset=utf-8`；文件正文按原样返回 |
| 鉴权 | `Authorization: Bearer <身份云服务令牌>`；`/healthz` 公开 |
| 健康检查 | `GET /healthz` → `{"status":"ok","driver":"file\|oss"}` |

服务令牌校验沿用现有 `internal/auth`：`iss` 默认 `https://api.quanttide.com/qtcloud-auth`、`aud` 为 `qtcloud-code`、scope 须含 `code:provider`；本地验签（JWKS 或静态公钥），不认静态共享密钥；未配置鉴权时不挂载业务路由。

## 错误

统一错误体：

```json
{
  "error": {
    "code": "not_found",
    "message": "应用不存在"
  }
}
```

| HTTP | code | 场景 |
|:-----|:-----|:-----|
| 400 | `invalid_request` | 参数、路径或请求体校验失败 |
| 401 | `unauthorized` / `token_expired` | 缺少凭据、令牌无效/过期 |
| 403 | `forbidden` | 服务令牌缺少 `code:provider` scope |
| 404 | `not_found` | 代码库、应用、文件、会话对象不存在 |
| 409 | `conflict` | 代码库/应用重名、状态冲突、`If-Match` 不符（`etag_mismatch`） |
| 413 | `payload_too_large` | 文件或请求体超限 |
| 422 | `invalid_manifest` | `app.yaml` 结构或 `views` 不合法 |
| 500 | `internal_error` | 存储或服务端内部错误 |
| 502 | `upstream_unavailable` | qtcloud-pi 或 Runner 调用失败 |

## 资源模型

### Codebase

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `id` | string | 服务端生成的标识 |
| `name` | string | slug，`^[a-z0-9][a-z0-9-]*$`，创建后不可改 |
| `title` | string | 标题，必填 |
| `description` | string | 说明，可选 |
| `target` | string | 既有字段，不透明字符串，可选 |
| `created_at` / `updated_at` | string | ISO 8601 |

代码库直接持有文件（`codebases/<codebase>/files/`），含根目录 `app.yaml`。

### Application

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `name` | string | slug，`^[a-z0-9][a-z0-9-]*$`，创建后不可改 |
| `title` | string | 标题，必填 |
| `description` | string | 说明，可选 |
| `codebase` | string | 绑定的代码库名；创建时缺省等于 `name`，不存在则一并创建 |
| `manifest` | object | 绑定代码库根目录 `app.yaml` 的解析结果（只读投影） |
| `status` | string | `draft` / `published` |
| `preview_url` | string | Runner 草稿预览地址（运行后可用） |
| `access_url` | string | Runner 发布访问地址（首次发布后可用） |
| `published` | object \| 缺省 | `{version, published_at, url}` |
| `created_at` / `updated_at` | string | ISO 8601 |

### CodebaseFile

文件元信息 `{name, size, etag, updated_at}`。路径按 `/` 分段，拒绝空段、`.`、`..` 与反斜杠；单文件上限 16 MiB。

### FileChange

assistant 变更项 `{action, path, size?}`，`action` 取 `create` / `update` / `delete`。

## 端点总览

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查（公开） |
| GET / POST | `/codebases` | 列出、创建代码库 |
| GET / PATCH / DELETE | `/codebases/{codebase}` | 读取、更新、删除代码库 |
| GET | `/codebases/{codebase}/files` | 列出代码库文件 |
| GET | `/codebases/{codebase}/files/{path...}` | 读取文件正文（带 `ETag`、`Last-Modified`） |
| PUT | `/codebases/{codebase}/files/{path...}` | 写入文件（≤16 MiB，支持 `If-Match`） |
| DELETE | `/codebases/{codebase}/files/{path...}` | 删除文件（幂等 `204`） |
| GET / POST | `/applications` | 列出、创建应用 |
| GET / DELETE | `/applications/{app}` | 读取、删除应用 |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息（SSE），请求体 `{message, codebase}` |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应 Agent（幂等 `204`） |
| GET | `/assistant/sessions/{sessionId}/codebase/changes?codebase={codebase}` | 列出沙箱与代码库的差异 |
| POST | `/assistant/sessions/{sessionId}/codebase/apply` | 把沙箱变更写回代码库草稿 |
| POST | `/applications/{app}/run` | 启动/返回草稿预览地址 |
| POST | `/applications/{app}/publish` | 发布当前草稿，返回访问链接与版本 |
| GET | `/internal/applications/{app}/manifest?source=` | 内部只读：返回草稿或发布快照的 manifest（Runner 调用） |
| GET | `/internal/applications/{app}/files?source=` | 内部只读：列出草稿或发布快照的文件 |
| GET | `/internal/applications/{app}/files/{path...}?source=` | 内部只读：读取草稿或发布快照的文件正文 |

## 代码库接口

### 创建代码库

```http
POST /codebases
Content-Type: application/json

{
  "name": "class-manager",
  "title": "班级管理",
  "description": "管理班级、登记学员、查询记录"
}
```

响应 `201`：`Codebase` 对象。`name` 须匹配 slug 正则，`title` 必填，重名回 `409 conflict`。通常由创建应用时自动建立，也可单独创建。

### 列出、读取与删除

- `GET /codebases` → `{"codebases":[...]}`，按 `name` 升序；
- `GET /codebases/{codebase}` → `Codebase` 对象；
- `PATCH /codebases/{codebase}` → 更新 `title` / `description` / `target`，`name` 不可改；
- `DELETE /codebases/{codebase}` → 删除代码库及其文件；仍被应用引用时回 `409 conflict`。

## 代码库文件

- `GET /codebases/{codebase}/files` → `{"files":[{name, size, etag, updated_at}]}`，按 `name` 升序；
- `GET /codebases/{codebase}/files/{path...}` → 文件正文，响应头带 `ETag` 与 `Last-Modified`；
- `PUT /codebases/{codebase}/files/{path...}` → 写入草稿；支持 `If-Match`，不符回 `409 etag_mismatch`；超过 16 MiB 回 `413 payload_too_large`；写入 `app.yaml` 时校验 manifest，不合法回 `422 invalid_manifest`；
- `DELETE /codebases/{codebase}/files/{path...}` → 删除文件，幂等 `204`。

写文件只改代码库草稿；已发布应用的快照不受影响，直到下一次 `publish`。

## 应用接口

### 创建应用

```http
POST /applications
Content-Type: application/json

{
  "name": "class-manager",
  "title": "班级管理",
  "description": "管理班级、登记学员、查询记录"
}
```

响应 `201`：`Application` 对象。

- `name` 须匹配 slug 正则，`title` 必填，重名回 `409 conflict`；
- `codebase` 可选，缺省等于 `name`；对应代码库不存在时，一并创建（`title` 取应用标题）；
- 创建应用不会创建文件；随后可写代码库文件，或直接通过 assistant 生成。

### 列出与读取

- `GET /applications` → `{"applications":[...]}`，按 `name` 升序，含 `status`、`access_url`；
- `GET /applications/{app}` → `Application` 对象，含 `codebase`、`manifest` 与发布信息。

### 删除

`DELETE /applications/{app}`：删除应用元数据与发布快照；不删除所绑定的代码库；不存在回 `404 not_found`。

## assistant 会话

### 发送消息（SSE）

`POST /assistant/sessions/{sessionId}/messages`

```json
{
  "message": "做一个班级管理应用，可以管理班级、登记学员、查询记录",
  "codebase": "class-manager"
}
```

- `message` 必填；`codebase` 可选，指定时把代码库草稿文件（含 `app.yaml`）同步到 Agent 沙箱并注入代码库说明与文件清单；
- `sessionId` 须匹配 `^[A-Za-z0-9][A-Za-z0-9_-]*$`；
- 成功返回 `200`、`Content-Type: text/event-stream`，事件透传 qtcloud-pi（常见 `token`、`done`、`error`）；
- 请求体超过 1 MiB 回 `413`；代码库不存在回 `404`；上游失败回 `502`。

### 删除会话

`DELETE /assistant/sessions/{sessionId}`：释放对应 Agent 并删除会话状态；不存在也回 `204`。

### 列出变更

`GET /assistant/sessions/{sessionId}/codebase/changes?codebase={codebase}`

```json
{
  "codebase": "class-manager",
  "changes": [
    {"action": "create", "path": "app.yaml", "size": 820},
    {"action": "create", "path": "index.html", "size": 2100},
    {"action": "update", "path": "main.js", "size": 900}
  ]
}
```

Agent 过期回 `404 not_found` 并清理会话里的 Agent 标识。

### 写回变更

`POST /assistant/sessions/{sessionId}/codebase/apply`

请求体 `{"codebase":"class-manager"}`；把沙箱变更写回代码库草稿（单文件 ≤16 MiB）。响应：

```json
{
  "codebase": "class-manager",
  "applied": 3,
  "changes": [
    {"action": "create", "path": "app.yaml", "size": 820}
  ]
}
```

写回只更新代码库草稿，不自动发布；`app.yaml` 不合法时整次写回失败并回 `422 invalid_manifest`。

## 运行与发布

### 运行预览

`POST /applications/{app}/run`

响应 `200`：

```json
{
  "app": "class-manager",
  "preview_url": "https://apps.code.cloud.quanttide.com/preview/class-manager/"
}
```

Provider 校验 Runner 可读取应用绑定代码库的当前草稿；Runner 不可达回 `502 upstream_unavailable`。运行是幂等的：预览总是读取当前草稿。

### 发布

`POST /applications/{app}/publish`

Provider 把应用绑定代码库的当前草稿（含 `app.yaml` 与全部文件）冻结到 `applications/<app>/published/<version>/`，并更新应用的发布指针。响应 `200`：

```json
{
  "app": "class-manager",
  "version": "v1",
  "url": "https://apps.code.cloud.quanttide.com/a/class-manager/",
  "published_at": "2026-12-29T10:00:00Z"
}
```

- 首次发布前 `status` 为 `draft`；发布后为 `published`；
- 再次发布生成新版本（`v2`、`v3`…）并切换 Runner 的访问快照；
- 代码库草稿缺少 `app.yaml` 时回 `422 invalid_manifest`，缺少入口 `index.html` 时回 `400 invalid_request`；`app.yaml` 的 `name` 与应用 `name` 不一致回 `422 invalid_manifest`；
- 发布快照不可变；旧版本保留用于回退（MVP 不提供回退接口）。

## 内部只读内容接口（Runner 调用）

供 Runner 按应用读取绑定代码库的草稿或当前发布快照；同样要求 `Authorization: Bearer <身份云服务令牌>`（scope `code:provider`）。`source` 取 `draft`（缺省）或 `published`：

- `GET /internal/applications/{app}/manifest?source=` → 解析后的 manifest；`app.yaml` 缺失或不合法回 `422 invalid_manifest`；
- `GET /internal/applications/{app}/files?source=` → `{"files":[{name, size, etag, updated_at}]}`，按 `name` 升序；
- `GET /internal/applications/{app}/files/{path...}?source=` → 文件正文，响应头带 `ETag` 与 `Last-Modified`；

`draft` 读绑定代码库当前草稿；`published` 读当前发布指针指向的不可变快照，应用尚未发布回 `404 not_found`；`source` 非法回 `400 invalid_request`。

## 数据布局

```text
<数据根目录或桶>/
├── codebases/<代码库>.json                       代码库元数据
├── codebases/<代码库>/files/<路径>                草稿代码与 app.yaml
├── applications/<应用>.json                       应用元数据、codebase 引用与发布指针
├── applications/<应用>/published/<版本>/<路径>     发布快照
├── applications/<应用>/records/<实体>/<记录>.json  记录（Runner 写入）
└── assistant/sessions/<会话>.json                 会话对应的 pi Agent 与同步状态
```

## 旧接口（迁移期冻结）

以下接口属于旧「代码库 → 交付物」模型，**不属于 MVP 主链路**，保留只为兼容旧客户端，验收后删除：

- `/metadata`、`/contract`、`/codebases/{codebase}/deliverables*`（含 `submit` / `verification`）、旧 `/files*` 路径；
- 旧 assistant 上下文 `{message, codebase, deliverable}` 与 `deliverable/changes`、`deliverable/apply`。

## 内容交付与后续 Gitea 接入

MVP 的发布快照由 Provider 自己保存，不依赖 Gitea；静态内容通过 Runner 的预览/发布路由按流式协议交付（Range、条件请求、按扩展名定 `Content-Type`、路径隔离，详见 [runner 接口参考](runner.md)）。发布前在同一环节做入口与相对依赖的静态检查。

后续（MVP 验收后）Gitea 作为代码库正本（方案 B）：代码库增加 `repo` 与分支，草稿即分支，发布即不可变 tag 或 commit ref，`Application.published` 记录 `{version, ref, url}`，不再保存发布快照文件；不采用「Provider 存草稿、发布再推 Gitea」的双正本方案。触发条件为 `qtcloud-gitea` 网关、写入机器人与独立组织就绪；设计说明见 [provider 开发指南](../dev-guide/provider.md)。

## 边界

- 不保存对话消息历史与对话列表；
- 不执行应用代码、不执行构建/发布流水线与 git 操作；
- 用户 JWT、租户与复杂权限不接入；发布链接默认可分享；
- 文件版本历史、`Idempotency-Key` 与回退接口不属于 MVP。
