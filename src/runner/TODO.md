# runner TODO（技术实现与预发布任务）

> **分工（2026-12-29）**：本文件承载 Runner **技术实现与预发布任务**；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局版本批次见根 [TODO.md](../../TODO.md)。

## 当前基线

- 版本：`0.1.0-alpha.4`（`src/runner/CHANGELOG.md` 定版；已打 `runner/v0.1.0-alpha.4` 并部署到 `run.code.cloud.quanttide.com`）；无版本字段。
- 已有：Go 工程骨架、`/healthz`、Provider 只读内容来源（`internal/provider`，支持 `client_credentials` 换取服务令牌）、`/preview/{app}/...` 与 `/a/{app}/...` 静态服务与内容交付协议、`app.yaml` manifest 解析校验（`internal/manifest`）、`/api/{app}/schema`、记录存储（file / OSS）与记录 CRUD API、薄 JS SDK（`__sdk.js`）与标准视图页面（`__views/{view}`）、`testdata/class-manager` 样例与端到端测试、`Dockerfile`、FC + 私有桶 + CDN 部署。
- 依赖：Provider 只读内容来源（草稿 `codebases/<codebase>/files/`、发布快照 `applications/<app>/published/<version>/`）与 `manifest`。

## 目标契约

- 路由：`GET /preview/{app}/...`（草稿）、`GET /a/{app}/...`（发布快照）、`GET /api/{app}/schema`、`GET/POST /api/{app}/records/{entity}`、`GET/PATCH/DELETE /api/{app}/records/{entity}/{id}`、`GET /healthz`。
- 内容交付：流式、`GET/HEAD`、Range/206、`If-None-Match`/`If-Modified-Since` 304、按扩展名定 `Content-Type`（HTML 严格 `text/html`）、`X-Content-Type-Options: nosniff`、`Content-Disposition: inline`、路径穿越拒绝、`README.md`/`SOURCE.txt` 不暴露、`/preview` 短缓存/不缓存、`/a` 不可变版本可长缓存、SPA 回退仅无扩展名路径。
- manifest：`app.yaml` 解析与校验（实体、字段类型 `string/text/number/boolean/date/datetime/reference`、`required`、`target`、`views` 的 `form`/`table`）；非法回 `422 invalid_manifest`。
- 记录：`{id, ...fields, created_at, updated_at}`，`id` 由 Runner 生成；未知字段/类型不符/必填缺失/引用目标不存在回 `400 invalid_record`；列表支持 `limit/offset` 与字段精确过滤。
- 视图：按 `views` 渲染标准表单/表格；提供 `/preview/{app}/__sdk.js`（`window.qtcloudCode.schema/records/renderForm/renderTable`），只调用同源 `/api/{app}/...`。
- 配置：`LISTEN_ADDR`、`QTCLOUD_CODE_STORE_*` / `QTCLOUD_CODE_OSS_*`、`QTCLOUD_CODE_PROVIDER_BASE_URL`、`QTCLOUD_CODE_AUTH_*`、`QTCLOUD_CODE_RUNNER_PUBLIC_BASE`。

## 预发布任务

### `v0.1.0-alpha.1`：骨架与静态运行

- [x] Go 工程骨架、配置加载、`/healthz` 与路由挂载
- [x] Provider 只读内容来源接口（草稿/发布快照文件；manifest 读取随 alpha.2 补）
- [x] `/preview/{app}/` 与 `/a/{app}/` 多文件静态服务、SPA 回退与内容交付协议
- [x] 测试：静态协议（Content-Type、Range/206、304、HEAD、路径穿越、元文件、SPA 回退、草稿/发布隔离、上游失败）与 `go test ./...` 绿

### `v0.1.0-alpha.2`：manifest 与记录

- [x] `app.yaml` 解析与校验、`422 invalid_manifest` 与 `details`
- [x] 记录存储布局 `applications/<app>/records/<entity>/<id>.json` 与 CRUD API
- [x] 字段校验与引用目标检查、`400 invalid_record`；应用隔离
- [x] 测试：manifest 合法/非法矩阵、记录 CRUD 与隔离、过滤与分页

### `v0.1.0-alpha.3`：视图与端到端

- [x] 表单/表格视图协议与 `/preview|a/{app}/__sdk.js` 薄 SDK
- [x] `testdata/` 班级管理样例（manifest + 页面）与端到端：预览建班级/登记学员/查询记录、发布后访问与持久化
- [x] 闸门：`cd src/runner && gofmt -l . && go vet ./... && go test ./...`

### `v0.1.0-alpha.4`：客户端凭据与部署

- [x] Provider 客户端 `client_credentials` 换取身份云服务令牌（缓存与 401 重试）
- [x] FC 3.0 函数 `qtcloud-code-runner-prod`、私有桶 `qtcloud-code-runner`、CDN 域名 `run.code.cloud.quanttide.com`、DNS CNAME、`deploy-runner.yml`
- [x] 线上回读：`https://run.code.cloud.quanttide.com/healthz`、`/preview/class-manager/`、`/a/class-manager/`、`/api/class-manager/schema` 与记录 CRUD 全链路通过

### 平台收口（`v0.1.0-beta.1` 前）

- [ ] 入口方案定案：当前 CDN 回源 FC 触发器（因 FC 自定义域名要求域名备案到阿里云账号报 `InvalidICPLicense`）；确认长期保留 CDN 方案，或完成域名备案后切 FC 自定义域名
- [ ] 缓存策略复核：当前 CDN `path_based_ttl_set` `ttl=0` 全回源；正式版前确认成本与行为，保持草稿/记录不被缓存
- [ ] 证书续期运维：`~/.acme.sh/deploy-cdn-cert-code-cloud-run.sh` 纳入续期流程与文档（当前为本机脚本）
- [ ] 线上回读验收证据固定：`healthz`、`/preview`、`/a`、`/api/{app}/schema`、记录 CRUD、发布后另一浏览器访问与刷新持久化
- [ ] 闸门：`cd src/runner && gofmt -l . && go vet ./... && go test ./...`

### 后续（`v0.2.0` 候选，需用户发令）

- [ ] 内容来源切 Gitea ref（方案 B）只换实现
- [ ] 记录并发版本/`If-Match` 等增强

## 阻塞缺陷（Runner 侧）

- 跨应用读取代码/记录；路径穿越或元文件暴露；发布快照与草稿互相污染。
- 记录校验被绕过写入脏数据；记录丢失或刷新后不持久化。
- 静态协议错误导致资源返回 HTML 或错误 Content-Type；SPA 回退吞掉缺失静态资源。
- 应用代码可接触存储凭据或 Provider 管理接口。
