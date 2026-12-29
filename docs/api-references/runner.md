# runner 接口参考

`src/runner` 是编程云 MVP 的最小运行环境：运行应用草稿/发布快照、读取 `app.yaml` 结构声明、提供记录 CRUD 与表单/表格能力。草稿文件来自应用绑定的代码库，发布快照与记录归应用。**不依赖办公云**，记录存储与视图渲染都在编程云内部完成。

> **状态**：`v0.1.0-alpha.4` 已实现 `/preview/{app}/...`、`/a/{app}/...` 静态服务、`/healthz`、`/api/{app}/schema`、记录 CRUD（`invalid_manifest` / `invalid_record` 带 `details`）、薄 SDK（`/preview|a/{app}/__sdk.js`）与标准视图页面（`/preview|a/{app}/__views/{view}`）；部署入口 `https://run.code.cloud.quanttide.com`。开发说明见 [runner 开发指南](../dev-guide/runner.md)。

## 基础信息

| 项 | 值 |
|:---|:---|
| 本地基址 | `http://127.0.0.1:8090`（`LISTEN_ADDR` 可改） |
| 线上基址（建议） | `https://apps.code.cloud.quanttide.com` |
| 响应格式 | JSON（`application/json; charset=utf-8`）；静态文件按扩展名 |
| 鉴权 | 用户访问应用与数据接口默认公开（MVP）；Provider→Runner 内部调用带身份云服务令牌 |

## 路由总览

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/preview/{app}/...` | 运行应用绑定代码库的当前草稿（代码与 `app.yaml`） |
| GET | `/a/{app}/...` | 运行当前发布快照；`/a/{app}/` 返回入口 |
| GET | `/api/{app}/schema` | 返回应用 manifest（结构声明）；`?source=draft\|published` 可选 |
| GET | `/preview\|a/{app}/__sdk.js` | 薄 JS SDK（`schema` / `records` / `renderForm` / `renderTable`） |
| GET | `/preview\|a/{app}/__views/{view}` | 标准表单/表格视图页面 |
| GET | `/api/{app}/records/{entity}` | 查询记录列表 |
| POST | `/api/{app}/records/{entity}` | 创建记录 |
| GET | `/api/{app}/records/{entity}/{id}` | 读取单条记录 |
| PATCH | `/api/{app}/records/{entity}/{id}` | 更新记录 |
| DELETE | `/api/{app}/records/{entity}/{id}` | 删除记录（返回 `204`） |
| GET | `/healthz` | 健康检查 |

记录存储位于 `applications/<app>/records/<entity>/<id>.json`，按应用隔离；草稿预览与发布快照读写同一份记录。

`/api/{app}/...` 使用的 manifest 默认读取当前发布快照的 `app.yaml`，应用尚未发布时回退绑定代码库草稿；可用查询参数 `source=draft|published` 显式指定（例如预览页调用时带 `source=draft`）。

预览与发布访问只提供 GET/HEAD 静态资源；不通过路径读取其他应用的数据或文件。

静态文件响应遵循与学习云内容端点相同的协议：流式输出、支持 Range（206）与条件请求（304）、按扩展名确定 `Content-Type`（HTML 严格 `text/html`）、`X-Content-Type-Options: nosniff`、`Content-Disposition: inline`、拒绝路径穿越、不暴露 `README.md` / `SOURCE.txt`；`/preview/{app}/` 短缓存或不缓存，`/a/{app}/` 的不可变版本资源可长缓存。SPA 回退只对无扩展名的页面路径生效。

## app.yaml（manifest）

`app.yaml` 是应用结构正本，放在应用绑定代码库的根目录（草稿与发布快照同相对路径）。示例（班级管理应用）：

```yaml
name: class-manager
title: 班级管理

entities:
  classes:
    title: 班级
    fields:
      name: {type: string, required: true}
      grade: {type: string}
      note: {type: text}
  students:
    title: 学员
    fields:
      name: {type: string, required: true}
      class_id: {type: reference, target: classes, required: true}
      phone: {type: string}
  records:
    title: 登记记录
    fields:
      student_id: {type: reference, target: students, required: true}
      class_id: {type: reference, target: classes}
      recorded_at: {type: date, required: true}
      content: {type: text}

views:
  - id: classes-table
    title: 班级列表
    type: table
    entity: classes
    columns: [name, grade, note]
  - id: student-form
    title: 登记学员
    type: form
    entity: students
    fields: [name, class_id, phone]
  - id: records-table
    title: 查询记录
    type: table
    entity: records
    columns: [student_id, class_id, recorded_at, content]
```

字段约束：

| 字段 | 说明 |
|:-----|:-----|
| `name` | 应用标识，与 Provider 的 application name 一致 |
| `title` | 展示标题 |
| `entities` | 实体集合，键为实体 slug（`^[a-z][a-z0-9-]*$`） |
| `entities.<slug>.title` | 展示名 |
| `entities.<slug>.fields` | 字段集合，键为字段 slug |
| `fields.<name>.type` | 支持 `string` / `text` / `number` / `boolean` / `date` / `datetime` / `reference`；MVP 可扩展枚举 |
| `fields.<name>.required` | 是否必填，默认 `false` |
| `fields.<name>.target` | `type: reference` 时必须给目标实体 |
| `views` | 标准视图列表：`type` 取 `form` / `table`；`entity` 必填；表单用 `fields`，表格用 `columns` |

校验失败返回 `422 invalid_manifest`，`details` 列出具体字段路径与原因；应用代码仍可调用记录 API，但 manifest 不合法时 Provider 拒绝发布。

## 记录接口

记录统一形状：

```json
{
  "id": "rec-01J...",
  "name": "高一（1）班",
  "grade": "高一",
  "note": "",
  "created_at": "2026-12-29T10:00:00Z",
  "updated_at": "2026-12-29T10:00:00Z"
}
```

### 查询列表

`GET /api/{app}/records/{entity}?limit=50&offset=0&class_id=cls-1`

- 查询参数支持 `limit`（默认 50，最大 200）、`offset`（默认 0）与按字段的精确匹配过滤（如 `class_id=...`）；
- 响应 `200`：

```json
{
  "records": [{"id": "rec-...", "name": "..."}],
  "total": 1
}
```

### 创建

`POST /api/{app}/records/{entity}`

```json
{"name": "高一（1）班", "grade": "高一"}
```

- 校验字段类型、必填与 `reference` 目标存在；
- 忽略请求体里的 `id`、`created_at`、`updated_at`；
- 成功 `201` 返回完整记录；非法字段回 `400 invalid_record`，`details` 列出字段路径与原因（未知字段 / 类型不符 / 必填缺失 / 引用目标不存在）。

### 读取 / 更新 / 删除

- `GET /api/{app}/records/{entity}/{id}` → 记录或 `404 not_found`；
- `PATCH /api/{app}/records/{entity}/{id}` → 部分字段更新，返回记录；未知字段或类型错误回 `400`；
- `DELETE /api/{app}/records/{entity}/{id}` → `204`；不存在回 `404`。

## 视图协议与 SDK

Runner 用 manifest 的 `views` 提供标准表单/表格；生成的应用可选择：

1. **标准视图页面**：Runner 提供 `/preview/{app}/__views/{view-id}` 或同等资源，按 `type` 渲染表单/表格并调用记录 API；
2. **薄 JS SDK**：在应用页面引入 Runner 提供的 `/preview/{app}/__sdk.js`（发布路径同名），提供：
   - `window.qtcloudCode.schema()`：读取 manifest；
   - `window.qtcloudCode.records(entity)`：`list / create / get / update / delete`；
   - `window.qtcloudCode.renderForm(viewId, container)` / `renderTable(viewId, container)`：标准表单/表格；
   - SDK 内部只请求 `/api/{app}/...`，不持有任何管理凭据。

SDK 与视图是 MVP 的最小实现，目标是让 AI 少写数据层样板，不做拖拽式低代码编辑器。

## 数据与错误

| HTTP | code | 场景 |
|:-----|:-----|:-----|
| 400 | `invalid_record` | 未知字段、必填缺失、类型不符、引用目标不存在 |
| 400 | `invalid_request` | 查询参数非法；发布前检查发现入口或引用资源缺失 |
| 404 | `not_found` | 应用、实体、记录或快照不存在 |
| 422 | `invalid_manifest` | manifest 不合法 |
| 500 | `internal_error` | 存储或内部错误 |
| 502 | `upstream_unavailable` | 读取 Provider 应用/快照失败 |

预览或发布应用缺少 `index.html` 时，`/preview/{app}/` 或 `/a/{app}/` 返回 `404` 或错误页面。

## 存储

```text
<数据根目录或桶>/
└── applications/<app>/records/<entity>/<record-id>.json
```

应用代码与发布快照仍归 Provider 存储；Runner 只读取它们并负责运行，记录数据按应用隔离。草稿与发布应用访问同一份记录存储。
