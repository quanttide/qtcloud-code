# provider 接口参考

`src/provider` 是编程云服务端（Go）。MVP 目标面只暴露**应用（App）**、应用文件、assistant 会话以及运行/发布动作；接口实现状态见 [provider 开发指南](../dev-guide/provider.md)。

> **状态**：以下 `/apps*`、`app/changes`、`app/apply`、`run`、`publish` 为 MVP 目标接口，尚未在当前代码落地。当前代码仍是旧 `codebase / deliverable / contract / verification / submit / assistant` 接口；迁移完成前两套并存，旧面冻结，验收后删除。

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
| 404 | `not_found` | 应用、文件、会话对象不存在 |
| 409 | `conflict` | 应用重名、状态冲突、`If-Match` 不符（`etag_mismatch`） |
| 413 | `payload_too_large` | 文件或请求体超限 |
| 422 | `invalid_manifest` | `app.yaml` 结构或 `views` 不合法 |
| 500 | `internal_error` | 存储或服务端内部错误 |
| 502 | `upstream_unavailable` | qtcloud-pi 或 Runtime 调用失败 |

## 资源模型

### App

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `name` | string | slug，`^[a-z0-9][a-z0-9-]*$`，创建后不可改 |
| `title` | string | 标题，必填 |
| `description` | string | 说明，可选 |
| `manifest` | object | 应用结构声明（`app.yaml` 解析结果），声明实体、字段与视图 |
| `status` | string | `draft` / `published` |
| `preview_url` | string | Runtime 草稿预览地址（运行后可用） |
| `access_url` | string | Runtime 发布访问地址（首次发布后可用） |
| `published` | object \| 缺省 | `{version, published_at, url}` |
| `created_at` / `updated_at` | string | ISO 8601 |

### AppFile

文件元信息 `{name, size, etag, updated_at}`。路径按 `/` 分段，拒绝空段、`.`、`..` 与反斜杠；单文件上限 16 MiB。

### DeliverableChange

assistant 变更项 `{action, path, size?}`，`action` 取 `create` / `update` / `delete`。

## 端点总览

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查（公开） |
| GET | `/apps` | 列出应用，按 `name` 升序 |
| POST | `/apps` | 创建应用 |
| GET | `/apps/{app}` | 读取应用 |
| DELETE | `/apps/{app}` | 删除应用及其草稿、发布快照 |
| GET | `/apps/{app}/files` | 列出草稿文件 |
| GET | `/apps/{app}/files/{path...}` | 读取草稿文件正文（带 `ETag`、`Last-Modified`） |
| PUT | `/apps/{app}/files/{path...}` | 写入草稿文件（≤16 MiB，支持 `If-Match`） |
| DELETE | `/apps/{app}/files/{path...}` | 删除草稿文件（幂等 `204`） |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息（SSE），请求体 `{message, app}` |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应 Agent（幂等 `204`） |
| GET | `/assistant/sessions/{sessionId}/app/changes?app={app}` | 列出沙箱与草稿的差异 |
| POST | `/assistant/sessions/{sessionId}/app/apply` | 把沙箱变更写回草稿 |
| POST | `/apps/{app}/run` | 启动/返回草稿预览地址 |
| POST | `/apps/{app}/publish` | 发布当前草稿，返回访问链接与版本 |

## 应用接口

### 创建应用

```http
POST /apps
Content-Type: application/json

{
  "name": "class-manager",
  "title": "班级管理",
  "description": "管理班级、登记学员、查询记录"
}
```

响应 `201`：`App` 对象。`name` 须匹配 slug 正则，`title` 必填，重名回 `409 conflict`。创建后可以 `files` 写入 `app.yaml` 与代码，或直接通过 assistant 生成。

### 列出与读取

- `GET /apps` → `{"apps":[...]}`，按 `name` 升序；
- `GET /apps/{app}` → `App` 对象，含 `manifest`、`status` 与发布信息。

### 删除

`DELETE /apps/{app}`：删除应用元数据、草稿文件与发布快照；不存在回 `404 not_found`。

## 应用文件

- `GET /apps/{app}/files` → `{"files":[{name, size, etag, updated_at}]}`，按 `name` 升序；
- `GET /apps/{app}/files/{path...}` → 文件正文，响应头带 `ETag` 与 `Last-Modified`；
- `PUT /apps/{app}/files/{path...}` → 写草稿；支持 `If-Match`，不符回 `409 etag_mismatch`；超过 16 MiB 回 `413 payload_too_large`；写入 `app.yaml` 时校验 manifest，不合法回 `422 invalid_manifest`；
- `DELETE /apps/{app}/files/{path...}` → 删草稿文件，幂等 `204`。

写文件只改草稿；发布快照不受影响，直到下一次 `publish`。

## assistant 会话

### 发送消息（SSE）

`POST /assistant/sessions/{sessionId}/messages`

```json
{
  "message": "做一个班级管理应用，可以管理班级、登记学员、查询记录",
  "app": "class-manager"
}
```

- `message` 必填；`app` 可选，指定时把应用草稿文件与 manifest 同步到 Agent 沙箱并注入应用说明与文件清单；
- `sessionId` 须匹配 `^[A-Za-z0-9][A-Za-z0-9_-]*$`；
- 成功返回 `200`、`Content-Type: text/event-stream`，事件透传 qtcloud-pi（常见 `token`、`done`、`error`）；
- 请求体超过 1 MiB 回 `413`；应用不存在回 `404`；上游失败回 `502`。

### 删除会话

`DELETE /assistant/sessions/{sessionId}`：释放对应 Agent 并删除会话状态；不存在也回 `204`。

### 列出变更

`GET /assistant/sessions/{sessionId}/app/changes?app={app}`

```json
{
  "app": "class-manager",
  "changes": [
    {"action": "create", "path": "app.yaml", "size": 820},
    {"action": "create", "path": "index.html", "size": 2100},
    {"action": "update", "path": "main.js", "size": 900}
  ]
}
```

Agent 过期回 `404 not_found` 并清理会话里的 Agent 标识。

### 写回变更

`POST /assistant/sessions/{sessionId}/app/apply`

请求体 `{"app":"class-manager"}`；把沙箱变更写回应用草稿（单文件 ≤16 MiB）。响应：

```json
{
  "app": "class-manager",
  "applied": 3,
  "changes": [
    {"action": "create", "path": "app.yaml", "size": 820}
  ]
}
```

写回只更新草稿，不自动发布；`app.yaml` 不合法时整次写回失败并回 `422 invalid_manifest`。

## 运行与发布

### 运行预览

`POST /apps/{app}/run`

响应 `200`：

```json
{
  "app": "class-manager",
  "preview_url": "https://apps.code.cloud.quanttide.com/preview/class-manager/"
}
```

Provider 通知或校验 Runtime 已可读取该应用草稿；Runtime 不可达回 `502 upstream_unavailable`。运行是幂等的：预览总是读取当前草稿。

### 发布

`POST /apps/{app}/publish`

Provider 把当前草稿（含 `app.yaml` 与全部文件）冻结到 `apps/<app>/published/<version>/`，并更新应用的发布指针。响应 `200`：

```json
{
  "app": "class-manager",
  "version": "v1",
  "url": "https://apps.code.cloud.quanttide.com/a/class-manager/",
  "published_at": "2026-12-29T10:00:00Z"
}
```

- 首次发布前 `status` 为 `draft`；发布后为 `published`；
- 再次发布生成新版本（`v2`、`v3`…）并切换 Runtime 的访问快照；
- 草稿缺少 `app.yaml` 或入口 `index.html` 时回 `422 invalid_manifest` / `400 invalid_request`；
- 发布快照不可变；旧版本保留用于回退（MVP 不提供回退接口）。

## 数据布局

```text
<数据根目录或桶>/
├── apps/<应用>.json                          应用元数据、manifest 与发布指针
├── apps/<应用>/files/<路径>                   草稿代码与 app.yaml
├── apps/<应用>/published/<版本>/<路径>         发布快照
└── assistant/sessions/<会话>.json             会话对应的 pi Agent 与同步状态
```

## 旧接口（迁移期冻结）

以下接口属于旧「代码库 → 交付物」模型，**不属于 MVP 主链路**，保留只为兼容旧客户端，验收后删除：

- `/metadata`、`/codebases*`、`/contract`、`verification`、`/deliverables*/submit`、`/files*`（旧路径）；
- 旧 assistant 上下文 `{message, codebase, deliverable}` 与 `deliverable/changes`、`deliverable/apply`。

## 边界

- 不保存对话消息历史与对话列表；
- 不执行应用代码、不执行构建/发布流水线与 git 操作；
- 用户 JWT、租户与复杂权限不接入；发布链接默认可分享；
- 文件版本历史、`Idempotency-Key` 与回退接口不属于 MVP。
