# CHANGELOG

## [0.1.0-alpha.4] - 2026-12-29

### Added

- Provider 客户端支持 OAuth 2.0 `client_credentials`：`QTCLOUD_CODE_AUTH_CLIENT_ID` / `_CLIENT_SECRET` / `_AUTH_TOKEN_URL`（缺省由 `QTCLOUD_CODE_AUTH_ISSUER` 推导 `/oauth/token`）换取 15 分钟身份云服务令牌（scope `code:provider`），内存缓存并在过期前 30 秒续换；上游 `401` 时丢弃缓存重试一次；未配置客户端凭据时回退 `QTCLOUD_CODE_PROVIDER_TOKEN`
- 部署资源：`manifests/terraform/runner.tf`（私有 OSS 桶 `qtcloud-code-runner` 记录存储、FC 3.0 函数 `qtcloud-code-runner-prod`、CDN 加速域名 `run.code.cloud.quanttide.com` 回源 FC HTTP 触发器并关闭缓存、DNS CNAME）与 `.github/workflows/deploy-runner.yml`（`runner/*` tag 触发）

### Changed

- `cmd/server` 启动日志输出认证模式（`client-credentials` / `static-token`），不输出凭据


## [0.1.0-alpha.3] - 2026-12-29

### Added

- 薄 JS SDK：`GET /preview|a/{app}/__sdk.js`，提供 `window.qtcloudCode.schema / records(entity) / renderForm / renderTable`，只请求同源 `/api/{app}/...` 并按来源带 `source=draft|published`，不持有管理凭据
- 标准视图页面：`GET /preview|a/{app}/__views/{view}`，按 manifest 的 `views` 渲染表单/表格并调用记录 API；非法 manifest 回 `422 invalid_manifest`
- `internal/store` 新增 OSS 驱动（`QTCLOUD_CODE_STORE_DRIVER=oss`、`QTCLOUD_CODE_STORE_PATH=<桶>`、`QTCLOUD_CODE_OSS_*`），记录仍落 `applications/<app>/records/<entity>/<id>.json` 并按应用隔离
- `testdata/class-manager` 样例（`app.yaml` + `index.html`）与端到端测试：预览打开页面、SDK 与标准视图、建班级/登记学员/创建并查询记录、发布快照访问、草稿与发布共享同一记录存储、重建处理器后记录持久化
- `Dockerfile`（多阶段静态编译；FC/桶/域名/CI 部署配置待用户确认后补）

## [0.1.0-alpha.2] - 2026-12-29

### Added

- `app.yaml` manifest 解析与校验（`internal/manifest`）：实体、字段类型（`string/text/number/boolean/date/datetime/reference`）、`required`、`target` 与 `views`；`GET /api/{app}/schema` 返回 manifest，不合法回 `422 invalid_manifest` 带 `details`（默认读当前发布快照，未发布回退草稿；支持 `?source=draft|published`）
- 记录存储：`internal/store.FileStore` 落盘 `applications/<app>/records/<entity>/<id>.json`，按应用隔离，原子写入；配置 `QTCLOUD_CODE_STORE_DRIVER`（仅 `file`）与 `QTCLOUD_CODE_STORE_PATH`（默认 `data`）
- 记录 CRUD API：`GET/POST /api/{app}/records/{entity}`、`GET/PATCH/DELETE /api/{app}/records/{entity}/{id}`；记录形状 `{id, ...fields, created_at, updated_at}`；创建忽略请求体的 `id/created_at/updated_at`
- 字段校验：未知字段、类型不符、必填缺失、日期/时间格式、引用目标不存在回 `400 invalid_record` 带 `details`；`reference` 目标必须已在目标实体存在
- 列表查询：`limit`（默认 50，最大 200）、`offset`、按字段精确过滤（支持 number/boolean 比较），响应 `{records, total}`，按 `created_at` 升序
- 测试：manifest 合法/非法矩阵、记录 CRUD 与校验、引用检查、过滤与分页、应用隔离、上游失败

## [0.1.0-alpha.1] - 2026-12-29

### Added

- 初始化 runner：Go 工程骨架、`GET /healthz` 与路由挂载；配置 `LISTEN_ADDR`、`QTCLOUD_CODE_PROVIDER_BASE_URL`、`QTCLOUD_CODE_PROVIDER_TOKEN`、`QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS`
- Provider 只读内容来源接口（`internal/contentsource.Source`）与 HTTP 实现（`internal/provider`）：按应用与 `source=draft|published` 读取绑定代码库草稿或发布快照文件，多段路径以 `%2F` 编码通过网关，携带身份云服务令牌
- 静态内容服务：`GET/HEAD /preview/{app}/...` 读草稿、`GET/HEAD /a/{app}/...` 读当前发布快照；支持多文件与目录 `index.html`、SPA 回退（仅无扩展名路径）、按扩展名定 `Content-Type`（HTML 严格 `text/html`）、`nosniff`、`inline`、ETag/Last-Modified 条件请求 304、单段 Range 206 与 416、路径穿越拒绝、`README.md` / `SOURCE.txt` 不暴露、预览 `no-store` / 发布 `public` 缓存策略
- 测试：Provider 客户端路径编码与错误映射、静态协议（Content-Type、Range/206、304、HEAD、路径穿越、元文件、SPA 回退、草稿与发布隔离、上游失败）
