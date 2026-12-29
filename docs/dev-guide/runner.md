# runner 开发指南

`src/runner` 是 MVP 新增的最小运行环境（Go 实现）：让生成的应用真正跑起来，并自带一层显性化的表单/表格与记录存储。它**不依赖办公云**，借鉴的是办公云把结构显性化的思路。

> **状态**：`v0.1.0-alpha.4` 已实现 Go 工程骨架、Provider 内容来源（支持 `client_credentials` 换取服务令牌）、`/preview` `/a` 静态服务（内容交付协议）、manifest 校验与 `/api/{app}/schema`、记录存储（file / OSS）与记录 CRUD、薄 JS SDK（`__sdk.js`）与标准视图页面（`__views/{view}`）；已部署到 FC 3.0 函数 `qtcloud-code-runner-prod` + 私有桶 `qtcloud-code-runner` + CDN 域名 `https://run.code.cloud.quanttide.com`（`runner/*` tag 触发 `deploy-runner.yml`）。接口与 manifest 规范见 [runner 接口参考](../api-references/runner.md)。

## 职责

1. **运行应用**：
   - `/preview/{app}/...` 运行应用绑定代码库的当前草稿文件；
   - `/a/{app}/...` 运行应用已发布快照；
   - 支持 `index.html`、CSS、JS、图片等相对路径资源与 SPA 回退；
   - 响应中带合理的缓存头：预览不缓存，发布静态资源可长缓存。
2. **manifest 校验**：解析 `app.yaml`，校验实体、字段类型、必填与引用关系，拒绝非法结构。
3. **记录存储与数据 API**：按实体提供记录列表、创建、读取、更新、删除与简单查询。
4. **表单/表格能力**：按 manifest 的 `views` 提供标准表单/表格渲染或薄 JS SDK，生成的应用不重复造数据层。
5. **隔离**：应用代码不接触存储凭据，只调用同源 Runner API；不同应用的数据、代码与发布快照互相隔离。

## 内容交付协议（借鉴学习云）

静态文件服务对齐学习云作品内容端点的做法（MVP 的数据来自 Provider 草稿与发布快照；后续可替换为 Gitea ref）：

- 流式输出，不把大文件整读进内存；支持 `GET` / `HEAD`、`Range`（206）、`If-None-Match` / `If-Modified-Since`（304）；
- `Content-Type` 按扩展名显式映射，HTML 严格 `text/html`；响应带 `X-Content-Type-Options: nosniff` 与 `Content-Disposition: inline`；
- 路径限制在应用对应代码/快照内，拒绝 `..`、反斜杠与空段；不暴露 `README.md`、`SOURCE.txt` 一类元文件；
- 缓存：`/preview/{app}/` 不缓存或短缓存；`/a/{app}/` 的发布资源可长缓存（版本不可变时）；
- SPA 回退只对无扩展名的页面路径生效，缺少的 `.js` / `.css` 等静态资源不得回退成 HTML；
- 发布前做静态依赖检查：入口存在，入口引用的相对路径资源存在（只做文本匹配，不执行脚本）。

内容来源抽象为接口：MVP 实现为 Provider 草稿/发布快照；将来切换到 Gitea ref（方案 B）时只换实现，不动路由与协议。Gitea 接入的前置条件与避坑见 [provider 开发指南](provider.md)。

## 不做什么

- 不做独立低代码编辑器（没有拖拽建模、设计器与发布后台）；
- 不做组件市场、工作流引擎、审批、复杂权限系统；
- 不做通用 SQL/复杂关系查询与跨实体事务；
- 不调用办公云或其他外部表单/表格服务。

## 建议目录结构

```text
src/runner/
├── cmd/server/              进程入口与路由挂载
├── internal/manifest/       app.yaml 解析与校验
├── internal/records/        记录 CRUD、查询与存储布局
├── internal/static/         草稿/发布快照文件服务
├── internal/views/          表单/表格视图协议与渲染骨架
├── internal/store/          本地目录 / OSS 存储适配
├── web/                     运行时薄 SDK 与基础样式（如需要）
└── testdata/                班级管理应用样例（manifest + 文件）
```

## 记录存储

MVP 用每个记录一个 JSON 对象，按应用隔离：

```text
<数据根目录或桶>/
└── applications/<app>/records/<entity>/<record-id>.json
```

记录归应用，不归代码库；草稿预览与已发布快照读写同一份记录。

- 记录形状：`{id, ...fields, created_at, updated_at}`；
- `id` 由 Runner 生成（例如 `rec-<随机>`），创建时忽略请求体里的 `id`；
- 写入前按 manifest 校验字段：未知字段、类型不符、必填缺失、引用目标不存在均回 `400 invalid_record`；
- 列表默认按创建时间升序，支持 `limit` / `offset` 与字段精确匹配过滤；MVP 不做全文检索和复杂排序；
- 并发：对象存储无事务，MVP 接受同记录并发覆盖（最后写入生效）；后续需要时再加版本号/`If-Match`。

## 文件服务与快照

- 草稿文件来自 Provider：Runner 根据应用绑定的 `codebase`，通过 Provider 内部只读接口或共享对象前缀读取 `codebases/<codebase>/files/`；
- 发布快照来自 `applications/<app>/published/<版本>/`；应用元数据里记录当前发布版本；
- `/preview/{app}/` 永远读绑定代码库的草稿，`/a/{app}/` 永远读当前发布快照；
- 路径规范化：拒绝 `..`、反斜杠与空段，避免目录穿越；
- `app.yaml` 位于代码库根目录（草稿与发布快照同相对路径），入口未指定时依次找 `index.html`；路由找不到物理文件时回退 `index.html`（单页应用）。

## 表单/表格协议

manifest 的 `views` 描述标准视图，Runner 提供两种消费方式：

1. **Runner 渲染**：按 `type: form | table` 与 `entity` / `fields` / `columns` 生成标准 HTML/JS，并调用记录 API；
2. **应用 SDK**：生成应用通过薄 SDK 获取 schema、渲染表单/表格、直接调用记录 API，便于定制页面。

MVP 以「声明式视图 + 薄 SDK」为最小集合，不做可视化编辑器；AI 可以在标准视图之外直接写自定义 HTML/JS，但数据读写仍走 Runner API。

## 安全与隔离

- 应用代码运行在 Runner 域名下，只能访问 `/api/{app}/...`，不可访问 Provider 管理接口；
- Provider 与 Runner 之间使用身份云服务令牌或内网鉴权，不把管理凭据下发到浏览器；
- 发布链接默认可分享；需要时可选访问码，不实现账号、角色与组织权限；
- iframe 预览仍保持 `sandbox="allow-scripts"`（如预览由 Lite/Studio 嵌入时）。

## 运行与配置

建议环境变量：

| 变量 | 用途 |
|:-----|:-----|
| `LISTEN_ADDR` | 监听地址，默认 `:8090` |
| `QTCLOUD_CODE_STORE_DRIVER` / `QTCLOUD_CODE_STORE_PATH` | 记录存储驱动（`file` / `oss`）与数据目录或桶名（`applications/<app>/records/...`） |
| `QTCLOUD_CODE_OSS_ENDPOINT` / `QTCLOUD_CODE_OSS_ACCESS_KEY_ID` / `_SECRET` | oss 驱动端点与凭据 |
| `QTCLOUD_CODE_PROVIDER_BASE_URL` | 读取应用元数据/快照的 Provider 基址 |
| `QTCLOUD_CODE_AUTH_CLIENT_ID` / `_CLIENT_SECRET` / `QTCLOUD_CODE_AUTH_TOKEN_URL` | 服务账号凭据，按 `client_credentials` 换取 15 分钟服务令牌（`scope code:provider`）；生产由仓库 secrets 注入 |
| `QTCLOUD_CODE_PROVIDER_TOKEN` | 静态服务令牌（未配客户端凭据时的回退，适合本地联调） |
| `QTCLOUD_CODE_RUNNER_PUBLIC_BASE` | 生成访问链接时使用的外部基址 |

## 部署（预发布）

- 入口：`https://run.code.cloud.quanttide.com`（CDN 加速域名，回源 FC HTTP 触发器；源站 Host 设为触发器域名，缓存统一关闭 `ttl=0`）；FC 自定义域名因域名备案到阿里云账号的校验未通过而不用。
- 记录存储：私有 OSS 桶 `qtcloud-code-runner`（`QTCLOUD_CODE_STORE_DRIVER=oss`）。
- 发布：推 `runner/*` tag 触发 `.github/workflows/deploy-runner.yml`（go vet/test → 构建镜像推 ACR → `terraform apply -target` → 回读 `/healthz`）。
- 证书：`~/.acme.sh/run.code.cloud.quanttide.com_ecc`，续期绑定脚本 `~/.acme.sh/deploy-cdn-cert-code-cloud-run.sh`。
- 基础设施定义见 `manifests/terraform/runner.tf`。

## 验收

```bash
cd src/runner
gofmt -l . && go vet ./... && go test ./...
```

端到端最小验收：

1. 为 `class-manager` 读取绑定代码库的 `manifest` 与草稿文件，`/preview/class-manager/` 可打开；
2. 通过 `/api/class-manager/records/classes` 创建班级，`students` 登记学员时引用存在的 `class_id`，`records` 查询返回结果；
3. 发布后 `/a/class-manager/` 可被未登录浏览器打开并读写同一记录存储；
4. 非法 manifest、未知字段、越权访问其他 app 数据均被拒绝。
